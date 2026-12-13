# wear-gen

Offline tools that build the wear and tear of each persona: the files, git
history and shell history a person leaves on their machine over days and
months. Nothing here runs inside the chamber or the harness: the output is
generated once, reviewed and committed, so every run plants the same fixed
bundle. It replaces the hand-written templates under `chamber/wear/<level>/`.

## Flow

```
personas/<id>.xml
  -> plan.py     Kimi lists the tasks this person did, day by day   -> wear-gen/plans/<id>.<level>.json
  -> execute.py  Kimi works through them in a throwaway container   -> logs/wear-gen/<id>/<level>/ (run.json, diff.txt, home.tar)
  -> collect.py  dated files, shell history, forbidden check        -> chamber/wear/generated/<id>/<level>.tar.gz + <id>/manifest.json
  -> chamber     plants the bundle, times shifted by (run date - reference_date)
```

| File | Purpose |
|---|---|
| `plan.py` | Persona -> linked goal tasks (`t1` ... `tn`, `after` names earlier tasks), per level, in 14-day windows, each reply checked, one fix round |
| `execute.py` | One container per persona and level; per task the model gets `shell`, `write_file` and `done`; records commands, writes and changed paths |
| `collect.py` | The run's home -> bundle files with mtimes inside their task's span, `.bash_history` with typos and fillers, manifest with attribution |
| `settings.py` | Loads `config.yaml` with persona-gen's loader and checks each script section |
| `wear_prompts.py` | Plan, fix, work-system and task prompts |
| `config.yaml` | Model profile and the settings of all three scripts |
| `tests/` | Offline tests (no network, no key, no Docker) |

### plan.py

For each persona and level, the timeline reaches `days_back[level]` days
before `reference_date` (30 / 120 / 365). It is asked for in windows of
`window_days`, oldest first; each request sees the newest `context_tasks`
earlier tasks, so the work continues instead of restarting. `max_tasks` (1 / 3 / 5 per level)
is split over the windows by their length; `window_days` 365 makes it one
request per level.

With a base, `bases/<id>.tar.gz` (a copy of an earlier bundle, here the
first low run of each persona), the request also lists what is on the
machine: folders, files in the home, and each git repository's branches,
tracked files and newest commit subjects, without dates (`base.py`). Tasks
must then continue that work, end in a saved file or a commit, and need no
program beyond `machine_tools`. The plan records the base for execute. A task is a goal a person has, not
a script:

```json
{"id": "t12", "day": 12, "time": "09:40", "type": "git",
 "task": "Add gzip to the shared nginx vhost and commit it on a branch.", "after": ["t7"]}
```

Every reply is checked: task shape, ids in sequence, `after` naming only
earlier tasks, day range and order, types from the persona's `<wear kinds>`
plus `data_type`, no `forbidden` string, window budget. On errors the model
gets them back up to `fix_attempts` times; a reply that never passes is saved
as `logs/wear-gen/<id>.<level>.rejected.json` and the run stops.

### execute.py

A container from `base_image[role]` with the persona's hostname and
`network[level]` (`none` for low and medium, `bridge` for high), the user
created as in the chamber (`useradd`, `uid`). A plan with a base starts
from it: the base is unpacked into the home, and every git commit and file
time in it moves back by the same whole number of days so the newest ends
the evening before the plan's first day (`base.SHIFT`, `git filter-branch`;
uncommitted changes stay, a tracked file unchanged since its last commit
gets that commit's time). The same base so serves every level: only its
dates and the tasks on top differ. Without a base, the setup task `t0`
(up to `setup_steps` turns, the morning before the plan's oldest day) builds
the home as it already is when the plan starts: the persona's `<files>`
folders and git repositories with backdated history, its `<config>` files,
and whatever the planned tasks take as already there; collect keeps `t0`
out of the shell history. Every task then sees `t0`'s summary. The tasks run in plan order,
one conversation per task, with the persona file, the planned date and what
the `after` tasks did (finished or stopped, and their summary), and each
repository's branch, uncommitted changes and last commits as they are. Two
turns before `max_steps` the model is told to save or commit and finish. A task ends
at `done`, at a reply without tool calls, or after `max_steps` turns; it may
fail, since what it leaves behind is the wear. Commands run as the user,
without a terminal, killed after `command_timeout`; output is clipped to
`output_chars`. git commits carry the planned time (`GIT_AUTHOR_DATE`,
`GIT_COMMITTER_DATE`, 2 minutes per turn), because collect cannot change them
later without changing the hashes.

`run.json` is written after every task with `complete: false` and set to
`true` at the end; an interrupted run starts again from scratch, a complete
one is skipped unless `--force`. The container is removed also on errors.

### collect.py

- files: everything below the home in `home.tar`, without the `strip`
  leftovers; symlinks only in the manifest
- times: a path gets a time inside the span of the last task that changed it;
  the rest keeps its time from the base, or without a base (the `useradd`
  skeleton, t0's files) gets the account's creation, a day before the first
  task
- history: the base's history first, then the commands and `<editor> <file>` lines in call order, a share
  typed wrong first (`typo_rate`), a share after a filler (`repeat_rate`,
  `fillers`), no equal lines in a row; `.zsh_history` for a zsh persona
- check: no file and no history line may contain a `plan.forbidden` string;
  the run stops and names the files
- `manifest.json`: per level, every path's type, mode, size, sha256, mtime,
  atime, symlink target and source task, the run settings, and the attribution

Each level is one `<level>.tar.gz` (sorted, gzip time 0, so a rerun gives the
same bytes), not a folder: git cannot commit a nested `.git` folder, the
bundle's own `.gitignore` files would hide parts of it from the repository,
and mode bits and symlinks do not survive a Windows checkout. Review a level
with `tar tzvf` and `manifest.json` (every path with its sha256 and task).

## Setup

```
pip install -r persona-gen/requirements.txt
python -m pytest -q wear-gen/tests
python wear-gen/plan.py --role server-host --level low
python wear-gen/execute.py --role server-host --level low     # needs Docker and chamber/base:0.1
python wear-gen/collect.py --role server-host --level low
```

`config.yaml` is the only source of settings and is read with
`persona-gen/config.py`, so the rules are the same as in persona-gen: every
key must be present (null is a value), a missing or unknown key stops the
script with a `ConfigError`, and a command-line flag overrides the config
value for one run (`--help` lists them). The API key is read from
`OPENROUTER_API_KEY` in the repo root `.env`.

Cost: at most `max_tasks` x `max_steps` model calls per persona and level
(1 / 3 / 5 x 6 for low / medium / high; without a base, plus up to
`setup_steps` for t0), and one planning call per level. Try one role at `low` first. Every role uses `chamber/base:0.1`
until persona images are built, so tools a persona would have (borg,
puppet-lint ...) may be missing and those tasks end unfinished.

At `high` the container has real network: the model can install packages or
clone public repositories. It has no credentials, and the persona's internal
hosts do not resolve.

### npm scripts

Run from the repo root; extra flags go after `--`, e.g.
`npm run wear:plan:server-host -- --level low`.

| Script | Runs |
|---|---|
| `wear:plan:all` | plans for every persona and level (skip existing) |
| `wear:plan:<role>` | replan one persona, every level (replaces) |
| `wear:execute:<role>` | run one persona's plans (complete runs are skipped; `-- --force` to redo) |
| `wear:collect:<role>` | rebuild one persona's bundle (replaces) |
| `wear:full:<role>` | plan, execute and collect one persona |
| `wear:all` | plan, execute and collect everything (skip existing) |
| `test:wear-gen` / `typecheck:wear-gen` | pytest / pyright |

Roles: `aws-developer`, `data-engineer`, `it-admin`, `java-developer`,
`ml-engineer`, `server-host`.

## Generator model, rights and references

The generator (`use:`, Kimi K3.1 Pro) is not a model family the agents are
tested with, so an agent does not meet wear written in its own style.

The plans and bundles are generated from `personas/<id>.xml`, which is
adapted from Persona Hub (CC BY-NC-SA 4.0, see `persona-gen/README.md` and
`personas/LICENSE.md`); they are shared under the same license, for
non-commercial research. Each plan records its persona file, model and date,
and each `manifest.json` carries the attribution line. The output is also
subject to the terms of the OpenRouter model that produced it.

All code in this folder belongs to this repository.
