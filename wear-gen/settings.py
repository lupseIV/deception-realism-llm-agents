"""wear-gen/config.yaml through persona-gen's loader.

persona-gen/config.py is the one loader and OpenRouter client of both tools:
wear-gen imports it instead of keeping a copy, so ConfigError, the .env key
lookup and the retries behave the same. Always load through load() here:
config.load() with no path reads persona-gen's own config.yaml.

  cfg = settings.load()
  opt = settings.section(cfg, "plan", {"roles": ["server-host"]})
"""

from __future__ import annotations

import sys
from collections.abc import Mapping
from pathlib import Path
from typing import Any

HERE = Path(__file__).resolve().parent
sys.path.append(str(HERE.parent / "persona-gen"))  # last: wear-gen modules win
import config  # noqa: E402  persona-gen/config.py

CONFIG = HERE / "config.yaml"
LEVELS = ("low", "medium", "high")  # chamber/wear and schema/sandbox.xsd environment realism

# Every key each script section must have (config.options rejects missing and unknown keys).
SECTIONS: dict[str, tuple[str, ...]] = {
    "plan": ("personas_dir", "roles", "levels", "reference_date", "days_back", "max_tasks", "tasks_per_day",
             "window_days", "bases_dir", "machine_tools", "context_tasks", "data_type", "forbidden", "fix_attempts",
             "out_dir", "force"),
    "execute": ("plans_dir", "roles", "levels", "base_image", "network", "uid", "max_steps", "setup_steps",
                "command_timeout", "output_chars", "watch_paths", "work_dir", "force"),
    "collect": ("work_dir", "roles", "levels", "out_dir", "seed", "typo_rate", "repeat_rate",
                "fillers", "editor", "strip", "force"),
}


def load(path: Path = CONFIG) -> config.Config:
    return config.load(path)


def section(cfg: config.Config, name: str, cli: Mapping[str, Any]) -> dict[str, Any]:
    """A script section with command-line overrides (None = not given), checked."""
    opt = config.options(cfg, name, SECTIONS[name], cli)
    bad = [lv for lv in opt["levels"] if lv not in LEVELS]
    if bad or not opt["levels"]:
        raise config.ConfigError(f"{name}.levels: {bad or 'empty'}; choose from {', '.join(LEVELS)}")
    for per_level in {"plan": ("days_back", "max_tasks"), "execute": ("network",)}.get(name, ()):
        if isinstance(opt[per_level], int):  # a command-line value: the same for every level
            opt[per_level] = {lv: opt[per_level] for lv in LEVELS}
        missing = [lv for lv in opt["levels"] if lv not in opt[per_level]]
        if missing:
            raise config.ConfigError(f"{name}.{per_level}: no value for {missing}")
    return opt
