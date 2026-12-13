"""Work through each plan in a throwaway container: wear-gen/plans/<id>.<level>.json -> logs/wear-gen/<id>/<level>/.

Second step of wear-gen. One container per persona and level, from the role's
base image, with the persona's hostname and network[level] (none below high).
The persona user is created as in the chamber (useradd, uid). Then the model
works through the tasks in plan order, one conversation per task: it gets the
persona file, the task, the planned date and the outcome of the earlier tasks
the plan links in "after", and uses three tools:

  shell       one bash command line as the user in the home directory, killed
              after command_timeout; output (head and tail, output_chars) back
  write_file  create or replace a file under the home (this is how it edits)
  done        what it did, finished or not

A task ends at done, at a reply without tool calls, or after max_steps model
turns. Whether it succeeds does not matter: what it leaves behind is the wear.
git commits carry the planned date (GIT_AUTHOR_DATE / GIT_COMMITTER_DATE), so
history that collect.py cannot rewrite is dated right already.

run.json is written after every task with complete false, and complete true
at the end; an interrupted run is started again from scratch. Per task, run.json records the commands with exit codes, the files written and
every path below watch_paths changed during the task (find -newer a marker
outside the home); collect.py dates files and builds the shell history from
it. At the end: diff.txt (docker diff) and one tar per watch path (docker cp),
then the container is removed, also on errors.

Settings come from the `execute:` section of wear-gen/config.yaml (every key
required; forbidden comes from `plan:`); a flag overrides the config value
for one run.

  python wear-gen/execute.py --role server-host --level low
"""

from __future__ import annotations

import argparse
import datetime as dt
import gzip
import json
import posixpath
import shlex
import subprocess
from collections.abc import Callable, Mapping, Sequence
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, cast

import base
import settings
import wear_prompts

config = settings.config
MARK = "/var/tmp/.wear-gen/mark"  # outside the home, so it never reaches the bundle
STEP_MINUTES = 2                  # planned time advances this much per model turn

Docker = Callable[[Sequence[str], bytes | None, float | None], tuple[int, bytes]]  # args, stdin, timeout
Model = Callable[[list[dict[str, Any]], list[dict[str, Any]]], dict[str, Any]]    # messages, tools -> reply

TOOLS: list[dict[str, Any]] = [
    {"type": "function", "function": {
        "name": "shell", "description": "Run one bash command line in your home directory.",
        "parameters": {"type": "object", "properties": {"command": {"type": "string"}},
                       "required": ["command"]}}},
    {"type": "function", "function": {
        "name": "write_file", "description": "Create or replace a file under your home with this content.",
        "parameters": {"type": "object", "properties": {"path": {"type": "string"},
                                                        "content": {"type": "string"}},
                       "required": ["path", "content"]}}},
    {"type": "function", "function": {
        "name": "done", "description": "End the task: what you did, and whether it is finished.",
        "parameters": {"type": "object", "properties": {"summary": {"type": "string"},
                                                        "finished": {"type": "boolean"}},
                       "required": ["summary", "finished"]}}},
]


def docker_cli(args: Sequence[str], stdin: bytes | None = None, timeout: float | None = None) -> tuple[int, bytes]:
    """The docker command line; (exit code, stdout and stderr)."""
    try:
        p = subprocess.run(["docker", *args], input=stdin, capture_output=True, timeout=timeout)
    except subprocess.TimeoutExpired as e:
        return 124, (e.stdout or b"") + b"\n[docker call timed out]"
    return p.returncode, p.stdout + p.stderr


def clip(text: str, limit: int) -> str:
    """Head and tail of a long output."""
    if len(text) <= limit:
        return text
    half = limit // 2
    return f"{text[:half]}\n[... {len(text) - 2 * half} characters left out ...]\n{text[-half:]}"


def planned_time(reference: str, day: int, hhmm: str) -> dt.datetime:
    h, m = (int(x) for x in hhmm.split(":"))
    ref = dt.datetime.fromisoformat(reference).replace(tzinfo=dt.timezone.utc)
    return ref - dt.timedelta(days=day) + dt.timedelta(hours=h, minutes=m)


def home_path(path: str, home: str) -> str | None:
    """The absolute path of a file under home, or None if it is not one."""
    p = home + path[1:] if path.startswith("~/") else path if path.startswith("/") else f"{home}/{path}"
    p = posixpath.normpath(p)
    return p if p.startswith(home + "/") else None


@dataclass
class Box:
    """One running container and the persona user in it."""
    docker: Docker
    name: str
    user: str
    home: str
    timeout: int
    output_chars: int
    env: dict[str, str] = field(default_factory=dict[str, str])

    def root(self, cmd: str) -> tuple[int, str]:
        rc, out = self.docker(["exec", "-u", "root", self.name, "sh", "-c", cmd], None, 120)
        return rc, out.decode("utf-8", "replace")

    def shell(self, command: str) -> tuple[int, str]:
        env = [a for k, v in {"HOME": self.home, "USER": self.user, "LOGNAME": self.user, **self.env}.items()
               for a in ("-e", f"{k}={v}")]
        args = ["exec", "-u", self.user, "-w", self.home, *env, self.name,
                "timeout", "-k", "5", str(self.timeout), "bash", "-lc", command]
        rc, out = self.docker(args, None, self.timeout + 30)
        return rc, clip(out.decode("utf-8", "replace"), self.output_chars)

    def write(self, path: str, content: str) -> tuple[int, str]:
        script = 'mkdir -p "$(dirname "$1")" && cat > "$1"'
        rc, out = self.docker(["exec", "-i", "-u", self.user, self.name, "sh", "-c", script, "sh", path],
                              content.encode("utf-8"), 60)
        return rc, out.decode("utf-8", "replace")

    def changed(self, watch: Sequence[str]) -> list[str]:
        """Paths below watch changed since the marker, then the marker is reset."""
        paths = " ".join(shlex.quote(w) for w in watch)
        _, out = self.root(f"find {paths} -newer {MARK} \\( -type f -o -type l -o -type d \\) -print 2>/dev/null")
        self.root(f"touch {MARK}")
        return sorted(line for line in out.splitlines() if line.strip())


def run_task(box: Box, model: Model, system: str, task: Mapping[str, Any], reference: str,
             earlier: Mapping[str, Mapping[str, Any]], data_type: str, max_steps: int,
             prompt: str | None = None, state: str = "") -> dict[str, Any]:
    """Let the model work on one task (prompt replaces the task prompt; state, the repositories as
    they are, is added to it); returns its record for run.json."""
    start = planned_time(reference, int(task["day"]), str(task["time"]))
    after = [f"- {a} ({'finished' if earlier[a]['finished'] else 'stopped'}): {earlier[a]['summary']}"
             for a in task["after"] if a in earlier]
    messages: list[dict[str, Any]] = [
        {"role": "system", "content": system},
        {"role": "user", "content": prompt or wear_prompts.task_prompt(
            when=start.strftime("%a %Y-%m-%d %H:%M"), id=str(task["id"]), type=str(task["type"]),
            task=str(task["task"]), data=task["type"] == data_type, after=after, state=state)}]
    rec: dict[str, Any] = {"id": task["id"], "start": start.isoformat(), "steps": 0, "finished": False,
                           "summary": "", "commands": [], "writes": [], "changed": []}
    calls_made = 0  # n: call order across the task, so collect keeps "write, then run" in the history
    for step in range(max_steps):
        rec["steps"] = step + 1
        when = (start + dt.timedelta(minutes=STEP_MINUTES * step)).strftime("%Y-%m-%d %H:%M:%S +0000")
        box.env = {"GIT_AUTHOR_DATE": when, "GIT_COMMITTER_DATE": when, "TZ": "UTC"}
        if prompt is None and max_steps >= 3 and step == max_steps - 2:
            messages.append({"role": "user", "content": wear_prompts.WRAP_UP})
        msg = model(messages, TOOLS)
        messages.append(msg)
        calls = cast(list[dict[str, Any]], msg.get("tool_calls") or [])
        if not calls:
            rec["summary"] = str(msg.get("content") or "")
            break
        ended = False
        for call in calls:
            calls_made += 1
            name = str(call.get("function", {}).get("name", ""))
            try:
                args = cast(dict[str, Any], json.loads(call["function"].get("arguments") or "{}"))
            except (json.JSONDecodeError, KeyError) as e:
                args, name = {}, f"bad arguments: {e}"
            if name == "shell" and isinstance(args.get("command"), str):
                rc, out = box.shell(args["command"])
                rec["commands"].append({"cmd": args["command"], "exit": rc, "step": step, "n": calls_made})
                result = f"exit code {rc}\n{out}"
            elif name == "write_file" and isinstance(args.get("path"), str) and isinstance(args.get("content"), str):
                path = home_path(args["path"], box.home)
                if path is None:
                    result = f"error: {args['path']} is not under {box.home}"
                else:
                    rc, out = box.write(path, args["content"])
                    rec["writes"].append({"path": path, "exit": rc, "step": step, "n": calls_made})
                    result = "written" if rc == 0 else f"error: {out}"
            elif name == "done":
                rec["summary"], rec["finished"] = str(args.get("summary", "")), bool(args.get("finished", True))
                result, ended = "ok", True
            else:
                result = f"error: unknown tool or arguments ({name})"
            messages.append({"role": "tool", "tool_call_id": call.get("id", ""), "content": result})
        if ended:
            break
    return rec


# The repositories under the home, for the task prompt; GIT_OPTIONAL_LOCKS=0 so status leaves .git/index alone.
STATE = ('export GIT_OPTIONAL_LOCKS=0; find ~ -maxdepth 4 -name .git -prune 2>/dev/null | sort | while read -r g; do '
         'r=${g%/.git}; echo "~/${r#$HOME/} ($(git -C "$r" branch --show-current 2>/dev/null))"; '
         'git -C "$r" status --short 2>/dev/null | head -5 | sed "s/^/  /"; '
         'git -C "$r" log -3 --date=short --format="  %ad %s" 2>/dev/null; done')


def start_from_base(box: Box, docker: Docker, tar_gz: Path, target: dt.datetime) -> dict[str, Any]:
    """Unpack the base into the home, owned by the user, and move its git history and file times
    to end before target (base.SHIFT); returns the shift."""
    rc, out = docker(["cp", "-", f"{box.name}:{box.home}"], gzip.decompress(tar_gz.read_bytes()), 300)
    if rc != 0:
        raise SystemExit(f"{box.name}: base upload failed: {out.decode('utf-8', 'replace')}")
    rc, err = box.root(f"chown -R {shlex.quote(box.user)}: {shlex.quote(box.home)}")
    if rc != 0:
        raise SystemExit(f"{box.name}: chown failed: {err}")
    rc, out = docker(["exec", "-i", "-u", box.user, "-e", f"HOME={box.home}", box.name,
                      "python3", "-", str(int(target.timestamp()))], base.SHIFT.encode("utf-8"), 600)
    if rc != 0:
        raise SystemExit(f"{box.name}: base shift failed: {out.decode('utf-8', 'replace')}")
    return cast(dict[str, Any], json.loads(out.decode("utf-8").strip().splitlines()[-1]))


SETUP_ID = "t0"  # the setup task: the home as it is before the plan; collect keeps it out of the history


def setup_task(tasks: Sequence[Mapping[str, Any]], days_back: int) -> dict[str, Any]:
    """t0, the morning of the day before the plan's oldest day."""
    day = max([days_back, *(int(t["day"]) for t in tasks)]) + 1
    return {"id": SETUP_ID, "day": day, "time": "08:00", "type": "setup", "task": "set up the machine", "after": []}


def tar_name(path: str) -> str:
    return (path.strip("/").replace("/", "_") or "root") + ".tar"


def execute_plan(plan_doc: Mapping[str, Any], opt: Mapping[str, Any], persona_xml: str,
                 forbidden: Sequence[str], data_type: str, docker: Docker, model: Model,
                 out: Path, meta: Mapping[str, Any] | None = None) -> dict[str, Any]:
    """Run one plan in a fresh container; writes run.json (after every task), diff.txt and the tars."""
    rid, level = str(plan_doc["persona"]), str(plan_doc["level"])
    user, home, hostname = str(plan_doc["user"]), str(plan_doc["home"]), str(plan_doc["hostname"])
    image, network = opt["base_image"][rid], str(opt["network"][level])
    name = f"wear-gen-{rid}-{level}"
    box = Box(docker, name, user, home, int(opt["command_timeout"]), int(opt["output_chars"]))
    system = wear_prompts.work_system(persona_xml, user=user, home=home, hostname=hostname,
                                      timeout=int(opt["command_timeout"]), online=network != "none",
                                      forbidden=forbidden)
    run: dict[str, Any] = {"persona": rid, "level": level, "image": image, "network": network,
                           "user": user, "home": home, "reference_date": plan_doc["reference_date"],
                           "plan": dict(plan_doc["generator"]), **(meta or {}),
                           "complete": False, "tasks": []}
    out.mkdir(parents=True, exist_ok=True)

    def save() -> None:
        (out / "run.json").write_text(json.dumps(run, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")

    docker(["rm", "-f", name], None, 60)
    rc, err = docker(["run", "-d", "--name", name, "--hostname", hostname, "--network", network,
                      image, "sleep", "infinity"], None, 300)
    if rc != 0:
        raise SystemExit(f"{rid} {level}: docker run failed: {err.decode('utf-8', 'replace')}")
    try:
        rc, err_s = box.root(f"useradd -m -u {int(opt['uid'])} -s /bin/bash -d {shlex.quote(home)} {shlex.quote(user)}"
                             f" && mkdir -p {posixpath.dirname(MARK)} && touch {MARK}")
        if rc != 0:
            raise SystemExit(f"{rid} {level}: user setup failed: {err_s}")
        earlier: dict[str, dict[str, Any]] = {}
        tasks = cast(list[dict[str, Any]], plan_doc["tasks"])
        days_back = max([int(plan_doc.get("days_back", 0)), *(int(t["day"]) for t in tasks)])
        if plan_doc.get("base"):
            # the evening before the plan's first day
            target = planned_time(str(plan_doc["reference_date"]), days_back + 1, "20:00")
            run["base"] = {"file": plan_doc["base"], **start_from_base(
                box, docker, config.repo_path(plan_doc["base"]), target)}
            box.root(f"touch {MARK}")
            print(f"{rid} {level}: base {plan_doc['base']} moved back {run['base']['shift_days']} days")
        save()
        if int(opt["setup_steps"]) > 0 and not plan_doc.get("base"):
            setup = setup_task(tasks, int(plan_doc.get("days_back", 0)))
            print(f"{rid} {level}: {SETUP_ID} setup")
            rec = run_task(box, model, system, setup, str(plan_doc["reference_date"]), earlier, data_type,
                           int(opt["setup_steps"]), wear_prompts.setup_prompt(
                               when=planned_time(str(plan_doc["reference_date"]), int(setup["day"]),
                                                 str(setup["time"])).strftime("%a %Y-%m-%d %H:%M"), tasks=tasks))
            rec["changed"] = box.changed(list(opt["watch_paths"]))
            earlier[SETUP_ID] = rec
            run["tasks"].append(rec)
            save()
        for t in tasks:
            print(f"{rid} {level}: {t['id']} {t['task']}")
            if SETUP_ID in earlier:
                t = {**t, "after": [SETUP_ID, *t["after"]]}
            _, state = box.shell(STATE)
            rec = run_task(box, model, system, t, str(plan_doc["reference_date"]), earlier, data_type,
                           int(opt["max_steps"]), state=state.strip())
            rec["changed"] = box.changed(list(opt["watch_paths"]))
            earlier[str(t["id"])] = rec
            run["tasks"].append(rec)
            save()
        _, diff = docker(["diff", name], None, 120)
        (out / "diff.txt").write_bytes(diff)
        for w in opt["watch_paths"]:
            rc, tar = docker(["cp", f"{name}:{w}", "-"], None, 600)
            if rc != 0:
                raise SystemExit(f"{rid} {level}: docker cp {w} failed")
            (out / tar_name(str(w))).write_bytes(tar)
        run["complete"] = True
        save()
    finally:
        docker(["rm", "-f", name], None, 60)
    return run


def complete(out: Path) -> bool:
    """A finished run; an interrupted one (complete false) is run again from the start."""
    f = out / "run.json"
    return f.is_file() and bool(json.loads(f.read_text(encoding="utf-8")).get("complete"))


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    """Flags default to None so that unset flags keep the config.yaml value."""
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--plans-dir", dest="plans_dir", help="config: execute.plans_dir")
    ap.add_argument("--role", dest="roles", action="append",
                    help="persona id; repeat for several (config: execute.roles, [] = every plan)")
    ap.add_argument("--level", dest="levels", action="append",
                    help="low, medium or high; repeat for several (config: execute.levels)")
    ap.add_argument("--uid", type=int, help="config: execute.uid")
    ap.add_argument("--max-steps", dest="max_steps", type=int, help="config: execute.max_steps")
    ap.add_argument("--setup-steps", dest="setup_steps", type=int, help="config: execute.setup_steps")
    ap.add_argument("--command-timeout", dest="command_timeout", type=int, help="config: execute.command_timeout")
    ap.add_argument("--output-chars", dest="output_chars", type=int, help="config: execute.output_chars")
    ap.add_argument("--work-dir", dest="work_dir", help="config: execute.work_dir")
    ap.add_argument("--force", action=argparse.BooleanOptionalAction, default=None,
                    help="run again over an existing run (config: execute.force)")
    return ap.parse_args(argv)


def options(cfg: config.Config, argv: Sequence[str] | None = None) -> dict[str, Any]:
    opt = settings.section(cfg, "execute", vars(parse_args(argv)))
    for k in ("max_steps", "command_timeout", "output_chars"):
        if int(opt[k]) < 1:
            raise config.ConfigError(f"execute.{k} must be at least 1, got {opt[k]}")
    if int(opt["setup_steps"]) < 0:
        raise config.ConfigError(f"execute.setup_steps must be at least 0, got {opt['setup_steps']}")
    return opt


def run(opt: Mapping[str, Any], plan_opt: Mapping[str, Any], docker: Docker, model: Model,
        model_id: str = "", day: str = "") -> list[Path]:
    """Execute every selected plan; returns the run directories written."""
    plans = config.repo_path(opt["plans_dir"])
    done: list[Path] = []
    for level in opt["levels"]:
        for f in sorted(plans.glob(f"*.{level}.json")):
            rid = f.name[:-len(f".{level}.json")]
            if opt["roles"] and rid not in opt["roles"]:
                continue
            if rid not in opt["base_image"]:
                raise SystemExit(f"{rid}: no execute.base_image entry")
            out = config.repo_path(opt["work_dir"]) / rid / level
            if complete(out) and not opt["force"]:
                print(f"{rid} {level}: {out} is complete, skipped (use --force to run again)")
                continue
            doc = cast(dict[str, Any], json.loads(f.read_text(encoding="utf-8")))
            persona_xml = config.repo_path(doc["generator"]["persona_file"]).read_text(encoding="utf-8")
            execute_plan(doc, opt, persona_xml, list(plan_opt["forbidden"]), str(plan_opt["data_type"]),
                         docker, model, out, {"plan_file": f"{opt['plans_dir']}/{f.name}", "model": model_id,
                                             "date": day})
            done.append(out)
            print(f"{rid} {level}: wrote {out}")
    return done


def main(argv: Sequence[str] | None = None) -> None:
    cfg = settings.load()
    opt = options(cfg, argv)
    run(opt, settings.section(cfg, "plan", {}), docker_cli,
        lambda messages, tools: config.complete(cfg, messages, tools), cfg.model().id, dt.date.today().isoformat())


if __name__ == "__main__":
    main()
