import json
import sys
from pathlib import Path
from typing import Any

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from persona_seeds import (ROLES_DIR, Candidate, Role, check_revision, load_role,  # noqa: E402
                           load_roles, merge, role_entry, select)

ROLES = load_roles(sorted(ROLES_DIR.glob("*.json")))
ROLE = {r.id: r for r in ROLES}

# Real rows from earlier runs that must be rejected.
REJECT = {
    "aws-developer": [
        "A startup founder looking to build a serverless application using AWS Lambda and "
        "API Gateway, relying on the developer's expertise to architect and implement the solution",
        "a software engineer familiar with Java and Google Cloud Dialogflow API",
        "a software engineer who has never used AWS S3 but understands how server request and response works.",
        "a lambda-oriented and stream-friendly software engineer",
        "A front-end developer skilled in building user interfaces for AWS applications",
        "AWS Glue engineer specializing in ETL processes",
        "A data engineer specializing in data streaming and real-time analytics using AWS Kinesis",
        "A software engineer who is new to using CloudFormation and seeks guidance and mentorship",
        "A mobile app developer who has integrated various AWS services into their own applications",
    ],
    "ml-engineer": [
        "A data scientist who introduces the engineer to the world of data analysis and "
        "machine learning, expanding their technical skill set",
        "a junior Python developer who is still learning Tensorflow",
        "A data engineer working on optimizing neural network models for large-scale datasets",
        "A veteran software engineer turned educator specializing in neural networks and machine learning",
    ],
    "server-host": [
        "As a seasoned DevOps engineer who enjoys helping others with server configuration, I "
        "immerse myself in the intricacies of setting up web servers",
        "I'm a seasoned database administrator who has seen plenty of linked server hiccups in my day.",
        "A software engineer experienced in working with the Apache Mina SSH server",
        "A diligent backup administrator responsible for executing, managing, and monitoring server backups",
    ],
}

# Real rows that must still be accepted (the picks from the review).
ACCEPT = {
    "ml-engineer": "A machine learning engineer with expertise in deploying AI models in production systems",
    "server-host": "A systems administrator experienced in virtualization technologies and Linux server management",
    "aws-developer": "Software engineer working with the AWS CloudFormation service.",
}


def test_shipped_role_files_load():
    assert set(ROLE) == {"ml-engineer", "server-host", "aws-developer",               # in scope
                         "network-admin", "it-admin",                                  # roadmap P3, P4
                         "data-engineer", "java-developer", "financial-analyst", "manager"}  # later


# One plausible row per new role, plus near misses that must go elsewhere or nowhere.
ROUTING: dict[str, set[str]] = {
    "A network engineer who configures Cisco routers and VLANs for a hospital chain": {"network-admin"},
    "An IT administrator managing Active Directory and file shares for a small law office": {"it-admin"},
    "A data engineer building ETL pipelines with Spark and Airflow": {"data-engineer"},
    "A Java developer maintaining Spring Boot services and Hibernate mappings": {"java-developer"},
    "A Java developer deploying Spring Boot apps on AWS Lambda": {"aws-developer"},
    "A financial analyst who builds forecasting models in Excel for quarterly reports": {"financial-analyst"},
    "A project manager coordinating deadlines and budgets for a software team": {"manager"},
    "A restaurant manager who schedules staff and tracks budgets": set(),
    "A network engineer who loves networking events and Cisco routers": set(),
}


def test_new_roles_route_rows_to_one_role():
    for text, want in ROUTING.items():
        assert {r.id for r in ROLES if r.matches(text)} == want, text


def test_rejects_bad_rows():
    for rid, rows in REJECT.items():
        for text in rows:
            assert ROLE[rid].matches(text) == [], text


def test_accepts_good_rows():
    for rid, text in ACCEPT.items():
        assert ROLE[rid].matches(text), text


def test_title_must_be_in_the_head():
    r = Role("x", title=(("developer",),), domain=(("aws",),), exclude=())
    far = "A person who likes hiking, cooking, reading and painting and is a developer on AWS"
    assert r.matches("A developer on AWS") == ["developer", "aws"]
    assert r.matches(far) == []


def test_synonyms_count_once_and_title_words_do_not_score():
    r = Role("x", title=(("machine learning engineer",),), domain=(("machine learning",),),
             bonus=(("backup", "backups"),), exclude=())
    hits = r.matches("A machine learning engineer who runs backups and backup checks")
    assert hits == ["machine learning engineer", "backup"]   # domain only in title: required, not scored


def test_order_is_score_then_length_then_index():
    rows = ["A backend developer on AWS with Python APIs and serverless code, long text here",
            "A backend developer on AWS with Python APIs and serverless code",
            "A developer on AWS"]
    got = select(rows, ROLES, top=3)["aws-developer"]
    assert [c.index for c in got] == [1, 0, 2]
    assert got[0].matched[0] == "backend developer"


def write(tmp: Path, data: object) -> Path:
    p = tmp / "role.json"
    p.write_text(json.dumps(data), encoding="utf-8")
    return p


def test_role_file_validation(tmp_path: Path):
    ok = {"id": "data-engineer", "title": ["data engineer"], "domain": [["etl", "elt"], "spark"]}
    r = load_role(write(tmp_path, ok))
    assert r.domain == (("etl", "elt"), ("spark",)) and "student" in r.exclude
    for bad in ({**ok, "id": "Data Engineer"}, {**ok, "title": []}, {**ok, "domain": [1]},
                {**ok, "typo": []}, ["not", "an", "object"]):
        with pytest.raises(ValueError):
            load_role(write(tmp_path, bad))


def test_rerun_keeps_other_roles_and_the_pick():
    old_cands = [{"index": 7, "persona": "x"}, {"index": 9, "persona": "y", "jev": {"p_fit": 0.9}}]
    existing: dict[str, Any] = {"source": {"revision": "sha1"},
                "roles": {"aws-developer": {"chosen": 1, "candidates": old_cands},
                          "server-host": {"chosen": 4, "candidates": []}}}
    cands = [Candidate(3, 2, "z", ("a",)), Candidate(9, 1, "y", ("a",))]
    entry = role_entry(ROLE["aws-developer"], cands, "persona-gen/roles/aws-developer.json", 100,
                       existing["roles"]["aws-developer"])
    assert entry["chosen"] == [1]          # row 9 kept although it moved (old int format)
    assert entry["candidates"][1]["jev"] == {"p_fit": 0.9} and "jev" not in entry["candidates"][0]
    out = merge(existing, "sha1", {"aws-developer": entry})
    assert out["roles"]["server-host"]["chosen"] == 4
    assert list(out["roles"]) == ["aws-developer", "server-host"]


def test_new_role_starts_at_first_candidate_and_empty_is_none():
    assert role_entry(ROLE["ml-engineer"], [Candidate(1, 1, "a", ("b",))], "f", 1, None)["chosen"] == [0]
    assert role_entry(ROLE["ml-engineer"], [], "f", 1, None)["chosen"] == []


def test_chosen_list_keeps_rows_that_stay_in_order():
    prev: dict[str, Any] = {"chosen": [2, 0, 1],
                            "candidates": [{"index": 10}, {"index": 11}, {"index": 12}]}
    cands = [Candidate(12, 3, "c", ("x",)), Candidate(13, 2, "d", ("x",)), Candidate(10, 1, "a", ("x",))]
    assert role_entry(ROLE["ml-engineer"], cands, "f", 1, prev)["chosen"] == [0, 2]   # row 11 gone
    gone: dict[str, Any] = {"chosen": [0], "candidates": [{"index": 99}]}
    assert role_entry(ROLE["ml-engineer"], cands, "f", 1, gone)["chosen"] == [0]


def test_revision_change_needs_all_roles():
    existing: dict[str, Any] = {"source": {"revision": "old"}, "roles": {"a": {}, "b": {}}}
    check_revision(existing, "old", ["a"])         # same revision: fine
    check_revision(existing, "new", ["a", "b"])    # all rerun: fine
    with pytest.raises(SystemExit):
        check_revision(existing, "new", ["a"])


def test_seed_settings_config_then_cli(tmp_path: Path):
    import config
    import persona_seeds as ps
    seeds = ("seeds: {roles: [], roles_dir: persona-gen/roles, top: 20, limit: null,"
             " revision: null, out: personas/seeds.json}\n")
    p = tmp_path / "c.yaml"
    p.write_text("provider: {base_url: u, api_key_env: K, retries: 0, timeout: 1}\n"
                 "use: a\nmodels: {a: {id: x}}\n" + seeds, encoding="utf-8")
    cfg = config.load(p)
    opt = ps.settings(cfg, [])
    assert opt["top"] == 20 and opt["roles"] == [] and opt["out"] == "personas/seeds.json"
    opt = ps.settings(cfg, ["--top", "5", "--role", "a.json", "--role", "b.json"])
    assert opt["top"] == 5 and opt["roles"] == ["a.json", "b.json"]
    assert set(ps.settings(config.load(), [])) == set(ps.KEYS)       # shipped config has every key
    p.write_text(p.read_text(encoding="utf-8").replace(" top: 20,", ""), encoding="utf-8")
    with pytest.raises(config.ConfigError, match="missing top"):
        ps.settings(config.load(p), [])


def test_word_in_domain_and_bonus_counts_once():
    r = Role("x", title=(("developer",),), domain=(("aws",),), bonus=(("aws",), ("java",)), exclude=())
    assert r.matches("a software developer familiar with AWS SDK and Java") == ["developer", "aws", "java"]
    assert r.score("a software developer familiar with AWS SDK and Java") == 2
    aws = ROLE["aws-developer"].matches("a software developer familiar with AWS SDK and Java")
    assert len(aws) == len(set(aws))
