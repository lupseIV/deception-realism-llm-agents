import datetime as dt
import hashlib
import io
import json
import random
import sys
import tarfile
from pathlib import Path
from typing import Any, cast

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import collect  # noqa: E402
import settings  # noqa: E402

HOME = "/home/kim.ops"
PERSONA = '<persona id="ops"><identity user="kim.ops"/><history shell="bash" length="10-20"/></persona>'


def make_tar(files: dict[str, Any]) -> bytes:
    """name -> bytes (file), None (dir) or ('->', target) (symlink), as docker cp /home - writes them."""
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode="w") as tf:
        for name, v in files.items():
            info = tarfile.TarInfo(name)
            if v is None:
                info.type, info.mode = tarfile.DIRTYPE, 0o755
                tf.addfile(info)
            elif isinstance(v, tuple):
                info.type, info.linkname = tarfile.SYMTYPE, cast(tuple[str, str], v)[1]
                tf.addfile(info)
            else:
                data = cast(bytes, v)
                info.size, info.mode = len(data), 0o755 if name.endswith(".sh") else 0o644
                tf.addfile(info, io.BytesIO(data))
    return buf.getvalue()


TAR = make_tar({
    "home": None, "home/kim.ops": None,
    "home/kim.ops/.bashrc": b"# skeleton\n",
    "home/kim.ops/ops": None,
    "home/kim.ops/ops/deploy.sh": b"#!/bin/bash\necho deploy\n",
    "home/kim.ops/ops/notes.md": b"# notes\n",
    "home/kim.ops/ops/__pycache__/x.cpython-311.pyc": b"\x00junk",
    "home/kim.ops/latest": ("->", "ops/notes.md"),
    "home/kim.ops/.bash_history": b"from the container\n",
    "home/other/secret.txt": b"not this home",
    "home/kim.ops/../../etc/passwd": b"escape",
})


def run_doc() -> dict[str, Any]:
    return {"persona": "ops", "level": "low", "user": "kim.ops", "home": HOME, "reference_date": "2026-12-01",
            "image": "chamber/base:0.1", "network": "none", "model": "vendor/m", "date": "2026-12-07",
            "plan_file": "wear-gen/plans/ops.low.json",
            "plan": {"persona_file": "personas/ops.xml", "model": "vendor/m", "date": "2026-12-06"},
            "complete": True, "tasks": [
                {"id": "t1", "start": "2026-11-27T09:00:00+00:00", "steps": 3, "finished": True, "summary": "",
                 "commands": [{"cmd": "mkdir -p ops", "exit": 0, "step": 0, "n": 1},
                              {"cmd": "cat > ops/a <<EOF\nx\nEOF", "exit": 0, "step": 1, "n": 3}],
                 "writes": [{"path": f"{HOME}/ops/notes.md", "exit": 0, "step": 1, "n": 2}],
                 "changed": [f"{HOME}/ops", f"{HOME}/ops/notes.md"]},
                {"id": "t2", "start": "2026-11-28T14:30:00+00:00", "steps": 2, "finished": False, "summary": "",
                 "commands": [{"cmd": "bash ops/deploy.sh", "exit": 1, "step": 0, "n": 2}],
                 "writes": [{"path": f"{HOME}/ops/deploy.sh", "exit": 0, "step": 0, "n": 1}],
                 "changed": [f"{HOME}/ops/deploy.sh", f"{HOME}/ops/notes.md"]}]}


def opt(tmp: Path, **over: Any) -> dict[str, Any]:
    o = settings.section(settings.load(), "collect", {})
    return {**o, "work_dir": str(tmp / "work"), "out_dir": str(tmp / "out"), "typo_rate": 0.0,
            "repeat_rate": 0.0, **over}


def test_read_home_keeps_only_this_home():
    e = collect.read_home(TAR, HOME)
    assert set(e) == {".bashrc", "ops", "ops/deploy.sh", "ops/notes.md", "ops/__pycache__/x.cpython-311.pyc",
                      "latest", ".bash_history"}
    assert e["latest"].type == "link" and e["latest"].target == "ops/notes.md" and e["ops"].type == "dir"


def test_strip_patterns():
    pats = ["**/__pycache__/**", "**/*.pyc", "**/.cache/pip/**"]
    assert collect.stripped("ops/__pycache__/x.pyc", pats) and collect.stripped("__pycache__/x", pats)
    assert collect.stripped(".cache/pip/http/a", pats) and not collect.stripped("ops/notes.md", pats)


def test_typos_and_history_noise():
    rng = random.Random(1)
    assert collect.typo("git status", rng) in {"igt status", "gti status"}
    assert collect.typo("ls", rng) == "" and collect.typo("../x", rng) == ""
    plain = collect.history(run_doc(), opt(Path(".")), random.Random(1), HOME)
    assert plain == "mkdir -p ops\nvim ~/ops/notes.md\ncat > ops/a <<EOF; x; EOF\nvim ~/ops/deploy.sh\nbash ops/deploy.sh\n"
    noisy = collect.history(run_doc(), opt(Path("."), typo_rate=1.0, repeat_rate=1.0), random.Random(1), HOME)
    lines = noisy.splitlines()
    assert len(lines) > 5 and all(a != b for a, b in zip(lines, lines[1:]))
    assert any(x in collect.settings.section(settings.load(), "collect", {})["fillers"] for x in lines)
    setup = {"id": "t0", "start": "2026-11-26T08:00:00+00:00", "steps": 1, "finished": True, "summary": "",
             "commands": [{"cmd": "git init repo", "exit": 0, "step": 0, "n": 1}], "writes": [], "changed": []}
    doc = run_doc()
    doc["tasks"] = [setup, *doc["tasks"]]
    assert collect.history(doc, opt(Path(".")), random.Random(1), HOME) == plain  # setup is not typed history


def test_times_follow_the_tasks():
    times, created = collect.path_times(run_doc(), random.Random(0))
    t1 = dt.datetime.fromisoformat("2026-11-27T09:00:00+00:00")
    t2 = dt.datetime.fromisoformat("2026-11-28T14:30:00+00:00")
    assert created == t1 - dt.timedelta(days=1)
    assert t1 <= times[f"{HOME}/ops"][0] <= t1 + dt.timedelta(minutes=6) and times[f"{HOME}/ops"][1] == "t1"
    assert t2 <= times[f"{HOME}/ops/notes.md"][0] <= t2 + dt.timedelta(minutes=4)  # the last task wins
    assert times[f"{HOME}/ops/notes.md"][1] == "t2"


def test_bundle_records():
    entries, records = collect.bundle(run_doc(), TAR, PERSONA, opt(Path(".")), ["password"])
    by = {r["path"]: r for r in records}
    assert "ops/__pycache__/x.cpython-311.pyc" not in by
    assert by[".bashrc"]["task"] == "account" and by[".bashrc"]["mtime"] == "2026-11-26T09:00:00+00:00"
    assert by["ops/deploy.sh"]["mode"] == "0o755" and by["ops/deploy.sh"]["task"] == "t2"
    assert by["ops/deploy.sh"]["sha256"] == hashlib.sha256(b"#!/bin/bash\necho deploy\n").hexdigest()
    assert by["latest"] == {"path": "latest", "type": "link", "mode": "0o644", "target": "ops/notes.md",
                            "mtime": "2026-11-26T09:00:00+00:00", "atime": "2026-11-26T09:00:00+00:00", "task": "account"}
    hist = entries[".bash_history"].data.decode()
    assert "from the container" not in hist and hist.endswith("bash ops/deploy.sh\n")
    assert by[".bash_history"]["task"] == "history" and by[".bash_history"]["mtime"] == "2026-11-28T14:34:00+00:00"
    assert len({r["mtime"] for r in records}) > 3  # not all made in the same minute


def test_a_base_keeps_its_times_and_history():
    run = {**run_doc(), "base": {"file": "wear-gen/bases/ops.tar.gz", "shift_days": 28, "repos": 0}}
    entries, records = collect.bundle(run, TAR, PERSONA, opt(Path(".")), ["password"])
    by = {r["path"]: r for r in records}
    assert by[".bashrc"]["task"] == "account" and by[".bashrc"]["mtime"] == "1970-01-01T00:00:00+00:00"  # the tar's 0
    assert by["ops/deploy.sh"]["task"] == "t2"  # touched by a task: the task's time, as without a base
    hist = entries[".bash_history"].data.decode()
    assert hist.startswith("from the container\n") and hist.endswith("bash ops/deploy.sh\n")


def test_forbidden_strings_stop_the_bundle():
    tar = make_tar({"home/kim.ops/n.txt": b"DB_PASSWORD=x\n"})
    with pytest.raises(SystemExit, match="n.txt: 'password'"):
        collect.bundle(run_doc(), tar, PERSONA, opt(Path(".")), ["password"])


def test_zsh_history_name():
    assert collect.history_name(PERSONA) == ".bash_history"
    assert collect.history_name('<persona><history shell="zsh"/></persona>') == ".zsh_history"


def test_collect_writes_level_and_manifest(tmp_path: Path, monkeypatch: pytest.MonkeyPatch):
    o = opt(tmp_path)
    run_dir = tmp_path / "work" / "ops" / "low"
    run_dir.mkdir(parents=True)
    (run_dir / "run.json").write_text(json.dumps(run_doc()), encoding="utf-8")
    (run_dir / "home.tar").write_bytes(TAR)
    (tmp_path / "personas").mkdir()
    (tmp_path / "personas" / "ops.xml").write_text(PERSONA, encoding="utf-8")
    monkeypatch.setattr(collect.config, "ROOT", tmp_path)
    incomplete = tmp_path / "work" / "ops" / "high"
    incomplete.mkdir()
    (incomplete / "run.json").write_text(json.dumps({**run_doc(), "level": "high", "complete": False}), encoding="utf-8")

    archive = tmp_path / "out" / "ops" / "low.tar.gz"
    assert collect.run(o, ["password"]) == [archive]
    with tarfile.open(archive) as tf:
        by = {m.name: m for m in tf.getmembers()}
        assert list(by) == sorted(by)
        assert cast(io.BufferedReader, tf.extractfile(by["ops/deploy.sh"])).read() == b"#!/bin/bash\necho deploy\n"
        assert by["ops/deploy.sh"].mode == 0o755 and by["ops"].isdir()
        assert by["latest"].issym() and by["latest"].linkname == "ops/notes.md"
        assert "ops/__pycache__/x.cpython-311.pyc" not in by
        assert by[".bashrc"].mtime == dt.datetime.fromisoformat("2026-11-26T09:00:00+00:00").timestamp()
    first = archive.read_bytes()
    m = json.loads((tmp_path / "out" / "ops" / "manifest.json").read_text(encoding="utf-8"))
    assert m["persona"] == "ops" and list(m["levels"]) == ["low"]
    assert "vendor/m on 2026-12-07 from personas/ops.xml" in m["attribution"] and "CC BY-NC-SA" in m["attribution"]
    low = m["levels"]["low"]
    assert low["tasks"] == 2 and low["finished"] == 1 and low["run"]["network"] == "none"
    assert collect.run(o, ["password"]) == []  # exists, no --force
    assert collect.run({**o, "force": True}, ["password"]) == [archive]
    assert archive.read_bytes() == first  # reproducible


def test_option_checks():
    with pytest.raises(settings.config.ConfigError, match="typo_rate"):
        collect.options(settings.load(), ["--typo-rate", "2"])
