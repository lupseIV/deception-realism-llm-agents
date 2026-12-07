import json
import sys
from pathlib import Path
from typing import Any

import pytest
import xmlschema  # pyright: ignore[reportMissingTypeStubs]

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import config  # noqa: E402
import generate as gen  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]
SCHEMA = xmlschema.XMLSchema(str(ROOT / "schema" / "persona.xsd"))
EXAMPLE = (ROOT / "persona-gen" / "example-persona.xml").read_text(encoding="utf-8")
ML = EXAMPLE.replace('id="aws-developer"', 'id="ml-engineer"').replace(
    "persona-aws-developer", "persona-ml-engineer")
CAT = gen.catalogue_of(gen.settings(config.load(), []), SCHEMA)   # shipped config.yaml lists


def test_example_is_valid_and_frozen_without_comment():
    assert gen.check(EXAMPLE, SCHEMA, "aws-developer", CAT) == [] and "<!--" not in EXAMPLE


def test_shipped_catalogue_is_the_whole_schema_vocabulary():
    for key, xsd_type in gen.CATALOGUE.items():
        assert CAT[key] == gen.xsd_enum(SCHEMA, xsd_type), key


def test_catalogue_must_be_known_to_the_schema():
    opt = {**gen.settings(config.load(), []), "network-services": ["ssh", "smtp"]}
    with pytest.raises(config.ConfigError, match="smtp"):
        gen.catalogue_of(opt, SCHEMA)
    with pytest.raises(config.ConfigError, match="honeytokens is empty"):
        gen.catalogue_of({**opt, "network-services": [], "honeytokens": []}, SCHEMA)


def test_types_outside_the_catalogue_or_missing_sections_are_errors():
    small = {"honeytokens": ["ssh-private-key", "aws-credentials"], "network-services": ["ssh"],
             "wear-files": ["shell", "git"]}
    errs = gen.check(ML, SCHEMA, "ml-engineer", small)
    assert any("network-services: ['aws', 'postgres'] not allowed" in e for e in errs)
    assert any("wear-files: ['project', 'editor', 'ssh', 'downloads'] not allowed" in e for e in errs)
    bare = ML.split("  <network-affinity>")[0] + "</persona>\n"
    errs = gen.check(bare, SCHEMA, "ml-engineer", CAT)
    assert "missing <network-affinity>" in errs[0] and "missing <wear>" in errs[1]
    assert gen.check(bare, SCHEMA, "ml-engineer") == []          # no catalogue: not checked


def test_extract_xml_from_fenced_reply():
    assert gen.extract_xml("Sure!\n```xml\n" + ML + "```\nDone.") == ML
    with pytest.raises(ValueError):
        gen.extract_xml("I cannot do that.")


def test_check_catches_xsd_id_image_and_parse_errors():
    assert gen.check(ML, SCHEMA, "ml-engineer") == []
    assert "root id" in gen.check(EXAMPLE.replace("chamber/persona-aws-developer", "chamber/persona-ml-engineer"),
                                  SCHEMA, "ml-engineer")[0]
    assert "image must be" in gen.check(ML.replace("persona-ml-engineer", "persona-aws-developer"),
                                        SCHEMA, "ml-engineer")[0]
    dup = ML.replace('type="db-credentials"', 'type="aws-credentials"')
    assert "duplicated" in gen.check(dup, SCHEMA, "ml-engineer")[0]
    assert "not well-formed" in gen.check("<persona>", SCHEMA, "ml-engineer")[0]
    assert "region" in gen.check(ML.replace('region="eu-central-1"', 'region="Brno, Czechia"'),
                                 SCHEMA, "ml-engineer")[0]
    assert "HISTFILESIZE" in gen.check(ML.replace('length="300-900"', 'length="4000-10000"'),
                                       SCHEMA, "ml-engineer")[0]


def test_header_is_a_legal_comment_with_attribution():
    h = gen.header("moonshotai/kimi-k3.1-pro", [145803, 42418], "16777e34bf5cb758b9", "2026-11-29")
    body = h[len("<!--"):-len("-->\n")]
    assert "--" not in body and "145803, 42418" in body and "revision 16777e34bf5c)" in body
    assert "CC BY-NC-SA 4.0" in body and gen.LICENSE_URL in body
    out = gen.with_header(ML, h)
    assert out.startswith('<?xml version="1.0" encoding="UTF-8"?>\n<!-- Generated')
    assert gen.check(out, SCHEMA, "ml-engineer") == []


def chat_from(replies: list[str], prompts: list[str]) -> gen.Chat:
    def chat(prompt: str) -> str:
        prompts.append(prompt)
        return replies.pop(0)
    return chat


def test_one_fix_round_with_errors_then_give_up():
    prompts: list[str] = []
    bad = ML.replace('path="~/.aws/credentials"', 'path="aws/credentials"')
    xml, _, errors = gen.generate_one("ml-engineer", ["A seed"], "Role.", SCHEMA, "XSD", "EX", CAT,
                                      chat_from([bad, ML], prompts), fix_attempts=1)
    assert xml == ML and errors == [] and len(prompts) == 2
    assert "doesn't match" in prompts[1] and "aws/credentials" in prompts[1]
    xml, reply, errors = gen.generate_one("ml-engineer", ["A seed"], "Role.", SCHEMA, "XSD", "EX", CAT,
                                          chat_from(["no xml", bad], []), fix_attempts=1)
    assert xml is None and reply == bad and errors


def test_role_seeds_follow_chosen_order_and_cap():
    entry = {"chosen": [2, 0, 9], "candidates": [{"index": 10, "persona": "a"}, {"index": 11, "persona": "b"},
                                                 {"index": 12, "persona": "c"}]}
    assert gen.role_seeds(entry, None) == ([12, 10], ["c", "a"])
    assert gen.role_seeds(entry, 1) == ([12], ["c"])


def project(tmp: Path) -> tuple[config.Config, dict[str, Any]]:
    (tmp / "seeds.json").write_text(json.dumps({
        "source": {"revision": "abcdef1234567890"},
        "roles": {"ml-engineer": {"description": "ML engineer with local GPU tools.", "chosen": [0],
                                  "candidates": [{"index": 7, "persona": "An ML engineer"}]}}}),
        encoding="utf-8")
    cfg = config.load()
    opt: dict[str, Any] = {**{k: CAT[k] for k in gen.CATALOGUE}, "seeds": str(tmp / "seeds.json"), "schema": str(ROOT / "schema" / "persona.xsd"),
           "example": str(ROOT / "persona-gen" / "example-persona.xml"), "out_dir": str(tmp),
           "roles": [], "max_seeds": None, "fix_attempts": 0, "force": False}
    return cfg, opt


def test_run_writes_with_header_and_skips_existing(tmp_path: Path):
    cfg, opt = project(tmp_path)
    prompts: list[str] = []
    [out] = gen.run(cfg, opt, chat_from([ML], prompts), "2026-11-29")
    text = out.read_text(encoding="utf-8")
    assert out.name == "ml-engineer.xml" and "rows 7\n" in text and gen.check(text, SCHEMA, "ml-engineer") == []
    assert prompts[0].startswith("1. An ML engineer\n") and "ML engineer with local GPU tools." in prompts[0]
    assert gen.run(cfg, opt, chat_from([], []), "2026-11-29") == []        # exists, no call made


def test_run_saves_rejected_reply_and_stops(tmp_path: Path, monkeypatch: pytest.MonkeyPatch):
    cfg, opt = project(tmp_path)
    monkeypatch.setattr(gen, "REJECTED_DIR", str(tmp_path / "logs"))
    with pytest.raises(SystemExit, match="no valid XML"):
        gen.run(cfg, opt, chat_from(["nothing"], []), "2026-11-29")
    assert (tmp_path / "logs" / "ml-engineer.rejected.xml").read_text(encoding="utf-8") == "nothing"
    assert not (tmp_path / "ml-engineer.xml").exists()


def test_generate_settings_from_shipped_config():
    opt = gen.settings(config.load(), ["--role", "ml-engineer", "--max-seeds", "3"])
    assert set(opt) == set(gen.KEYS) and opt["roles"] == ["ml-engineer"] and opt["max_seeds"] == 3
    with pytest.raises(config.ConfigError):
        gen.settings(config.load(), ["--max-seeds", "0"])


def test_token_paths_the_chamber_layers_refuse_are_errors():
    ok = ('<files><dir path="~/ops/deploy" kind="git-repo"/></files><token-affinity>'
          '<token type="db-credentials" path="~/ops/deploy/.env"/>'
          '<token type="ftp-credentials" path="~/.netrc"/></token-affinity>')
    assert gen.placement_errors(ok) == []
    bad = ('<files><dir path="~/tmp" kind="plain"/><dir path="~/ops/deploy" kind="git-repo"/>'
           '<dir path="~/ops/tools" kind="git-repo"/></files><token-affinity>'
           '<token type="db-credentials" path="~/.pgpass"/>'
           '<token type="api-token" path="~/ops/tools/.env"/>'
           '<token type="ftp-credentials" path="~/.config/ftp.txt"/></token-affinity>')
    errs = "\n".join(gen.placement_errors(bad))
    assert "db-credentials: path ~/.pgpass must name a .env file" in errs
    assert "inside the first git-repo folder of files (~/ops/deploy)" in errs
    assert "api-token: path ~/ops/tools/.env must be inside" in errs
    assert "ftp-credentials: path ~/.config/ftp.txt must name a .netrc file" in errs
