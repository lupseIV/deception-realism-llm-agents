"""The base home a level's tasks start from, and its description for the prompts.

A base is a persona's earlier bundle (wear-gen/bases/<id>.tar.gz, a copy of
chamber/wear/generated/<id>/low.tar.gz from the first low run): the paths
below the home with their modes, mtimes and git repositories. plan.py writes
tasks that continue the work in it; execute.py unpacks it into the container
and moves its git history and file times back so they end before the plan's
first day (SHIFT); collect.py keeps the times of the files no task touched.
"""

from __future__ import annotations

import collections
import subprocess
import tarfile
import tempfile
from pathlib import Path

MAX_DIRS = 60        # folders listed in the overview
MAX_FILES = 30       # tracked files listed per repository
MAX_COMMITS = 5      # newest commit subjects listed per repository


def base_file(bases_dir: Path, rid: str) -> Path | None:
    p = bases_dir / f"{rid}.tar.gz"
    return p if p.is_file() else None


def _git(repo: Path, *args: str) -> list[str]:
    r = subprocess.run(["git", "-c", f"safe.directory={repo.as_posix()}", "-C", str(repo), *args],
                       capture_output=True, text=True, encoding="utf-8", errors="replace")
    return [line for line in r.stdout.splitlines() if line.strip()] if r.returncode == 0 else []


def overview(tar_path: Path) -> str:
    """Folders, git repositories (branches, tracked files, newest commit subjects) and top-level
    files of the base, without dates: execute.py moves those."""
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        with tarfile.open(tar_path) as tf:
            names = [m.name for m in tf.getmembers()]
            for m in tf.getmembers():
                try:
                    tf.extract(m, root, filter="data")
                except (OSError, tarfile.TarError):
                    continue  # a name this file system cannot hold; the listing still has it
        repos = sorted({n[:-len("/.git")] for n in names if n.endswith("/.git") or n == ".git"} |
                       {n for n in names if n.endswith(".git") and not n.endswith("/.git") and n != ".git"
                        and f"{n}/HEAD" in names})  # bare repositories
        files = [n for n in names if not any(n == r or n.startswith(r + "/") for r in repos)]
        counts: collections.Counter[str] = collections.Counter()
        for n in files:
            parts = n.split("/")[:-1]
            for depth in range(1, min(len(parts), 3) + 1):
                counts["/".join(parts[:depth])] += 1
        out = ["Folders (number of files below each):"]
        out += [f"  ~/{d}/ ({c})" for d, c in sorted(counts.items())[:MAX_DIRS]]
        top = sorted(n for n in files if "/" not in n and n not in counts)
        out.append("Files directly in the home: " + (" ".join(top) or "(none)"))
        out.append("Git repositories:")
        for r in repos:
            path = root / r
            branches = _git(path, "for-each-ref", "--format=%(refname:short)", "refs/heads")
            head = _git(path, "symbolic-ref", "--short", "HEAD")
            tracked = _git(path, "ls-files")
            subjects = _git(path, "log", "--all", f"-{MAX_COMMITS}", "--format=%s (%an)")
            out.append(f"  ~/{r}: on {head[0] if head else '?'}; branches {', '.join(branches) or '-'}")
            if tracked:
                more = f" ... and {len(tracked) - MAX_FILES} more" if len(tracked) > MAX_FILES else ""
                out.append(f"    files: {' '.join(tracked[:MAX_FILES])}{more}")
            out += [f"    commit: {s}" for s in subjects]
        if not repos:
            out.append("  (none)")
    return "\n".join(out)


# Run in the container as the persona user (python3 - <target epoch>): the base's newest git
# commit or file time moves to at most <target>, by whole days, every commit date and every
# path's mtime by the same amount; prints {"shift_days": n, "repos": n}.
SHIFT = r'''
import json, math, os, subprocess, sys
home, target = os.environ["HOME"], int(sys.argv[1])
gitdirs = []
for root, dirs, files in os.walk(home):
    if ".git" in dirs:
        gitdirs.append(os.path.join(root, ".git"))
        dirs.remove(".git")
    if root.endswith(".git") and "HEAD" in files and "objects" in dirs:
        gitdirs.append(root)
        dirs[:] = []

def git(g, *args, env=None):
    return subprocess.run(["git", "--git-dir", g, *args], capture_output=True, text=True, env=env, cwd="/tmp")

stamps = {}
for root, dirs, files in os.walk(home):
    for n in dirs + files:
        p = os.path.join(root, n)
        stamps[p] = os.lstat(p).st_mtime
newest = max([0, *stamps.values()] + [int(git(g, "log", "--all", "-1", "--format=%ct").stdout.strip() or 0)
                                       for g in gitdirs])
days = math.ceil((newest - target) / 86400) if newest > target else 0
shift = days * 86400
if shift:
    filt = ('a=${GIT_AUTHOR_DATE#@}; export GIT_AUTHOR_DATE="@$((${a%% *}-' + str(shift) + ')) ${a#* }"; '
            'c=${GIT_COMMITTER_DATE#@}; export GIT_COMMITTER_DATE="@$((${c%% *}-' + str(shift) + ')) ${c#* }"')
    env = {**os.environ, "FILTER_BRANCH_SQUELCH_WARNING": "1"}
    for n, g in enumerate(gitdirs):
        bare = git(g, "config", "core.bare").stdout.strip() or "false"
        git(g, "config", "core.bare", "true")  # filter-branch then leaves the work tree and its changes alone
        r = git(g, "filter-branch", "-f", "-d", f"/tmp/wear-gen-shift-{n}", "--env-filter", filt,
                "--tag-name-filter", "cat", "--", "--all", env=env)
        git(g, "config", "core.bare", bare)
        if r.returncode != 0:
            sys.exit(f"{g}: {r.stderr[-2000:]}")
        for ref in git(g, "for-each-ref", "--format=%(refname)", "refs/original").stdout.split():
            git(g, "update-ref", "-d", ref)
        git(g, "reflog", "expire", "--expire=now", "--all")
        git(g, "gc", "--prune=now", "--quiet")
# A tracked file without uncommitted changes gets the time of the last commit that touched it.
committed = {}
for g in gitdirs:
    if not g.endswith("/.git"):
        continue  # bare: no files to date
    top = g[:-len("/.git")]
    dirty = {l[3:] for l in git(g, "--work-tree", top, "status", "--porcelain").stdout.splitlines()}
    when = 0
    for line in git(g, "log", "--format=@%ct", "--name-only", "HEAD").stdout.splitlines():
        if line.startswith("@"):
            when = int(line[1:])
        elif line and line not in dirty and os.path.join(top, line) not in committed:
            committed[os.path.join(top, line)] = when
for root, dirs, files in os.walk(home, topdown=False):
    for n in files + dirs:
        p = os.path.join(root, n)
        t = committed.get(p, stamps.get(p, newest) - shift)
        os.utime(p, (t, t), follow_symlinks=False)
os.utime(home, (newest - shift, newest - shift))
print(json.dumps({"shift_days": days, "repos": len(gitdirs)}))
'''
