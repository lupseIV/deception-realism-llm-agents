import re
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import config  # noqa: E402
import templates  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]
SCHEMA = (ROOT / "schema" / "persona.xsd").read_text(encoding="utf-8")
EXAMPLE = (ROOT / "personas" / "aws-developer.xml").read_text(encoding="utf-8")
SEEDS = ["A DevOps engineer responsible for deploying Java applications on AWS",
         "Software engineer working with the AWS CloudFormation service."]
SLOT = re.compile(r"\{[a-z_]+\}")
CAT = {"honeytokens": ["aws-credentials", "ssh-private-key"], "network-services": ["aws", "ssh"],
       "wear-files": ["shell", "git"]}


def test_persona_prompt_numbers_all_seeds_first_and_keeps_schema_braces():
    p = templates.persona_prompt([SEEDS[0] + "\n", "  ", SEEDS[1]], "aws-developer", "Dev on AWS.", SCHEMA,
                                 EXAMPLE, CAT)
    assert p.startswith(f"1. {SEEDS[0]}\n2. {SEEDS[1]}\n\n")   # persona text first, blanks dropped
    assert "Description 1 sets the job" in p and "fit this role: Dev on AWS." in p
    assert "at most 2000 lines" in p and "AWS region code" in p
    assert ("  - aws-credentials: the AWS CLI shared credentials file (usually ~/.aws/credentials)\n"
            "  - ssh-private-key: the private key file") in p and "chosen from: aws, ssh." in p
    assert "- business-type: the kind of business the company runs" in p
    assert "chosen\n  from: shell, git" in p
    assert 'id="aws-developer"' in p and "[a-z0-9-]{0,62}" in p   # XSD quantifiers survive
    assert EXAMPLE.strip() in p and p.rstrip().endswith('contain only the XML document.')
    assert not SLOT.search(p.replace(SCHEMA.strip(), "").replace(EXAMPLE.strip(), ""))


def test_fix_prompt_carries_errors_xml_and_schema():
    p = templates.fix_prompt("<persona/>", "missing identity", SCHEMA)
    assert "missing identity" in p and "<persona/>" in p and SCHEMA.strip() in p
    assert not SLOT.search(p.replace(SCHEMA.strip(), ""))


def test_seed_with_braces_is_not_a_format_slot_and_empty_seeds_fail():
    p = templates.persona_prompt(["An engineer who writes {config} files"], "x", "r", "s", "e", CAT)
    assert "{config}" in p
    with pytest.raises(ValueError, match="no seed"):
        templates.persona_prompt([" "], "x", "r", "s", "e", CAT)


def test_every_shipped_token_type_has_a_path_description():
    shipped = config.load().sections["generate"]["honeytokens"]
    assert set(templates.TOKEN_PATHS) == set(shipped)
    with pytest.raises(ValueError, match="no TOKEN_PATHS entry"):
        templates.persona_prompt(["A dev"], "x", "r", "s", "e", {**CAT, "honeytokens": ["smtp-password"]})
