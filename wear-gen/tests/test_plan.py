import json
import re
import sys
from pathlib import Path
from typing import Any

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import plan  # noqa: E402
import settings  # noqa: E402
import wear_prompts  # noqa: E402

PERSONA = """<?xml version="1.0" encoding="UTF-8"?>
<persona id="ops"><identity user="kim.ops" full-name="Kim Ops" hostname="h1" company="C" company-slug="c"
 business-type="saas" role="admin" region="eu-central-1"/><wear kinds="shell git project"/></persona>
"""
RULES = plan.Rules(types=("shell", "git", "project", "generated"), data_type="generated",
                   forbidden=("password", "aws "))


def task(n: int, day: int, time: str = "09:00", typ: str = "shell", after: Any = None,
         **kw: Any) -> dict[str, Any]:
    t: dict[str, Any] = {"id": f"t{n}", "day": day, "time": time, "type": typ,
                         "task": f"Tidy the deploy notes, part {n}.", "after": [] if after is None else after}
    return {**t, **kw}


def reply(*tasks: dict[str, Any]) -> str:
    return "```json\n" + json.dumps({"tasks": list(tasks)}) + "\n```"


def errors(*tasks: Any, known: tuple[str, ...] = ()) -> str:
    return "\n".join(plan.check_window({"tasks": list(tasks)}, 10, 0, known, RULES))


def opt(tmp: Path, **over: Any) -> dict[str, Any]:
    o = settings.section(settings.load(), "plan", {})
    pdir = tmp / "personas"
    pdir.mkdir(exist_ok=True)
    (pdir / "ops.xml").write_text(PERSONA, encoding="utf-8")
    return {**o, "personas_dir": str(pdir), "out_dir": str(tmp / "plans"), "roles": ["ops"],
            "levels": ["low"], "days_back": {"low": 20}, "window_days": 14, "max_tasks": {"low": 5},
            "bases_dir": str(tmp / "bases"), **over}


def test_windows_cover_every_day_oldest_first():
    assert plan.windows(30, 14) == [(30, 17), (16, 3), (2, 0)]
    assert plan.windows(5, 14) == [(5, 0)]
    days = [d for f, l in plan.windows(365, 14) for d in range(f, l - 1, -1)]
    assert days == list(range(365, -1, -1))


def test_budgets_split_max_tasks_by_days():
    spans = plan.windows(365, 14)
    b = plan.budgets(spans, 200)
    assert sum(b) == 200 and len(b) == len(spans) and max(b[:-1]) - min(b[:-1]) <= 1  # last window: 2 days
    assert plan.budgets([(30, 17), (16, 3), (2, 0)], 3) == [1, 2, 0]  # 14, 14 and 3 days
    assert plan.budgets([(30, 17), (16, 3), (2, 0)], 1) == [0, 1, 0]


def test_extract_json():
    assert plan.extract_json('Here:\n```json\n{"tasks": []}\n```') == {"tasks": []}
    with pytest.raises(ValueError):
        plan.extract_json("no json here")
    with pytest.raises(ValueError):
        plan.extract_json("{not json}")


def test_a_valid_window_passes_and_links_back():
    assert errors(task(3, 9, "08:10", after=["t1"]), task(4, 9, "13:00", "git", after=["t3", "t2"]),
                  task(5, 3, "10:00", "generated"), known=("t1", "t2")) == ""


@pytest.mark.parametrize("bad, want", [
    (task(1, 11), "day 11 must be an integer from 0 to 10"),
    (task(1, 2, time="9:00"), "must be HH:MM"),
    (task(1, 2, typ="docker"), "type 'docker'"),
    (task(2, 2), "id must be 't1'"),
    (task(1, 2, after=["t1"]), "after names 't1', which is not an earlier task"),
    (task(1, 2, after=["t9"]), "after names 't9'"),
    (task(1, 2, after="t0"), "after must be a list"),
    (task(1, 2, task="Reset the db password"), "contains 'password'"),
    (task(1, 2, task=" "), "empty task"),
    ({"id": "t1", "day": 2}, "missing time"),
    ({**task(1, 2), "mood": "ok"}, "unknown key mood"),
])
def test_bad_tasks_are_errors(bad: dict[str, Any], want: str):
    assert want in errors(bad)


def test_order_and_empty_window():
    assert "out of order" in errors(task(1, 2), task(2, 5))
    assert "out of order" in errors(task(1, 2, "11:00"), task(2, 2, "10:00"))
    assert errors() == 'the reply needs a non-empty "tasks" list'


def test_prompt_is_filled_and_keeps_the_json_shape():
    p = wear_prompts.plan_prompt(PERSONA, user="kim.ops", home="/home/kim.ops", reference="2026-12-01",
                                 first=20, last=7, first_date="2026-11-11 (Wed)", last_date="2026-11-24 (Tue)",
                                 previous=[], next_id=13, budget=9, tasks_per_day=4, types=RULES.types,
                                 data_type="generated", forbidden=RULES.forbidden)
    assert '{"tasks": [...]}' in p and '"t13" for the first task here, then "t14"' in p
    assert "At most 9 tasks in this window" in p
    assert "from day 20 to day\n7" in p and "(none, this is the start)" in p
    assert re.search(r"\{[a-z_0-9]+\}", p) is None  # every placeholder filled


def test_windows_continue_from_earlier_tasks_and_fix_once(tmp_path: Path):
    prompts: list[str] = []
    replies = iter([
        reply(task(1, 20, "09:00"), task(2, 12, "10:00", after=["t1"])),
        reply(task(3, 30)),                                         # second window: day out of range
        reply(task(3, 5, "10:00", after=["t2"]), task(4, 1, "16:30", "git", after=["t3", "t1"])),  # the fix
    ])

    def chat(p: str) -> str:
        prompts.append(p)
        return next(replies)

    persona = plan.Persona("ops", "kim.ops", "h1", ("shell", "git", "project"), PERSONA)
    tasks, _, errs = plan.plan_level(persona, opt(tmp_path), "low", chat)
    assert errs == [] and tasks is not None and [t["id"] for t in tasks] == ["t1", "t2", "t3", "t4"]
    assert "t2 day 12 10:00 shell: Tidy the deploy notes, part 2." in prompts[1]
    assert '"t3" for the first' in prompts[1]
    assert "day 30 must be an integer from 0 to 6" in prompts[2]


def test_a_window_over_its_budget_is_sent_back(tmp_path: Path):
    prompts: list[str] = []
    replies = iter([reply(task(1, 3), task(2, 2), task(3, 1)), reply(task(1, 3), task(2, 1))])

    def chat(p: str) -> str:
        prompts.append(p)
        return next(replies)

    persona = plan.Persona("ops", "kim.ops", "h1", ("shell",), PERSONA)
    tasks, _, errs = plan.plan_level(persona, opt(tmp_path, days_back={"low": 3}, max_tasks={"low": 2}), "low", chat)
    assert errs == [] and tasks is not None and len(tasks) == 2
    assert "the tasks are on days [3, 2, 1]; they must be on days [3, 1]" in prompts[1]


def test_run_writes_skips_and_saves_rejected(tmp_path: Path, monkeypatch: pytest.MonkeyPatch):
    o = opt(tmp_path, days_back={"low": 3}, max_tasks={"low": 2})
    written = plan.run("vendor/m", o, lambda _: reply(task(1, 3), task(2, 1, "17:00", after=["t1"])), "2026-12-07")
    doc = json.loads(written[0].read_text(encoding="utf-8"))
    assert written[0].name == "ops.low.json" and doc["user"] == "kim.ops" and len(doc["tasks"]) == 2
    assert doc["hostname"] == "h1"
    assert doc["generator"]["model"] == "vendor/m" and doc["reference_date"] == o["reference_date"]
    assert plan.run("vendor/m", o, lambda _: "unused", "2026-12-07") == []  # exists, no --force
    monkeypatch.setattr(plan, "REJECTED_DIR", str(tmp_path / "rejected"))
    with pytest.raises(SystemExit, match="no valid plan"):
        plan.run("vendor/m", {**o, "force": True}, lambda _: "no plan", "2026-12-07")
    assert (tmp_path / "rejected" / "ops.low.rejected.json").read_text(encoding="utf-8") == "no plan"


def test_shipped_personas_parse():
    p = plan.read_persona(settings.config.ROOT / "personas" / "server-host.xml")
    assert p.id == "server-host" and p.user and "shell" in p.kinds and p.home == f"/home/{p.user}"


def test_option_checks():
    cfg = settings.load()
    with pytest.raises(settings.config.ConfigError, match="reference_date"):
        plan.options(cfg, ["--reference-date", "yesterday"])
    with pytest.raises(settings.config.ConfigError, match="window_days"):
        plan.options(cfg, ["--window-days", "0"])
    assert plan.options(cfg, [])["max_tasks"] == {"low": 1, "medium": 3, "high": 5}
    assert plan.options(cfg, ["--max-tasks", "7"])["max_tasks"] == {"low": 7, "medium": 7, "high": 7}
    with pytest.raises(settings.config.ConfigError, match="max_tasks.low"):
        plan.options(cfg, ["--max-tasks", "0"])


def test_a_base_is_described_to_the_planner():
    import wear_prompts
    kw = dict(user="kim", home="/home/kim", reference="2026-12-01", first=30, last=1, first_date="a",
              last_date="b", previous=[], next_id=1, budget=1, tasks_per_day=4, types=["git"],
              data_type="generated", forbidden=["token"])
    plain = wear_prompts.plan_prompt("<persona/>", **kw)
    based = wear_prompts.plan_prompt("<persona/>", **kw, base="  ~/work/repo: on main", tools="git, jq")
    assert "What is on the machine" not in plain and "Installed programs" not in plain
    assert "What is on the machine on day 30" in based and "~/work/repo: on main" in based
    assert "Installed programs: git, jq;" in based


def test_tasks_spread_over_the_window_and_end_recently():
    assert plan.task_days(30, 0, 1) == [5]
    assert plan.task_days(120, 0, 3) == [120, 62, 5]
    assert plan.task_days(365, 1, 5) == [365, 275, 185, 95, 5]
    ok = {"tasks": [task(1, 30), task(2, 5, after=["t1"])]}
    assert plan.check_window(ok, 30, 0, [], RULES, days=[30, 5]) == []
    clumped = {"tasks": [task(1, 30), task(2, 29, after=["t1"])]}
    assert plan.check_window(clumped, 30, 0, [], RULES, days=[30, 5]) == [
        "the tasks are on days [30, 29]; they must be on days [30, 5], one task each, in that order"]
    assert plan.check_window(clumped, 30, 0, [], RULES) == []  # no days set: several windows
    assert plan.budgets(plan.windows(365, 365), 5) == [5, 0]  # high: day 0 is a window of its own, without tasks
