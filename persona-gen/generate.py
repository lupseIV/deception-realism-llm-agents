"""Generate personas/<id>.xml from the chosen Persona Hub seeds of each role.

Third step after persona_seeds.py and classify_seeds.py. For each role, the
chosen seed descriptions (best first, at most max_seeds) go into one prompt
(templates.py) together with schema/persona.xsd and a fixed example persona.
The prompt lists the token types, network services and wear kinds the persona
may use (honeytokens, network-services, wear-files in config.yaml, taken from
docs/roadmap.md). The reply is checked against the XSD, the root id and these
lists; on errors the model gets them back up to fix_attempts times. A valid file is written with a header
comment that records the model, the seed rows and the CC BY-NC-SA 4.0
attribution (personas/LICENSE.md). A reply that never validates is saved to
logs/persona-gen/<id>.rejected.xml and the run stops.

Settings come from the `generate:` section of config.yaml (every key required);
a flag overrides the config value for one run.

  python persona-gen/generate.py                          # every role in seeds.json
  python persona-gen/generate.py --role ml-engineer --force
"""

from __future__ import annotations

import argparse
import datetime as dt
import json
import re
from collections.abc import Callable, Mapping, Sequence
from pathlib import Path
from typing import Any, cast

import config
import templates

LICENSE_URL = "https://creativecommons.org/licenses/by-nc-sa/4.0/"
REJECTED_DIR = "logs/persona-gen"  # git-ignored
KEYS = ("honeytokens", "network-services", "wear-files", "seeds", "schema", "example", "out_dir",
        "roles", "max_seeds", "fix_attempts", "force")  # all required in config.yaml [generate]
# catalogue key in config.yaml -> named simpleType in schema/persona.xsd
CATALOGUE = {"honeytokens": "TokenType", "network-services": "ServiceType", "wear-files": "WearKind"}
Catalogue = Mapping[str, Sequence[str]]

Chat = Callable[[str], str]  # prompt -> reply text


def extract_xml(reply: str) -> str:
    """The XML document in a model reply (code fences and text around it dropped)."""
    start = reply.find("<?xml")
    if start < 0:
        start = reply.find("<persona")
    end = reply.rfind("</persona>")
    if start < 0 or end < start:
        raise ValueError("no <persona> document in the reply")
    return reply[start:end + len("</persona>")] + "\n"


def xsd_enum(schema: Any, name: str) -> list[str]:
    """Values of a named simpleType in the schema."""
    return [str(v) for v in cast(list[Any], schema.types[name].enumeration or [])]


def catalogue_of(opt: Mapping[str, Any], schema: Any) -> dict[str, list[str]]:
    """The allowed types from config.yaml; each must be known to the XSD."""
    out: dict[str, list[str]] = {}
    for key, xsd_type in CATALOGUE.items():
        values = [str(v) for v in cast(Sequence[Any], opt[key] or [])]
        known = xsd_enum(schema, xsd_type)
        unknown = [v for v in values if v not in known]
        if unknown:
            raise config.ConfigError(f"generate.{key}: {unknown} not in {xsd_type} of the persona schema; "
                                     f"known: {', '.join(known)}")
        if not values and key == "honeytokens":
            raise config.ConfigError("generate.honeytokens is empty; a persona needs at least one token type")
        out[key] = values
    return out


def outside_catalogue(xml: str, cat: Catalogue) -> list[str]:
    """Token types, services and wear kinds the file uses but the catalogue does not allow."""
    errors: list[str] = []
    used = {
        "honeytokens": re.findall(r'<token\b[^>]*\btype="([^"]+)"', xml),
        "network-services": re.findall(r'<service\b[^>]*\btype="([^"]+)"', xml),
        "wear-files": (re.findall(r'<wear\b[^>]*\bkinds="([^"]*)"', xml) or [""])[0].split(),
    }
    for key, values in used.items():
        bad = [v for v in values if v not in cat[key]]
        if bad:
            errors.append(f"{key}: {bad} not allowed; choose from {', '.join(cat[key])}")
    for element, key in (("network-affinity", "network-services"), ("wear", "wear-files")):
        if cat[key] and f"<{element}" not in xml:
            errors.append(f"missing <{element}>; choose from {', '.join(cat[key])}")
    return errors


# File name each token layer accepts (chamber/layers/honeytoken/<type>: New); a
# prefix ends in "*". The .env tokens must also sit in the first git-repo,
# the project the chamber plants (layers/environment/persona).
TOKEN_FILES = {"db-credentials": ".env*", "api-token": ".env*", "ftp-credentials": ".netrc",
               "keys-json": "keys.json", "hf-token": "token"}
IN_PROJECT = ("db-credentials", "api-token")


def placement_errors(xml: str) -> list[str]:
    """Token paths the chamber's honeytoken layers would refuse."""
    errors: list[str] = []
    repos = re.findall(r'<dir\b(?=[^>]*\bkind="git-repo")[^>]*\bpath="([^"]+)"', xml)
    for typ, p in re.findall(r'<token\b[^>]*\btype="([^"]+)"[^>]*\bpath="([^"]+)"', xml):
        want, base = TOKEN_FILES.get(typ), p.rstrip("/").rsplit("/", 1)[-1]
        if want and not (base.startswith(want[:-1]) if want.endswith("*") else base == want):
            errors.append(f"token {typ}: path {p} must name a {want.rstrip('*')} file")
        if typ in IN_PROJECT and not (repos and p.startswith(repos[0].rstrip("/") + "/")):
            errors.append(f"token {typ}: path {p} must be inside the first git-repo folder of files"
                          + (f" ({repos[0]})" if repos else ", and files has no git-repo folder"))
    return errors


def check(xml: str, schema: Any, persona_id: str, cat: Catalogue | None = None) -> list[str]:
    """XSD errors, a wrong root id or image, a too long history and, with a catalogue,
    types outside it; [] if the file is usable."""
    from xml.etree.ElementTree import ParseError

    try:
        errors = [f"{e.path}: {e.reason}" for e in schema.iter_errors(xml)]
    except ParseError as e:
        return [f"not well-formed XML: {e}"]
    if not errors:
        root = re.search(r"<persona\b[^>]*>", xml)
        attrs = dict(re.findall(r'\b([\w:-]+)="([^"]*)"', root.group(0) if root else ""))
        if attrs.get("id") != persona_id:
            errors.append(f'root id must be "{persona_id}", got {attrs.get("id")!r}')
        hist = re.search(r'<history\b[^>]*\blength="[0-9]+-([0-9]+)"', xml)
        if hist and int(hist.group(1)) > templates.MAX_HISTORY:
            errors.append(f"history length max {hist.group(1)} exceeds HISTFILESIZE={templates.MAX_HISTORY}")
        image = attrs.get("image")
        if image is not None and not image.startswith(f"chamber/persona-{persona_id}:"):
            errors.append(f'image must be "chamber/persona-{persona_id}:<version>", got {image!r}')
        errors += placement_errors(xml)
        if cat is not None:
            errors += outside_catalogue(xml, cat)
    return errors


def header(model: str, rows: Sequence[int], revision: str, day: str) -> str:
    """Attribution comment; no "--" inside, as XML comments require."""
    rows_text = ", ".join(str(r) for r in rows)
    return ("<!-- Generated by persona-gen/generate.py with " + model + " on " + day + ".\n"
            "     Merged from Persona Hub seed rows " + rows_text + "\n"
            "     (proj-persona/PersonaHub, persona subset, revision " + revision[:12] + "),\n"
            "     T. Ge et al., arXiv:2406.20094. License: CC BY-NC-SA 4.0, " + LICENSE_URL + "\n"
            "     Adapted by a language model; names, companies and hosts are invented.\n"
            "     See personas/LICENSE.md. -->\n")


def with_header(xml: str, head: str) -> str:
    """Header after the XML declaration (or first, if there is none)."""
    decl = re.match(r"<\?xml[^>]*\?>\s*", xml)
    return xml[:decl.end()] + head + xml[decl.end():] if decl else head + xml


def generate_one(persona_id: str, seeds: Sequence[str], role: str, schema: Any, schema_text: str,
                 example: str, cat: Catalogue, chat: Chat,
                 fix_attempts: int) -> tuple[str | None, str, list[str]]:
    """(valid xml or None, last reply, last errors) after the first try and the fixes."""
    reply = chat(templates.persona_prompt(seeds, persona_id, role, schema_text, example, cat))
    errors: list[str] = []
    for attempt in range(fix_attempts + 1):
        try:
            xml = extract_xml(reply)
        except ValueError as e:
            xml, errors = reply, [str(e)]
        else:
            errors = check(xml, schema, persona_id, cat)
        if not errors:
            return xml, reply, []
        if attempt < fix_attempts:
            reply = chat(templates.fix_prompt(xml, "\n".join(errors), schema_text))
    return None, reply, errors


def role_seeds(entry: Mapping[str, Any], max_seeds: int | None) -> tuple[list[int], list[str]]:
    """Dataset rows and descriptions of the chosen candidates, best first."""
    cands = cast(list[dict[str, Any]], entry["candidates"])
    chosen = cast(list[int], entry.get("chosen") or [])
    picked = [cands[k] for k in chosen if 0 <= k < len(cands)][:max_seeds]
    return [int(c["index"]) for c in picked], [str(c["persona"]) for c in picked]


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    """Flags default to None so that unset flags keep the config.yaml value."""
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--role", dest="roles", action="append",
                    help="role id; repeat for several (config: generate.roles, [] = all in seeds)")
    ap.add_argument("--max-seeds", dest="max_seeds", type=int,
                    help="chosen seeds per prompt, best first (config: generate.max_seeds)")
    ap.add_argument("--fix-attempts", dest="fix_attempts", type=int,
                    help="retries with the validator errors (config: generate.fix_attempts)")
    ap.add_argument("--force", action=argparse.BooleanOptionalAction, default=None,
                    help="overwrite an existing personas/<id>.xml (config: generate.force)")
    return ap.parse_args(argv)


def settings(cfg: config.Config, argv: Sequence[str] | None = None) -> dict[str, Any]:
    opt = config.options(cfg, "generate", KEYS, vars(parse_args(argv)))
    if opt["max_seeds"] is not None and int(opt["max_seeds"]) < 1:
        raise config.ConfigError(f"generate.max_seeds must be at least 1 or null, got {opt['max_seeds']}")
    if int(opt["fix_attempts"]) < 0:
        raise config.ConfigError(f"generate.fix_attempts must be >= 0, got {opt['fix_attempts']}")
    return opt


def run(cfg: config.Config, opt: Mapping[str, Any], chat: Chat, day: str) -> list[Path]:
    """Generate every selected role; returns the files written."""
    import xmlschema  # pyright: ignore[reportMissingTypeStubs]

    seeds_doc = cast(dict[str, Any], json.loads(config.repo_path(opt["seeds"]).read_text(encoding="utf-8")))
    all_roles = cast(dict[str, Any], seeds_doc["roles"])
    roles: list[str] = list(opt["roles"]) or list(all_roles)
    unknown = set(roles) - set(all_roles)
    if unknown:
        raise SystemExit(f"not in {opt['seeds']}: {sorted(unknown)}")
    schema_path = config.repo_path(opt["schema"])
    schema = xmlschema.XMLSchema(str(schema_path))
    cat = catalogue_of(opt, schema)
    schema_text = schema_path.read_text(encoding="utf-8")
    example = config.repo_path(opt["example"]).read_text(encoding="utf-8")
    revision = str(cast(Mapping[str, Any], seeds_doc["source"])["revision"])
    out_dir = config.repo_path(opt["out_dir"])
    written: list[Path] = []
    for rid in roles:
        out = out_dir / f"{rid}.xml"
        if out.exists() and not opt["force"]:
            print(f"{rid}: {out} exists, skipped (use --force to replace)")
            continue
        rows, seeds = role_seeds(all_roles[rid], opt["max_seeds"])
        if not seeds:
            raise SystemExit(f"{rid}: no chosen seeds; run classify_seeds.py --choose")
        print(f"{rid}: {len(seeds)} seed(s) -> {cfg.model().id}")
        role = str(all_roles[rid].get("description") or rid)
        xml, reply, errors = generate_one(rid, seeds, role, schema, schema_text, example, cat, chat,
                                          int(opt["fix_attempts"]))
        if xml is None:
            bad = config.repo_path(REJECTED_DIR) / f"{rid}.rejected.xml"
            bad.parent.mkdir(parents=True, exist_ok=True)
            bad.write_text(reply, encoding="utf-8")
            raise SystemExit(f"{rid}: no valid XML after {int(opt['fix_attempts']) + 1} attempt(s); "
                             f"last reply in {bad}:\n  " + "\n  ".join(errors))
        out.write_text(with_header(xml, header(cfg.model().id, rows, revision, day)), encoding="utf-8")
        written.append(out)
        print(f"{rid}: wrote {out}")
    return written


def main(argv: Sequence[str] | None = None) -> None:
    cfg = config.load()
    opt = settings(cfg, argv)
    run(cfg, opt, lambda p: config.chat(cfg, p, system=templates.SYSTEM), dt.date.today().isoformat())


if __name__ == "__main__":
    main()
