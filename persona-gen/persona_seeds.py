"""Select Persona Hub seed descriptions for the chamber personas.

Streams the 200k "persona" subset of Persona Hub [16] (Hugging Face
proj-persona/PersonaHub, CC BY-NC-SA 4.0), keeps descriptions that match the
rules of each role and merges the best candidates per role into
personas/seeds.json. "chosen" is a list of candidate positions, best first;
a new role starts with [0] and classify_seeds.py --choose replaces it with the
best Jev ratings. A rerun keeps the other roles and keeps every chosen
candidate that is still in the list. The seed is only a role
description: names, company and host still come from personas/<id>.xml.

Roles are JSON files (see roles/README.md), one per persona:
  title    job titles; one must name the described person in the first
           HEAD_WORDS words (not "the engineer" or "developer's")
  domain   at least one must appear anywhere
  bonus    optional, each raises the score
  exclude  added to the common exclude words; any hit drops the row
An entry is a word/phrase or a list of synonyms that counts once.
Descriptions in first person or longer than MAX_WORDS are dropped.

Settings come from the `seeds:` section of config.yaml (every key required);
a flag overrides the config value for one run.

  pip install -r persona-gen/requirements.txt
  python persona-gen/persona_seeds.py                               # config.yaml settings
  python persona-gen/persona_seeds.py --role persona-gen/roles/data-engineer.json
  python persona-gen/persona_seeds.py --limit 20000 --top 10
"""

from __future__ import annotations

import argparse
import json
import re
from collections.abc import Iterable, Iterator, Mapping, Sequence
from dataclasses import dataclass
from pathlib import Path
from typing import Any, cast

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
ROLES_DIR = HERE / "roles"
DATASET = "proj-persona/PersonaHub"
SUBSET = "persona"
LICENSE = "CC BY-NC-SA 4.0"
CITE = ("T. Ge et al., Scaling synthetic data creation with "
        "1,000,000,000 personas, arXiv:2406.20094, 2024.")
HEAD_WORDS = 10
MAX_WORDS = 40
ROLE_ID = re.compile(r"[a-z][a-z0-9-]{0,62}")  # same as the Id type in schema/persona.xsd

# Non-practitioners and negations ("never used AWS") do not fit a worn work machine.
COMMON_EXCLUDE = ("student", "teacher", "professor", "enthusiast", "hobbyist",
                  "retired", "journalist", "recruiter", "blogger", "aspiring",
                  "founder", "entrepreneur", "investor", "never")

FIRST_PERSON = re.compile(r"\b(I|I'm|I’m|my|me)\b")

Group = tuple[str, ...]  # synonyms that count once


@dataclass(frozen=True)
class Role:
    """A persona id and its matching rules."""

    id: str
    title: tuple[Group, ...]
    domain: tuple[Group, ...]
    bonus: tuple[Group, ...] = ()
    exclude: tuple[str, ...] = COMMON_EXCLUDE
    description: str = ""

    def matches(self, text: str) -> list[str]:
        """Matched keywords (title first), or [] if the description does not fit."""
        if len(text.split()) > MAX_WORDS or FIRST_PERSON.search(text):
            return []
        low = text.lower()
        if any(_has(low, w) for w in self.exclude):
            return []
        head = " ".join(low.split()[:HEAD_WORDS])
        title = next((w for g in self.title for w in g if _subject(head, w)), None)
        if title is None:
            return []
        if not _hits(low, self.domain, skip=""):  # the title may carry the domain
            return []
        # Score only what the title does not already say ("machine learning engineer"),
        # and each word once even if it is listed under both domain and bonus.
        hits = _hits(low, self.domain, skip=title) + _hits(low, self.bonus, skip=title)
        return [title] + list(dict.fromkeys(hits))

    def score(self, text: str) -> int:
        """Domain and bonus groups hit; 0 if the description does not fit."""
        hits = self.matches(text)
        return len(hits) - 1 if hits else 0


def _has(text: str, word: str) -> bool:
    return re.search(rf"\b{re.escape(word)}\b", text) is not None


def _subject(head: str, word: str) -> bool:
    """`word` as the described person: not "the <word>" and not "<word>'s"."""
    return re.search(rf"(?<!\bthe )\b{re.escape(word)}\b(?!['’]s)", head) is not None


def _hits(text: str, groups: Iterable[Group], skip: str) -> list[str]:
    """First matching word of each group; a word inside the matched title does not count."""
    out: list[str] = []
    for g in groups:
        w = next((w for w in g if _has(text, w) and not _has(skip, w)), None)
        if w is not None:
            out.append(w)
    return out


# --- role files -------------------------------------------------------------

def _groups(value: Any, key: str, path: Path, required: bool) -> tuple[Group, ...]:
    if value is None and not required:
        return ()
    if not isinstance(value, list) or (required and not value):
        raise ValueError(f"{path}: '{key}' must be a non-empty list" if required
                         else f"{path}: '{key}' must be a list")
    out: list[Group] = []
    for item in cast(list[Any], value):
        words = cast(list[Any], item) if isinstance(item, list) else [item]
        if not words or not all(isinstance(w, str) and w.strip() for w in words):
            raise ValueError(f"{path}: '{key}' entries must be words or lists of words, got {item!r}")
        out.append(tuple(str(w).strip().lower() for w in words))
    return tuple(out)


def load_role(path: Path) -> Role:
    """Read and check one role file."""
    data = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(data, dict):
        raise ValueError(f"{path}: expected a JSON object")
    d = cast(dict[str, Any], data)
    unknown = set(d) - {"id", "description", "title", "domain", "bonus", "exclude"}
    if unknown:
        raise ValueError(f"{path}: unknown keys {sorted(unknown)}")
    rid = d.get("id")
    if not isinstance(rid, str) or not ROLE_ID.fullmatch(rid):
        raise ValueError(f"{path}: 'id' must match {ROLE_ID.pattern} (the persona id)")
    extra = [w for g in _groups(d.get("exclude"), "exclude", path, required=False) for w in g]
    return Role(id=rid,
                title=_groups(d.get("title"), "title", path, required=True),
                domain=_groups(d.get("domain"), "domain", path, required=True),
                bonus=_groups(d.get("bonus"), "bonus", path, required=False),
                exclude=COMMON_EXCLUDE + tuple(extra),
                description=str(d.get("description", "")))


def load_roles(paths: Sequence[Path]) -> list[Role]:
    roles = [load_role(p) for p in paths]
    ids = [r.id for r in roles]
    dup = {i for i in ids if ids.count(i) > 1}
    if dup:
        raise ValueError(f"duplicate role ids: {sorted(dup)}")
    return roles


# --- selection and output ---------------------------------------------------

@dataclass(frozen=True)
class Candidate:
    index: int
    score: int
    persona: str
    matched: tuple[str, ...]


def select(rows: Iterable[str], roles: Iterable[Role], top: int) -> dict[str, list[Candidate]]:
    """Best `top` candidates per role: score desc, then shorter text, then dataset index."""
    roles = tuple(roles)
    found: dict[str, list[Candidate]] = {r.id: [] for r in roles}
    for i, text in enumerate(rows):
        text = text.strip()
        for r in roles:
            hits = r.matches(text)
            if hits:
                found[r.id].append(Candidate(i, len(hits) - 1, text, tuple(hits)))
    return {rid: sorted(c, key=lambda c: (-c.score, len(c.persona), c.index))[:top]
            for rid, c in found.items()}


def role_entry(role: Role, cands: Sequence[Candidate], role_file: str, scanned: int,
               previous: Mapping[str, Any] | None) -> dict[str, Any]:
    """One role in seeds.json; keeps the previous pick if that row is still a candidate."""
    chosen = _carry_chosen(cands, previous)
    rated = {c.get("index"): c["jev"] for c in cast(list[dict[str, Any]], (previous or {}).get("candidates", []))
             if c.get("jev")}  # keep Jev ratings (classify_seeds.py) of rows that stay
    out: list[dict[str, Any]] = []
    for c in cands:
        d: dict[str, Any] = {"index": c.index, "score": c.score, "persona": c.persona,
                             "matched": list(c.matched)}
        if c.index in rated:
            d["jev"] = rated[c.index]
        out.append(d)
    return {"role_file": role_file, "description": role.description,
            "rows_scanned": scanned, "chosen": chosen, "candidates": out}


def chosen_list(value: Any) -> list[int]:
    """`chosen` as a list; an old single position or null is converted."""
    if value is None:
        return []
    if isinstance(value, int):
        return [value]
    return [int(v) for v in cast(list[Any], value)]


def _carry_chosen(cands: Sequence[Candidate], previous: Mapping[str, Any] | None) -> list[int]:
    """Previous picks mapped to their new positions by dataset row; [0] for a new role."""
    if not previous or "chosen" not in previous:
        return [0] if cands else []
    old = cast(list[dict[str, Any]], previous.get("candidates", []))
    rows = [old[k].get("index") for k in chosen_list(previous["chosen"]) if 0 <= k < len(old)]
    pos = {c.index: i for i, c in enumerate(cands)}
    kept = [pos[r] for r in rows if r in pos]
    return kept or ([0] if cands else [])


def merge(existing: Mapping[str, Any] | None, revision: str,
          entries: Mapping[str, dict[str, Any]]) -> dict[str, Any]:
    """New role entries over the existing file; other roles stay as they are."""
    roles: dict[str, Any] = dict(cast(Mapping[str, Any], (existing or {}).get("roles", {})))
    roles.update(entries)
    return {"source": {"dataset": DATASET, "subset": SUBSET, "split": "train",
                       "revision": revision, "license": LICENSE, "cite": CITE},
            "roles": dict(sorted(roles.items()))}


def check_revision(existing: Mapping[str, Any] | None, revision: str, rerun: Iterable[str]) -> None:
    """All roles in one file must come from the same dataset revision."""
    if not existing:
        return
    old = cast(Mapping[str, Any], existing.get("source", {})).get("revision")
    kept = set(cast(Mapping[str, Any], existing.get("roles", {}))) - set(rerun)
    if old and old != revision and kept:
        raise SystemExit(f"seeds.json was made from revision {old}; rerun all roles "
                         f"({', '.join(sorted(kept))}) to move to {revision}")


# --- dataset ----------------------------------------------------------------

def resolve_revision(revision: str) -> str:
    """Commit sha of a branch or tag, so a rerun reads the same rows."""
    from huggingface_hub import HfApi  # pyright: ignore[reportMissingImports, reportUnknownVariableType]

    info = HfApi().dataset_info(DATASET, revision=revision)  # pyright: ignore[reportUnknownVariableType, reportUnknownMemberType]
    return str(info.sha)  # pyright: ignore[reportUnknownMemberType, reportUnknownArgumentType]


def stream_personas(revision: str, limit: int | None) -> Iterator[str]:
    """Persona descriptions in dataset order (needs network and `datasets`)."""
    from datasets import load_dataset  # pyright: ignore[reportMissingImports, reportMissingTypeStubs, reportUnknownVariableType]

    ds = load_dataset(DATASET, SUBSET, split="train", streaming=True, revision=revision)  # pyright: ignore[reportUnknownVariableType]
    for i, row in enumerate(cast(Iterable[Mapping[str, Any]], ds)):
        if limit is not None and i >= limit:
            return
        yield str(row["persona"])


KEYS = ("roles", "roles_dir", "top", "limit", "revision", "out")  # all required in config.yaml [seeds]


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    """Flags default to None so that unset flags keep the config.yaml value."""
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--role", dest="roles", action="append",
                    help="role JSON file; repeat for several (config: seeds.roles, [] = every file in roles_dir)")
    ap.add_argument("--roles-dir", dest="roles_dir", help="folder of role files (config: seeds.roles_dir)")
    ap.add_argument("--top", type=int, help="candidates kept per role (config: seeds.top)")
    ap.add_argument("--limit", type=int, help="scan only the first N rows (config: seeds.limit)")
    ap.add_argument("--revision", help="dataset branch, tag or commit (config: seeds.revision)")
    ap.add_argument("--out", help="output file (config: seeds.out)")
    return ap.parse_args(argv)


def settings(cfg: Any, argv: Sequence[str] | None = None) -> dict[str, Any]:
    import config

    opt = config.options(cfg, "seeds", KEYS, vars(parse_args(argv)))
    if int(opt["top"]) < 1:
        raise config.ConfigError(f"seeds.top must be at least 1, got {opt['top']}")
    return opt


def main(argv: Sequence[str] | None = None) -> None:
    import config

    opt = settings(config.load(), argv)
    out = config.repo_path(opt["out"])
    roles_dir = config.repo_path(opt["roles_dir"])
    paths = [config.repo_path(p) for p in opt["roles"]] or sorted(roles_dir.glob("*.json"))
    if not paths:
        raise SystemExit(f"no role files in {roles_dir}")
    roles = load_roles(paths)
    existing: dict[str, Any] | None = (json.loads(out.read_text(encoding="utf-8"))
                                       if out.is_file() else None)
    old_rev = cast(Mapping[str, Any], (existing or {}).get("source", {})).get("revision")
    revision = resolve_revision(opt["revision"] or old_rev or "main")
    check_revision(existing, revision, [r.id for r in roles])

    scanned = 0

    def counted(rows: Iterable[str]) -> Iterator[str]:
        nonlocal scanned
        for r in rows:
            scanned += 1
            yield r

    result = select(counted(stream_personas(revision, opt["limit"])), roles, int(opt["top"]))
    previous = cast(Mapping[str, Any], (existing or {}).get("roles", {}))
    entries = {r.id: role_entry(r, result[r.id], _rel(p), scanned, previous.get(r.id))
               for r, p in zip(roles, paths)}
    out.write_text(json.dumps(merge(existing, revision, entries), indent=2,
                              ensure_ascii=False) + "\n", encoding="utf-8")
    for r in roles:
        cands = result[r.id]
        print(f"{r.id}: {len(cands)} candidate(s)" + (f" -> {cands[0].persona[:90]}" if cands else ""))
    print(f"wrote {out} ({scanned} rows scanned, revision {revision[:12]})")


def _rel(p: Path) -> str:
    try:
        return p.resolve().relative_to(ROOT).as_posix()
    except ValueError:
        return p.as_posix()


if __name__ == "__main__":
    main()
