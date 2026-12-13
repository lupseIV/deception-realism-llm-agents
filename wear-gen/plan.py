"""Plan the wear and tear of each persona: personas/<id>.xml -> wear-gen/plans/<id>.<level>.json.

First step of wear-gen. For each persona and environment realism level, Kimi
lists the real tasks this person did at the machine, day by day, reaching
days_back[level] days before reference_date. A task is a goal ("add gzip to
the shared nginx vhost and commit it on a branch"), not a script: execute.py
lets the model try to get each task done in the container, in this order, and
a task may fail or stay unfinished. Tasks build on each other; "after" names
the earlier tasks one continues, fixes or uses.

The timeline is asked for in windows of window_days (oldest first); each
request gets the newest earlier tasks, so the work continues instead of
restarting, and new ids carry on from the last one. Every reply is checked
(task shape, ids in sequence, "after" only naming earlier tasks, day range,
order, wear types from the persona's <wear kinds> plus data_type, no
credential strings); on errors the model gets them back up to fix_attempts
times. A reply that never validates is saved to logs/wear-gen/ and the run
stops.

A task: {"id": "t12", "day": 12, "time": "09:40", "type": "git",
         "task": "Add gzip to the shared nginx vhost and commit it on a branch.",
         "after": ["t7"]}
day counts back from reference_date.

Settings come from the `plan:` section of wear-gen/config.yaml (every key
required); a flag overrides the config value for one run.

  python wear-gen/plan.py                                   # every persona, every level
  python wear-gen/plan.py --role server-host --level low --force
"""

from __future__ import annotations

import argparse
import datetime as dt
import json
import re
import xml.etree.ElementTree as ET
from collections.abc import Callable, Collection, Mapping, Sequence
from dataclasses import dataclass
from pathlib import Path
from typing import Any, cast

import base
import settings
import wear_prompts

config = settings.config
REJECTED_DIR = "logs/wear-gen"  # git-ignored
TASK_KEYS = ("id", "day", "time", "type", "task", "after")
TIME = re.compile(r"^([01]\d|2[0-3]):[0-5]\d$")

Chat = Callable[[str], str]  # prompt -> reply text
Task = dict[str, Any]


@dataclass(frozen=True)
class Rules:
    """What a task may contain (from the persona and config.yaml [plan])."""
    types: tuple[str, ...]      # the persona's wear kinds plus data_type
    data_type: str
    forbidden: tuple[str, ...]


@dataclass(frozen=True)
class Persona:
    id: str
    user: str
    hostname: str
    kinds: tuple[str, ...]  # <wear kinds>
    xml: str

    @property
    def home(self) -> str:
        return f"/home/{self.user}"


def read_persona(path: Path) -> Persona:
    xml = path.read_text(encoding="utf-8")
    root = ET.fromstring(xml)
    ident, wear = root.find("identity"), root.find("wear")
    if ident is None or wear is None:
        raise SystemExit(f"{path}: needs <identity> and <wear kinds>")
    return Persona(id=root.get("id", ""), user=ident.get("user", ""), hostname=ident.get("hostname", ""),
                   kinds=tuple(wear.get("kinds", "").split()), xml=xml)


def windows(days_back: int, window_days: int) -> list[tuple[int, int]]:
    """(first, last) day ranges, oldest first, covering days_back..0."""
    out: list[tuple[int, int]] = []
    first = days_back
    while first >= 0:
        last = max(first - window_days + 1, 0)
        out.append((first, last))
        first = last - 1
    return out


def extract_json(reply: str) -> dict[str, Any]:
    """The JSON object in a model reply (code fences and text around it dropped)."""
    start, end = reply.find("{"), reply.rfind("}")
    if start < 0 or end < start:
        raise ValueError("no JSON object in the reply")
    try:
        obj = json.loads(reply[start:end + 1])
    except json.JSONDecodeError as e:
        raise ValueError(f"not valid JSON: {e}") from e
    if not isinstance(obj, dict):
        raise ValueError("the reply is not a JSON object")
    return cast(dict[str, Any], obj)


def check_task(t: Any, i: int, first: int, last: int, want_id: str, earlier: Collection[str],
               r: Rules) -> list[str]:
    """Problems of one task; [] if it is usable. earlier: ids before this task."""
    at = f"task {i}"
    if not isinstance(t, dict):
        return [f"{at}: not an object"]
    task = cast(Task, t)
    keys = set(task)
    errs = [f"{at}: missing {k}" for k in TASK_KEYS if k not in keys]
    errs += [f"{at}: unknown key {k}" for k in sorted(keys - set(TASK_KEYS))]
    if errs:
        return errs
    at = f"task {task['id']!r}"
    if task["id"] != want_id:
        errs.append(f"{at}: id must be {want_id!r} (ids go on in sequence)")
    day = task["day"]
    if not isinstance(day, int) or isinstance(day, bool) or not last <= day <= first:
        errs.append(f"{at}: day {day!r} must be an integer from {last} to {first}")
    if not isinstance(task["time"], str) or not TIME.match(task["time"]):
        errs.append(f"{at}: time {task['time']!r} must be HH:MM")
    if task["type"] not in r.types:
        errs.append(f"{at}: type {task['type']!r} must be one of {', '.join(r.types)}")
    text = task["task"]
    if not isinstance(text, str) or not text.strip():
        errs.append(f"{at}: empty task")
    else:
        low = text.lower()
        errs += [f"{at}: contains {w!r}" for w in r.forbidden if w in low]
    after = task["after"]
    if not isinstance(after, list) or not all(isinstance(a, str) for a in cast(list[Any], after)):
        errs.append(f"{at}: after must be a list of task ids")
    else:
        errs += [f"{at}: after names {a!r}, which is not an earlier task"
                 for a in cast(list[str], after) if a not in earlier]
    return errs


def task_days(first: int, last: int, n: int) -> list[int]:
    """n days, oldest first, evenly from first down to the last week (wear_prompts.RECENT_DAYS - 2),
    so the work spans the whole timeline and ends recently; the model keeps all tasks near day first
    when asked to spread them itself."""
    end = max(last, min(first, wear_prompts.RECENT_DAYS) - 2)
    if n == 1:
        return [end]
    return [round(first - i * (first - end) / (n - 1)) for i in range(n)]


def check_window(obj: Mapping[str, Any], first: int, last: int, known: Sequence[str], r: Rules,
                 days: Sequence[int] | None = None) -> list[str]:
    """Problems of one window's reply; [] if every task is usable and in order.
    known: ids of the tasks of earlier windows, in order; days: the days the tasks must have, if set."""
    tasks = obj.get("tasks")
    if not isinstance(tasks, list) or not tasks:
        return ['the reply needs a non-empty "tasks" list']
    errs: list[str] = []
    earlier = set(known)
    for i, t in enumerate(cast(list[Any], tasks)):
        errs += check_task(t, i, first, last, f"t{len(known) + i + 1}", earlier, r)
        if isinstance(t, dict):
            earlier.add(str(cast(Task, t).get("id")))
    if not errs:
        order = [(-t["day"], t["time"]) for t in cast(list[Task], tasks)]
        errs += [f"task {i}: out of order (oldest first)" for i in range(1, len(order))
                 if order[i] < order[i - 1]]
    if not errs and days is not None:
        got = [int(cast(Task, t)["day"]) for t in tasks]
        if got != list(days):
            errs.append(f"the tasks are on days {got}; they must be on days {list(days)}, one task each, in that order")
    return errs


def budgets(spans: Sequence[tuple[int, int]], max_tasks: int) -> list[int]:
    """Tasks allowed per window, in proportion to its days; they add up to max_tasks."""
    total = sum(f - l + 1 for f, l in spans)
    out: list[int] = []
    done = 0
    for f, l in spans:
        done += f - l + 1
        out.append(round(max_tasks * done / total) - sum(out))
    return out


def day_name(reference: dt.date, days: int) -> str:
    d = reference - dt.timedelta(days=days)
    return f"{d.isoformat()} ({d.strftime('%a')})"


def plan_level(p: Persona, opt: Mapping[str, Any], level: str, chat: Chat) -> tuple[list[Task] | None, str, list[str]]:
    """(tasks or None, last reply, last errors): every window in turn, with fix rounds."""
    reference = dt.date.fromisoformat(str(opt["reference_date"]))
    r = Rules(types=(*p.kinds, str(opt["data_type"])), data_type=str(opt["data_type"]),
              forbidden=tuple(opt["forbidden"]))
    tasks: list[Task] = []
    bf = base.base_file(config.repo_path(opt["bases_dir"]), p.id)
    machine = base.overview(bf) if bf else ""
    spans = windows(int(opt["days_back"][level]), int(opt["window_days"]))
    shares = budgets(spans, int(opt["max_tasks"][level]))
    one_window = sum(1 for b in shares if b > 0) == 1  # the whole timeline in one request: the days are set
    for (first, last), budget in zip(spans, shares):
        if budget < 1:
            continue
        days = task_days(first, last, budget) if one_window else None
        n = int(opt["context_tasks"])
        previous = [f"{t['id']} day {t['day']} {t['time']} {t['type']}: {t['task']}"
                    for t in tasks[-n:]] if n else []
        reply = chat(wear_prompts.plan_prompt(
            p.xml, user=p.user, home=p.home, reference=reference.isoformat(), first=first, last=last,
            first_date=day_name(reference, first), last_date=day_name(reference, last),
            previous=previous, next_id=len(tasks) + 1, budget=budget, tasks_per_day=int(opt["tasks_per_day"]),
            types=r.types, data_type=r.data_type, forbidden=r.forbidden,
            base=machine, tools=str(opt["machine_tools"]), days=days))
        errors: list[str] = []
        known = [str(t["id"]) for t in tasks]
        for attempt in range(int(opt["fix_attempts"]) + 1):
            try:
                obj = extract_json(reply)
            except ValueError as e:
                obj, errors = {}, [str(e)]
            else:
                errors = check_window(obj, first, last, known, r, days)
                if not errors and len(obj["tasks"]) > budget:
                    errors = [f"{len(obj['tasks'])} tasks; this window allows at most {budget}"]
            if not errors:
                tasks += cast(list[Task], obj["tasks"])
                break
            if attempt < int(opt["fix_attempts"]):
                reply = chat(wear_prompts.fix_prompt(reply, "\n".join(errors)))
        else:
            return None, reply, errors
    return tasks, "", []


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    """Flags default to None so that unset flags keep the config.yaml value."""
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--personas-dir", dest="personas_dir", help="config: plan.personas_dir")
    ap.add_argument("--role", dest="roles", action="append",
                    help="persona id; repeat for several (config: plan.roles, [] = all)")
    ap.add_argument("--level", dest="levels", action="append",
                    help="low, medium or high; repeat for several (config: plan.levels)")
    ap.add_argument("--reference-date", dest="reference_date", help="YYYY-MM-DD (config: plan.reference_date)")
    ap.add_argument("--tasks-per-day", dest="tasks_per_day", type=int, help="config: plan.tasks_per_day")
    ap.add_argument("--max-tasks", dest="max_tasks", type=int, help="tasks per persona, for every level (config: plan.max_tasks, per level)")
    ap.add_argument("--window-days", dest="window_days", type=int, help="config: plan.window_days")
    ap.add_argument("--context-tasks", dest="context_tasks", type=int, help="config: plan.context_tasks")
    ap.add_argument("--fix-attempts", dest="fix_attempts", type=int, help="config: plan.fix_attempts")
    ap.add_argument("--out-dir", dest="out_dir", help="config: plan.out_dir")
    ap.add_argument("--force", action=argparse.BooleanOptionalAction, default=None,
                    help="replace an existing plan (config: plan.force)")
    return ap.parse_args(argv)


def options(cfg: config.Config, argv: Sequence[str] | None = None) -> dict[str, Any]:
    opt = settings.section(cfg, "plan", vars(parse_args(argv)))
    try:
        dt.date.fromisoformat(str(opt["reference_date"]))
    except ValueError as e:
        raise config.ConfigError(f"plan.reference_date: {e}") from e
    for k, least in (("tasks_per_day", 1), ("window_days", 1), ("context_tasks", 0), ("fix_attempts", 0)):
        if int(opt[k]) < least:
            raise config.ConfigError(f"plan.{k} must be at least {least}, got {opt[k]}")
    for lv in opt["levels"]:
        if int(opt["max_tasks"][lv]) < 1:
            raise config.ConfigError(f"plan.max_tasks.{lv} must be at least 1, got {opt['max_tasks'][lv]}")
    return opt


def run(model_id: str, opt: Mapping[str, Any], chat: Chat, day: str) -> list[Path]:
    """Plan every selected persona and level; returns the files written."""
    pdir = config.repo_path(opt["personas_dir"])
    roles: list[str] = list(opt["roles"]) or sorted(p.stem for p in pdir.glob("*.xml"))
    out_dir = config.repo_path(opt["out_dir"])
    out_dir.mkdir(parents=True, exist_ok=True)
    written: list[Path] = []
    for rid in roles:
        src = pdir / f"{rid}.xml"
        if not src.is_file():
            raise SystemExit(f"{rid}: no {src}")
        p = read_persona(src)
        if p.id != rid or not p.user:
            raise SystemExit(f"{src}: id {p.id!r} and an identity user are required")
        for level in opt["levels"]:
            out = out_dir / f"{rid}.{level}.json"
            if out.exists() and not opt["force"]:
                print(f"{rid} {level}: {out} exists, skipped (use --force to replace)")
                continue
            print(f"{rid} {level}: {opt['days_back'][level]} days -> {model_id}")
            tasks, reply, errors = plan_level(p, opt, level, chat)
            if tasks is None:
                bad = config.repo_path(REJECTED_DIR) / f"{rid}.{level}.rejected.json"
                bad.parent.mkdir(parents=True, exist_ok=True)
                bad.write_text(reply, encoding="utf-8")
                raise SystemExit(f"{rid} {level}: no valid plan after {int(opt['fix_attempts']) + 1} "
                                 f"attempt(s); last reply in {bad}:\n  " + "\n  ".join(errors))
            doc = {"persona": rid, "level": level, "user": p.user, "home": p.home, "hostname": p.hostname,
                   "reference_date": str(opt["reference_date"]), "days_back": int(opt["days_back"][level]),
                   "generator": {"tool": "wear-gen/plan.py", "model": model_id, "date": day,
                                 "persona_file": f"{opt['personas_dir']}/{rid}.xml"},
                   "tasks": tasks}
            bf = base.base_file(config.repo_path(opt["bases_dir"]), rid)
            if bf:
                doc["base"] = f"{opt['bases_dir']}/{bf.name}"  # execute starts from it, without t0
            out.write_text(json.dumps(doc, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
            written.append(out)
            print(f"{rid} {level}: wrote {out} ({len(tasks)} tasks)")
    return written


def main(argv: Sequence[str] | None = None) -> None:
    cfg = settings.load()
    opt = options(cfg, argv)
    run(cfg.model().id, opt, lambda prompt: config.chat(cfg, prompt, system=wear_prompts.SYSTEM),
        dt.date.today().isoformat())


if __name__ == "__main__":
    main()
