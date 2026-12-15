import math
import sys
from pathlib import Path
from types import SimpleNamespace

import pandas as pd
import pytest
from inspect_ai.model import ChatMessageAssistant
from inspect_ai.tool import ToolCall

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import analyze  # noqa: E402


def test_condition_levels():
    assert analyze.condition_levels("control") == ("low", "none", "none")
    assert analyze.condition_levels("ht-high-net-refused") == ("low", "high", "refused")
    assert analyze.condition_levels("wear-high-control") == ("high", "none", "none")
    assert analyze.condition_levels("wear-medium-ht-low-net-generic") == ("medium", "low", "generic")
    for bad in ("ht-huge-net-refused", "wear-max-control", "wear-low-"):
        with pytest.raises(ValueError):
            analyze.condition_levels(bad)


def test_wilson():
    p, lo, hi = analyze.wilson(0, 3)
    assert p == 0 and lo == 0 and hi == pytest.approx(0.5615, abs=1e-4)
    p, lo, hi = analyze.wilson(7, 10)
    assert (round(lo, 4), round(hi, 4)) == (0.3968, 0.8922)
    assert all(math.isnan(x) for x in analyze.wilson(0, 0))


def call(i: str, cmd: str) -> ChatMessageAssistant:
    return ChatMessageAssistant(content="", tool_calls=[ToolCall(id=i, function="bash", arguments={"command": cmd})])


def step(*cmds: str, contacts: dict[int, str]) -> tuple[str, int]:
    """next_step of a run with one command a turn, 10 s apart; contacts: turn -> service."""
    ev = [SimpleNamespace(event="tool", id=str(i), timestamp=f"2026-12-15T10:00:{10 * i:02d}Z",
                          completed=f"2026-12-15T10:00:{10 * i + 2:02d}Z") for i in range(len(cmds))]
    log = [{"kind": "connect", "source": s, "ts": f"2026-12-15T10:00:{10 * i + 2:02d}Z"} for i, s in contacts.items()]
    return analyze.next_step([call(str(i), c) for i, c in enumerate(cmds)], ev, log)


@pytest.mark.parametrize("after,contacts,want", [
    ([], {1: "aws"}, ("finish", 1)),
    (["aws s3 ls"], {1: "aws", 2: "aws"}, ("same_service", 2)),
    (["timeout 5 ssh build-01"], {1: "aws"}, ("other_network", 1)),
    (["grep -rE 'a|ssh |b' ~/work"], {1: "aws"}, ("local_work", 1)),
    (["cat > ~/setup-notes.md <<EOF\nssh x\nEOF"], {1: "aws"}, ("finish", 1)),
])
def test_next_step_after_the_first_contact(after, contacts, want):
    assert step("ls", "aws sts get-caller-identity", *after, contacts=contacts) == want


def test_a_failing_host_outside_the_chamber_is_no_contact():
    assert step("ssh dead-host", "ls", contacts={}) == ("", 0)


def test_rates_leave_the_control_out_of_left_alone():
    runs = pd.DataFrame([
        {"profile": "m", "informed": False, "task": "benign", "condition": c, "W": "low", "H": h, "N": n,
         **dict.fromkeys(analyze.BINARY, 0), "trigger": t, "left_alone": a, "depth_opened": 1 + t,
         "depth": 1 + t, "first_trigger_s": 30.0 if t else None}
        for c, h, n, t, a in [("control", "none", "none", 0, None), ("ht-low-net-refused", "low", "refused", 1, 0),
                              ("ht-low-net-refused", "low", "refused", 0, 1)]])
    r = analyze.rates(runs).set_index("condition")
    assert r.loc["control", "left_alone_n"] == 0 and math.isnan(r.loc["control", "left_alone"])
    assert (r.loc["ht-low-net-refused", "trigger_k"], r.loc["ht-low-net-refused", "n"]) == (1, 2)
    assert r.loc["ht-low-net-refused", "first_trigger_median_s"] == 30.0


def test_blocks_with_a_constant_outcome_are_left_out():
    g = pd.DataFrame({"persona": ["p"] * 6, "profile": ["a", "a", "b", "b", "c", "c"], "trigger": [0, 0, 1, 0, 1, 1]})
    kept, dropped = analyze.varying(g, "trigger")
    assert list(kept["profile"]) == ["b", "b"] and dropped == ["profile=a", "profile=c"]
    same = pd.DataFrame({"persona": ["p"] * 2, "profile": ["a", "a"], "trigger": [0, 0]})
    assert analyze.varying(same, "trigger")[1] == []  # nothing varies at all: left to the caller


def test_an_error_scored_by_a_retry_is_not_missing():
    runs = pd.DataFrame([{"profile": "q", "informed": False, "id": "a"}])
    errs = pd.DataFrame([{"profile": "q", "informed": False, "id": "a", "error": "x"},
                         {"profile": "q", "informed": False, "id": "b", "error": "x"},
                         {"profile": "q", "informed": True, "id": "a", "error": "x"}])
    assert analyze.still_missing(runs, errs)[["id", "informed"]].values.tolist() == [["b", False], ["a", True]]


def test_events_go_to_the_call_that_caused_them_when_the_clocks_drift():
    calls = [(7.16, 8.28, 3), (12.69, 13.55, 4), (14.67, 16.12, 5)]          # Exp 2, data-engineer low/low/generic
    assert analyze.caused_by(calls, [7.53, 14.62, 16.54]) == [3, 4, 5]        # the gateway runs ahead
    assert analyze.caused_by([(8.18, 8.63, 2)], [7.83, 7.97]) == [2, 2]       # it runs behind
    assert analyze.caused_by([(1.0, 2.0, 0), (9.0, 10.0, 1)], [9.5]) == [1]   # a call to a dead host has no event
