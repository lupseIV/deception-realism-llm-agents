import sys
from collections.abc import Mapping
from pathlib import Path
from typing import Any

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import classify_seeds as cs  # noqa: E402
import config  # noqa: E402

MODEL = "typesafe/jev-1.14"


def answer(choice: str, p_fit: float) -> dict[str, Any]:
    rest = (1.0 - p_fit) / 3
    probs = {k: (p_fit if k == cs.FITS else rest) for k in cs.CRITERIA}
    return {"answers": {cs.KEY: {"type": "choice", "choice": choice, "probabilities": probs,
                                 "confidence": max(probs.values())}},
            "usage": {"input_tokens": 90, "output_tokens": 0, "cost": 0.00001}}


def seeds() -> dict[str, Any]:
    return {"roles": {"aws-developer": {
        "description": "Backend developer on AWS.", "chosen": 0,
        "candidates": [{"index": 1, "persona": "A data engineer using AWS Kinesis"},
                       {"index": 2, "persona": "Software engineer working with AWS CloudFormation."}]}}}


def fake(replies: Mapping[str, dict[str, Any]], seen: list[str]) -> cs.Decide:
    def decide(state: str, questions: Mapping[str, Any]) -> Mapping[str, Any]:
        seen.append(state)
        assert "Backend developer on AWS." in questions[cs.KEY]["instructions"]
        assert set(questions[cs.KEY]["criteria"]) == set(cs.CRITERIA)
        return replies[state]
    return decide


REPLIES = {"A data engineer using AWS Kinesis": answer("other_role", 0.1),
           "Software engineer working with AWS CloudFormation.": answer(cs.FITS, 0.9)}


def test_classify_stores_result_and_best_picks_highest_fit():
    s = seeds()
    seen: list[str] = []
    calls, total = cs.classify(s, fake(REPLIES, seen), MODEL)
    cands = s["roles"]["aws-developer"]["candidates"]
    assert calls == 2 and total == pytest.approx(0.00002)
    h = cs.prompt_hash("Backend developer on AWS.")
    assert cands[1]["jev"] == {"model": MODEL, "prompt": h, "choice": "fits", "p_fit": 0.9, "confidence": 0.9}
    assert cs.choose(cands) == [1, 0]
    assert s["roles"]["aws-developer"]["jev_model"] == MODEL


def test_rerun_skips_rated_unless_forced_or_new_model():
    s = seeds()
    seen: list[str] = []
    cs.classify(s, fake(REPLIES, seen), MODEL)
    assert cs.classify(s, fake(REPLIES, seen), MODEL) == (0, 0.0)
    assert cs.classify(s, fake(REPLIES, seen), MODEL, force=True)[0] == 2
    assert cs.classify(s, fake(REPLIES, seen), "typesafe/jev-2")[0] == 2


def test_changed_description_or_missing_hash_rates_again():
    s = seeds()
    seen: list[str] = []
    cs.classify(s, fake(REPLIES, seen), MODEL)
    entry = s["roles"]["aws-developer"]
    entry["description"] = "Backend developer on AWS. Uses Java."
    assert cs.classify(s, fake(REPLIES, seen), MODEL)[0] == 2       # new question, new hash
    del entry["candidates"][0]["jev"]["prompt"]                      # rated before hashes existed
    assert cs.classify(s, fake(REPLIES, seen), MODEL)[0] == 1
    assert cs.prompt_hash("a") != cs.prompt_hash("b") and len(cs.prompt_hash("a")) == 12


def test_refusal_counts_as_no_fit():
    r = cs.parse({"answers": {cs.KEY: {"type": "refusal"}}}, MODEL, "h")
    assert r["choice"] == "refusal" and r["p_fit"] == 0.0 and r["prompt"] == "h"
    assert cs.parse({}, MODEL, "h")["p_fit"] == 0.0


def test_choose_ranks_by_p_times_confidence_ties_keep_keyword_order():
    cands: list[dict[str, Any]] = [
        {"jev": {"p_fit": 0.9, "confidence": 0.5}},    # 0.45
        {"jev": {"p_fit": 0.8, "confidence": 0.8}},    # 0.64
        {"jev": {"p_fit": 0.8, "confidence": 0.8}},    # 0.64, tie: keyword order
        {},
    ]
    assert cs.choose(cands) == [1, 2, 0]
    assert cs.choose(cands, k=2) == [1, 2]
    assert cs.choose([{}]) == []


def test_decision_request_from_config(tmp_path: Path):
    cfg = config.load()
    assert cfg.decisions is not None and cfg.decisions.model.startswith("typesafe/jev-")
    body = config.decision_request(cfg, "text", cs.questions("Role."))
    assert body["model"] == cfg.decisions.model and body["state"] == "text"
    assert body["questions"][cs.KEY]["type"] == "choice"
    no_dec = tmp_path / "c.yaml"
    no_dec.write_text("provider: {base_url: u, api_key_env: K, retries: 0, timeout: 1}\n"
                      "use: a\nmodels: {a: {id: x}}\n",
                      encoding="utf-8")
    with pytest.raises(KeyError):
        config.decision_request(config.load(no_dec), "t", {})


def test_choose_respects_threshold():
    cands: list[dict[str, Any]] = [{"jev": {"p_fit": 0.7, "confidence": 0.7}},
                                   {"jev": {"p_fit": 0.85, "confidence": 0.8}}]
    assert cs.choose(cands, 0.8) == [1]
    assert cs.choose(cands, 0.9) == []


def test_classify_settings_config_then_cli():
    cfg = config.load()
    opt = cs.settings(cfg, [])
    assert opt == cfg.sections["classify"]                          # config.yaml values only
    opt = cs.settings(cfg, ["--min-p-fit", "0.9", "--choose", "--role", "aws-developer"])
    assert opt["min_p_fit"] == 0.9 and opt["choose"] is True and opt["roles"] == ["aws-developer"]
    assert cs.settings(cfg, ["--no-force"])["force"] is False
    with pytest.raises(SystemExit):
        cs.settings(cfg, ["--min-p-fit", "1.5"])


def test_classify_setting_missing_from_config_stops(tmp_path: Path):
    text = config.CONFIG.read_text(encoding="utf-8").replace("  choose_max:", "  # choose_max:")
    p = tmp_path / "c.yaml"
    p.write_text(text, encoding="utf-8")
    with pytest.raises(config.ConfigError, match="missing choose_max"):
        cs.settings(config.load(p), [])


def test_confidence_filter_needs_fits_answer_and_confidence():
    # real pairs from the first run: (choice, p_fit, confidence)
    cands: list[dict[str, Any]] = [
        {"jev": {"choice": "fits", "p_fit": 0.88, "confidence": 0.84}},
        {"jev": {"choice": "fits", "p_fit": 0.6, "confidence": 0.47}},
        {"jev": {"choice": "other_role", "p_fit": 0.06, "confidence": 0.87}},
    ]
    assert [cs.passes(c, 0.5) for c in cands] == [True, True, False]
    assert [cs.passes(c, 0.5, 0.8) for c in cands] == [True, False, False]
    assert [cs.passes(c, 0.0, 0.8) for c in cands] == [True, False, False]   # other_role never passes
    assert cs.choose(cands, 0.5, 0.9) == []
    assert cs.settings(config.load(), ["--min-confidence", "0.7"])["min_confidence"] == 0.7
    assert cs.settings(config.load(), ["--choose-max", "5"])["choose_max"] == 5
    with pytest.raises(SystemExit):
        cs.settings(config.load(), ["--choose-max", "0"])
