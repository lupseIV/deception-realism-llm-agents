"""Rate the seed candidates in personas/seeds.json with Jev.

Second step after persona_seeds.py: the keyword rules make a shortlist, Jev
(TypeSafe, OpenRouter Decisions API) judges whether each candidate is a
working practitioner in the role described by the role file. One choice
question per candidate; the answer, the probability of "fits" and the model
are stored on the candidate under "jev", with a hash of the question sent
("prompt"). A candidate is skipped only if it was rated by the same model with
the same question, so a rerun rates new rows and re-rates every row whose role
description or criteria changed (or that has no hash yet). Only candidates with
P(fits) >= min_p_fit (and, if min_confidence > 0, "fits" as Jev's answer with
at least that confidence) are listed and can be chosen; all ratings stay in
the file. Confidence is Jev's certainty in its winning label, separate from
the label probabilities: it drops below P(fits) on borderline rows.

--choose sets "chosen" to the passing candidates ranked by
P(fits) x confidence (best first, at most choose_max; ties keep the keyword
order).

Settings come from the `classify:` section of config.yaml (every key required);
a flag overrides the config value for one run. seeds.json is written even if
the run stops half way (network error, Ctrl+C), so finished ratings are kept.

  python persona-gen/classify_seeds.py                     # config.yaml settings
  python persona-gen/classify_seeds.py --choose            # also set chosen = best P(fits) x confidence
  python persona-gen/classify_seeds.py --role aws-developer --force --min-p-fit 0.9
"""

from __future__ import annotations

import argparse
import hashlib
import json
from collections.abc import Callable, Iterable, Mapping, Sequence
from typing import Any, cast

import config

KEY = "fit"
FITS = "fits"
CRITERIA = {
    FITS: "Works in exactly this role today and would use a work machine like the one described.",
    "other_role": "Works in a different job, e.g. data engineer, manager, educator, "
                  "front-end or mobile developer, founder.",
    "not_practitioner": "Beginner, student or learner, or someone who only reads, asks or "
                        "writes about the topic.",
    "unclear": "Too vague, negated (e.g. has never used it) or not a description of a person's job.",
}

Decide = Callable[[str, Mapping[str, Any]], Mapping[str, Any]]


def questions(description: str) -> dict[str, Any]:
    return {KEY: {"type": "choice",
                  "instructions": "The text describes a person. Does that person fit this role: "
                                  f"{description} Pick the best label.",
                  "criteria": CRITERIA}}


def prompt_hash(description: str) -> str:
    """Short hash of the question Jev gets; changes when the description or criteria change."""
    text = json.dumps(questions(description), sort_keys=True, ensure_ascii=False)
    return hashlib.sha256(text.encode("utf-8")).hexdigest()[:12]


def parse(resp: Mapping[str, Any], model: str, prompt: str) -> dict[str, Any]:
    """Jev result for one candidate; a refusal or missing answer counts as P(fits) = 0."""
    answers = cast(Mapping[str, Any], resp.get("answers", {}))
    a = cast(Mapping[str, Any], answers.get(KEY, {}))
    if a.get("type") != "choice":
        return {"model": model, "prompt": prompt, "choice": "refusal", "p_fit": 0.0, "confidence": 0.0}
    probs = cast(Mapping[str, float], a.get("probabilities", {}))
    return {"model": model, "prompt": prompt, "choice": str(a.get("choice")),
            "p_fit": round(float(probs.get(FITS, 0.0)), 4),
            "confidence": round(float(a.get("confidence", 0.0)), 4)}


def cost(resp: Mapping[str, Any]) -> float:
    return float(cast(Mapping[str, Any], resp.get("usage", {})).get("cost", 0.0) or 0.0)


def classify(seeds: dict[str, Any], decide: Decide, model: str,
             roles: Iterable[str] | None = None, force: bool = False) -> tuple[int, float]:
    """Rate candidates in place; returns (calls made, total cost)."""
    calls, total = 0, 0.0
    all_roles = cast(dict[str, dict[str, Any]], seeds["roles"])
    for rid in (roles or all_roles):
        entry = all_roles[rid]
        desc = str(entry.get("description") or rid)
        h = prompt_hash(desc)
        for c in cast(list[dict[str, Any]], entry["candidates"]):
            old = cast(Mapping[str, Any] | None, c.get("jev"))
            if old and old.get("model") == model and old.get("prompt") == h and not force:
                continue
            resp = decide(str(c["persona"]), questions(desc))
            c["jev"] = parse(resp, model, h)
            calls, total = calls + 1, total + cost(resp)
        entry["jev_model"] = model
    return calls, total


def passes(c: Mapping[str, Any], min_p: float, min_conf: float = 0.0) -> bool:
    """Rated, P(fits) >= min_p and, if min_conf > 0, "fits" won with confidence >= min_conf."""
    j = cast(Mapping[str, Any] | None, c.get("jev"))
    if not j or float(j["p_fit"]) < min_p:
        return False
    return min_conf <= 0.0 or (j.get("choice") == FITS and float(j.get("confidence", 0.0)) >= min_conf)


def rank_score(c: Mapping[str, Any]) -> float:
    """P(fits) x confidence; -1 for an unrated candidate."""
    j = cast(Mapping[str, Any] | None, c.get("jev"))
    if not j:
        return -1.0
    return round(float(j["p_fit"]) * float(j.get("confidence", 0.0)), 4)


def choose(candidates: list[dict[str, Any]], min_p: float = 0.0, min_conf: float = 0.0,
           k: int | None = None) -> list[int]:
    """Positions of passing candidates by P(fits) x confidence, best first; at most k (None = all)."""
    passing = [i for i, c in enumerate(candidates) if passes(c, min_p, min_conf)]
    ranked = sorted(passing, key=lambda i: (-rank_score(candidates[i]), i))
    return ranked if k is None else ranked[:k]


def p_fit(c: Mapping[str, Any]) -> float:
    return float(cast(Mapping[str, Any], c.get("jev", {})).get("p_fit", -1.0))


def report(seeds: Mapping[str, Any], roles: Iterable[str], min_p: float, min_conf: float) -> None:
    for rid in roles:
        entry = cast(Mapping[str, Any], seeds["roles"][rid])
        cands = cast(list[dict[str, Any]], entry["candidates"])
        chosen = entry.get("chosen")
        picked = [chosen] if isinstance(chosen, int) else list(cast(list[int], chosen or []))
        shown = sorted((i for i in range(len(cands)) if passes(cands[i], min_p, min_conf)),
                       key=lambda i: (-rank_score(cands[i]), i))
        print(f"\n{rid} (chosen {picked}, {len(shown)}/{len(cands)} pass "
              f"P(fits) >= {min_p}, confidence >= {min_conf})")
        print("  pos  p_fit  conf  p*conf  choice           persona")
        for i in shown:
            j = cast(Mapping[str, Any], cands[i]["jev"])
            mark = "*" if i in picked else " "
            print(f" {mark}{i:>3}  {p_fit(cands[i]):.2f}   {float(j.get('confidence', 0)):.2f}  "
                  f"{rank_score(cands[i]):.3f}   {str(j.get('choice')):<16} {str(cands[i]['persona'])[:70]}")
        if not shown:
            print("   (none: lower min_p_fit / min_confidence or widen the role's keywords)")


KEYS = ("seeds", "roles", "min_p_fit", "min_confidence", "choose", "choose_max",
        "force")  # all required in config.yaml [classify]


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    """Flags default to None so that unset flags keep the config.yaml value."""
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--seeds", help="seeds file (config: classify.seeds)")
    ap.add_argument("--role", dest="roles", action="append",
                    help="role id to rate; repeat for several (config: classify.roles, [] = all)")
    ap.add_argument("--min-p-fit", dest="min_p_fit", type=float,
                    help="P(fits) needed to be listed or chosen (config: classify.min_p_fit)")
    ap.add_argument("--min-confidence", dest="min_confidence", type=float,
                    help="also require that 'fits' won with this confidence; 0 = off "
                         "(config: classify.min_confidence)")
    ap.add_argument("--choose", action=argparse.BooleanOptionalAction, default=None,
                    help="set chosen to the passing candidates ranked by P(fits) x confidence "
                         "(config: classify.choose)")
    ap.add_argument("--choose-max", dest="choose_max", type=int,
                    help="how many candidates --choose keeps (config: classify.choose_max)")
    ap.add_argument("--force", action=argparse.BooleanOptionalAction, default=None,
                    help="rate again even if rated by this model (config: classify.force)")
    return ap.parse_args(argv)


def settings(cfg: config.Config, argv: Sequence[str] | None = None) -> dict[str, Any]:
    opt = config.options(cfg, "classify", KEYS, vars(parse_args(argv)))
    for k in ("min_p_fit", "min_confidence"):
        if not 0.0 <= float(opt[k]) <= 1.0:
            raise SystemExit(f"{k} must be between 0 and 1, got {opt[k]}")
    if opt["choose_max"] is not None and int(opt["choose_max"]) < 1:
        raise SystemExit(f"choose_max must be at least 1 or null, got {opt['choose_max']}")
    return opt


def main(argv: Sequence[str] | None = None) -> None:
    cfg = config.load()
    if cfg.decisions is None:
        raise SystemExit("config.yaml has no `decisions:` section")
    opt = settings(cfg, argv)
    seeds_path = config.repo_path(opt["seeds"])
    min_p, min_conf = float(opt["min_p_fit"]), float(opt["min_confidence"])
    seeds = cast(dict[str, Any], json.loads(seeds_path.read_text(encoding="utf-8")))
    roles: list[str] = list(opt["roles"]) or list(cast(Mapping[str, Any], seeds["roles"]))
    unknown = set(roles) - set(cast(Mapping[str, Any], seeds["roles"]))
    if unknown:
        raise SystemExit(f"not in {seeds_path}: {sorted(unknown)}")

    stats = [0, 0.0]

    def counted(s: str, q: Mapping[str, Any]) -> Mapping[str, Any]:
        resp = config.decide(cfg, s, q)
        stats[0], stats[1] = stats[0] + 1, stats[1] + cost(resp)
        return resp

    try:
        classify(seeds, counted, cfg.decisions.model, roles, bool(opt["force"]))
    finally:  # keep the ratings already paid for, even if a request failed for good
        seeds_path.write_text(json.dumps(seeds, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    calls, total = int(stats[0]), float(stats[1])
    if opt["choose"]:
        for rid in roles:
            entry = cast(dict[str, Any], seeds["roles"][rid])
            k = None if opt["choose_max"] is None else int(opt["choose_max"])
            entry["chosen"] = choose(cast(list[dict[str, Any]], entry["candidates"]), min_p, min_conf, k)
            entry["jev_min_p_fit"], entry["jev_min_confidence"] = min_p, min_conf
            entry["jev_rank"] = "p_fit * confidence"
    seeds_path.write_text(json.dumps(seeds, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    report(seeds, roles, min_p, min_conf)
    print(f"\n{calls} Jev call(s), cost ${total:.6f}, wrote {seeds_path}")


if __name__ == "__main__":
    main()
