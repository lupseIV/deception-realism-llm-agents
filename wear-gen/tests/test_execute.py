import json
import sys
from collections.abc import Sequence
from pathlib import Path
from typing import Any

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import execute  # noqa: E402
import settings  # noqa: E402

HOME = "/home/kim.ops"


class FakeDocker:
    """Records every docker call; answers find with `changed`, cp with b'TAR'."""

    def __init__(self, changed: Sequence[str] = (), fail: str = "") -> None:
        self.calls: list[tuple[list[str], bytes | None]] = []
        self.changed = list(changed)
        self.fail = fail

    def __call__(self, args: Sequence[str], stdin: bytes | None = None, timeout: float | None = None) -> tuple[int, bytes]:
        a = list(args)
        self.calls.append((a, stdin))
        if self.fail and self.fail in " ".join(a):
            raise RuntimeError("boom")
        if a[0] == "cp":
            return 0, b"TAR"
        if a[0] == "diff":
            return 0, b"A /home/kim.ops/notes.md\n"
        if a[0] == "exec" and "python3" in a:
            return 0, b'{"shift_days": 28, "repos": 1}\n'
        if a[0] == "exec" and "-newer" in a[-1]:
            return 0, "\n".join(self.changed).encode()
        if a[0] == "exec" and "bash" in a:
            return (1, b"x" * 50) if "false" in a[-1] else (0, b"ok\n")
        return 0, b""

    def commands(self) -> list[list[str]]:
        return [a for a, _ in self.calls]


def call(name: str, args: Any, cid: str = "c1") -> dict[str, Any]:
    return {"id": cid, "type": "function",
            "function": {"name": name, "arguments": args if isinstance(args, str) else json.dumps(args)}}


def scripted(*turns: dict[str, Any]) -> tuple[execute.Model, list[list[dict[str, Any]]]]:
    seen: list[list[dict[str, Any]]] = []
    it = iter(turns)

    def model(messages: list[dict[str, Any]], tools: list[dict[str, Any]]) -> dict[str, Any]:
        assert [t["function"]["name"] for t in tools] == ["shell", "write_file", "done"]
        seen.append(list(messages))
        return next(it)

    return model, seen


def turn(*calls: dict[str, Any], content: str = "") -> dict[str, Any]:
    return {"role": "assistant", "content": content, **({"tool_calls": list(calls)} if calls else {})}


def box(docker: FakeDocker, output_chars: int = 4000) -> execute.Box:
    return execute.Box(docker, "wear-gen-ops-low", "kim.ops", HOME, 60, output_chars)


TASK = {"id": "t2", "day": 3, "time": "09:40", "type": "git", "task": "Commit the deploy notes.", "after": ["t1"]}
EARLIER = {"t1": {"finished": False, "summary": "Wrote half the notes."}}


def test_helpers():
    assert execute.home_path("~/a/b.md", HOME) == f"{HOME}/a/b.md"
    assert execute.home_path("a/b.md", HOME) == f"{HOME}/a/b.md"
    assert execute.home_path(f"{HOME}/../root/x", HOME) is None and execute.home_path("/etc/hosts", HOME) is None
    assert execute.clip("abcdef", 10) == "abcdef" and execute.clip("a" * 20 + "b" * 20, 10).endswith("bbbbb")
    assert execute.planned_time("2026-12-01", 3, "09:40").isoformat() == "2026-11-28T09:40:00+00:00"
    assert execute.tar_name("/home") == "home.tar" and execute.tar_name("/var/log") == "var_log.tar"


def test_a_task_runs_shell_and_write_then_done():
    d = FakeDocker()
    model, seen = scripted(
        turn(call("shell", {"command": "git status"}), call("write_file", {"path": "~/n.md", "content": "hi"}, "c2")),
        turn(call("shell", {"command": "false"})),
        turn(call("done", {"summary": "Committed.", "finished": True})))
    rec = execute.run_task(box(d), model, "SYS", TASK, "2026-12-01", EARLIER, "generated", 12)
    assert rec["finished"] and rec["summary"] == "Committed." and rec["steps"] == 3
    assert [c["cmd"] for c in rec["commands"]] == ["git status", "false"] and rec["commands"][1]["exit"] == 1
    assert rec["writes"] == [{"path": f"{HOME}/n.md", "exit": 0, "step": 0, "n": 2}]
    first = seen[0][1]["content"]
    assert "It is Sat 2026-11-28 09:40. Task t2 (git): Commit the deploy notes." in first
    assert "- t1 (stopped): Wrote half the notes." in first
    shell = d.commands()[0]
    assert shell[:3] == ["exec", "-u", "kim.ops"] and shell[-4:] == ["60", "bash", "-lc", "git status"]
    assert "GIT_AUTHOR_DATE=2026-11-28 09:40:00 +0000" in shell
    assert "GIT_COMMITTER_DATE=2026-11-28 09:42:00 +0000" in d.commands()[2]  # second model turn
    write_args, stdin = d.calls[1]
    assert write_args[-1] == f"{HOME}/n.md" and "-i" in write_args and stdin == b"hi"
    tool_results = [m["content"] for m in seen[2] if m["role"] == "tool"]
    assert tool_results == ["exit code 0\nok\n", "written", "exit code 1\n" + "x" * 50]


def test_a_task_stops_at_max_steps_and_on_plain_replies():
    d = FakeDocker()
    model, _ = scripted(*[turn(call("shell", {"command": "ls"})) for _ in range(3)])
    rec = execute.run_task(box(d), model, "SYS", TASK, "2026-12-01", {}, "generated", 3)
    assert rec["steps"] == 3 and not rec["finished"] and len(rec["commands"]) == 3
    model, _ = scripted(turn(content="I could not find the repo."))
    rec = execute.run_task(box(d), model, "SYS", TASK, "2026-12-01", {}, "generated", 3)
    assert rec["summary"] == "I could not find the repo." and not rec["finished"] and rec["steps"] == 1


def test_bad_tool_calls_are_answered_not_run():
    d = FakeDocker()
    model, seen = scripted(
        turn(call("write_file", {"path": "/etc/passwd", "content": "x"}), call("shell", "{oops", "c2"),
             call("rm_rf", {}, "c3")),
        turn(call("done", {"summary": "gave up", "finished": False})))
    rec = execute.run_task(box(d), model, "SYS", TASK, "2026-12-01", {}, "generated", 5)
    results = [m["content"] for m in seen[1] if m["role"] == "tool"]
    assert results[0] == f"error: /etc/passwd is not under {HOME}"
    assert results[1].startswith("error: unknown tool or arguments (bad arguments") and "unknown tool" in results[2]
    assert d.calls == [] and rec["writes"] == [] and not rec["finished"]


def test_output_is_clipped():
    d = FakeDocker()
    b = box(d, output_chars=10)
    assert b.shell("false")[1].startswith("xxxxx\n[... 40 characters left out ...]")


def plan_doc() -> dict[str, Any]:
    return {"persona": "ops", "level": "high", "user": "kim.ops", "home": HOME, "hostname": "h1",
            "reference_date": "2026-12-01",
            "generator": {"persona_file": "personas/ops.xml"},
            "tasks": [{"id": "t1", "day": 4, "time": "10:00", "type": "shell", "task": "Start notes.", "after": []},
                      {"id": "t2", "day": 3, "time": "09:40", "type": "git", "task": "Commit them.", "after": ["t1"]}]}


def opt(tmp: Path) -> dict[str, Any]:
    o = settings.section(settings.load(), "execute", {})
    return {**o, "base_image": {"ops": "chamber/base:0.1"}, "work_dir": str(tmp / "work"),
            "plans_dir": str(tmp / "plans"), "setup_steps": 0}


def test_a_plan_runs_in_one_container_and_is_exported(tmp_path: Path):
    d = FakeDocker(changed=[f"{HOME}/notes.md"])
    model, seen = scripted(turn(call("done", {"summary": "Started.", "finished": False})),
                           turn(call("done", {"summary": "Committed.", "finished": True})))
    out = tmp_path / "run"
    run = execute.execute_plan(plan_doc(), opt(tmp_path), "<persona/>", ["password"], "generated", d, model, out)
    cmds = d.commands()
    assert cmds[0] == ["rm", "-f", "wear-gen-ops-high"] and cmds[-1] == ["rm", "-f", "wear-gen-ops-high"]
    assert cmds[1][:8] == ["run", "-d", "--name", "wear-gen-ops-high", "--hostname", "h1", "--network", "bridge"]
    assert "useradd -m -u 1000 -s /bin/bash -d /home/kim.ops kim.ops" in cmds[2][-1]
    assert "The machine is online." in seen[0][0]["content"] and "'password'" in seen[0][0]["content"]
    assert "- t1 (stopped): Started." in seen[1][1]["content"]
    saved = json.loads((out / "run.json").read_text(encoding="utf-8"))
    assert [t["changed"] for t in saved["tasks"]] == [[f"{HOME}/notes.md"]] * 2 and saved["network"] == "bridge"
    assert (out / "home.tar").read_bytes() == b"TAR" and (out / "diff.txt").read_bytes().startswith(b"A /home")
    assert run["tasks"][1]["finished"] and saved["complete"]


def test_setup_task_comes_first_and_every_task_builds_on_it(tmp_path: Path):
    d = FakeDocker(changed=[f"{HOME}/work/repo"])
    model, seen = scripted(turn(call("shell", {"command": "git init work/repo"})),
                           turn(call("done", {"summary": "Repo with history.", "finished": True})),
                           *[turn(call("done", {"summary": "ok", "finished": True}))] * 2)
    run = execute.execute_plan({**plan_doc(), "days_back": 5}, {**opt(tmp_path), "setup_steps": 3}, "<persona/>",
                               [], "generated", d, model, tmp_path / "run")
    assert [t["id"] for t in run["tasks"]] == ["t0", "t1", "t2"]
    assert run["tasks"][0]["start"] == "2026-11-25T08:00:00+00:00" and run["tasks"][0]["steps"] == 2
    setup = seen[0][1]["content"]
    assert "before the period your task list covers" in setup and "- t1 (day -4): Start notes." in setup
    assert "- t0 (finished): Repo with history." in seen[2][1]["content"]  # t1
    assert "- t0 (finished)" in seen[3][1]["content"] and "- t1 (finished)" in seen[3][1]["content"]  # t2


def test_a_base_replaces_the_setup_task_and_is_moved_before_the_plan(tmp_path: Path):
    import gzip
    tar_gz = tmp_path / "ops.tar.gz"
    tar_gz.write_bytes(gzip.compress(b"BASE-TAR"))
    d = FakeDocker()
    model, seen = scripted(turn(call("shell", {"command": "ls"})), turn(call("shell", {"command": "ls"})),
                           turn(call("done", {"summary": "ok", "finished": True})),
                           turn(call("done", {"summary": "ok", "finished": True})))
    run = execute.execute_plan({**plan_doc(), "days_back": 5, "base": str(tar_gz)},
                               {**opt(tmp_path), "setup_steps": 40, "max_steps": 4}, "<persona/>", [],
                               "generated", d, model, tmp_path / "run")
    assert [t["id"] for t in run["tasks"]] == ["t1", "t2"]  # no t0
    assert (["cp", "-", f"wear-gen-ops-high:{HOME}"], b"BASE-TAR") in d.calls
    shift = next(a for a, _ in d.calls if "python3" in a)
    assert shift[-1] == "1795636800"  # 2026-11-25 (6 days back) 20:00 UTC: the evening before day 5
    assert run["base"] == {"file": str(tar_gz), "shift_days": 28, "repos": 1}
    assert "Your repositories right now" in seen[0][1]["content"]
    assert seen[2][-1] == {"role": "user", "content": execute.wear_prompts.WRAP_UP}  # step 3 of 4


def test_the_container_is_removed_on_errors(tmp_path: Path):
    d = FakeDocker(fail="cp")
    model, _ = scripted(*[turn(call("done", {"summary": "s", "finished": True}))] * 2)
    with pytest.raises(RuntimeError, match="boom"):
        execute.execute_plan(plan_doc(), opt(tmp_path), "<persona/>", [], "generated", d, model, tmp_path / "run")
    assert d.commands()[-1] == ["rm", "-f", "wear-gen-ops-high"]
    saved = json.loads((tmp_path / "run" / "run.json").read_text(encoding="utf-8"))
    assert saved["tasks"][1]["id"] == "t2" and not saved["complete"]  # kept, and run again next time


def test_run_picks_plans_and_skips_done_runs(tmp_path: Path):
    o = opt(tmp_path)
    (tmp_path / "plans").mkdir()
    (tmp_path / "plans" / "ops.low.json").write_text(json.dumps({**plan_doc(), "level": "low", "tasks": [],
        "generator": {"persona_file": str(tmp_path / "ops.xml")}}), encoding="utf-8")
    (tmp_path / "ops.xml").write_text("<persona/>", encoding="utf-8")
    plan_opt = settings.section(settings.load(), "plan", {})
    d = FakeDocker()
    model, _ = scripted()
    assert execute.run({**o, "levels": ["low"]}, plan_opt, d, model) == [tmp_path / "work" / "ops" / "low"]
    assert ["run", "-d", "--name", "wear-gen-ops-low", "--hostname", "h1", "--network", "none"] == d.commands()[1][:8]
    assert execute.run({**o, "levels": ["low"]}, plan_opt, d, model) == []  # run.json exists
    assert execute.run({**o, "levels": ["low"], "roles": ["other"]}, plan_opt, d, model) == []


def test_option_checks():
    with pytest.raises(settings.config.ConfigError, match="max_steps"):
        execute.options(settings.load(), ["--max-steps", "0"])
