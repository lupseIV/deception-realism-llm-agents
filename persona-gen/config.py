"""Load persona-gen/config.yaml and send requests to OpenRouter.

  cfg = config.load()
  text = config.chat(cfg, "Describe ...")                 # generator model from `use:`
  resp = config.decide(cfg, "persona text", questions)    # Jev, OpenRouter Decisions API
"""

from __future__ import annotations

import json
import os
import time
import urllib.error
import urllib.request
from collections.abc import Mapping
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, cast

import yaml

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
CONFIG = HERE / "config.yaml"
SCRIPT_SECTIONS = ("seeds", "classify")
DOTENV = ROOT / ".env"  # repo root, git-ignored; copy of .env.example


@dataclass(frozen=True)
class ModelProfile:
    name: str
    id: str
    params: dict[str, Any] = field(default_factory=dict[str, Any])
    provider: dict[str, Any] | None = None
    notes: str = ""


@dataclass(frozen=True)
class Decisions:
    """OpenRouter Decisions API (alpha) and the decision model, e.g. Jev."""

    url: str
    model: str


@dataclass(frozen=True)
class Config:
    base_url: str
    api_key_env: str
    use: str
    models: dict[str, ModelProfile]
    decisions: Decisions | None = None
    sections: dict[str, dict[str, Any]] = field(default_factory=dict[str, dict[str, Any]])

    def model(self, name: str | None = None) -> ModelProfile:
        key = name or self.use
        if key not in self.models:
            raise KeyError(f"unknown model profile {key!r}; known: {', '.join(sorted(self.models))}")
        return self.models[key]


def load(path: Path = CONFIG) -> Config:
    data: dict[str, Any] = yaml.safe_load(path.read_text(encoding="utf-8"))
    defaults: dict[str, Any] = data.get("defaults", {})
    raw: dict[str, dict[str, Any]] = data.get("models", {})
    models = {
        name: ModelProfile(name=name, id=str(m["id"]),
                           params={**defaults, **m.get("params", {})},
                           provider=m.get("provider"), notes=str(m.get("notes", "")))
        for name, m in raw.items()
    }
    dec: dict[str, Any] | None = data.get("decisions")
    cfg = Config(base_url=data["provider"]["base_url"],
                 api_key_env=data["provider"]["api_key_env"], use=data["use"], models=models,
                 decisions=Decisions(url=str(dec["url"]), model=str(dec["model"])) if dec else None,
                 sections={k: dict(cast(Mapping[str, Any], data.get(k) or {})) for k in SCRIPT_SECTIONS})
    cfg.model()  # fail early if `use` names no profile
    return cfg


def options(cfg: Config, section: str, defaults: Mapping[str, Any],
            cli: Mapping[str, Any]) -> dict[str, Any]:
    """Script settings: built-in defaults < config.yaml section < command line.
    A CLI value of None means "not given" and does not override."""
    conf = cfg.sections.get(section, {})
    unknown = set(conf) - set(defaults)
    if unknown:
        raise ValueError(f"config.yaml [{section}]: unknown keys {sorted(unknown)}; "
                         f"known: {', '.join(sorted(defaults))}")
    given = {k: v for k, v in cli.items() if v is not None}
    return {**defaults, **conf, **given}


def repo_path(value: str | Path) -> Path:
    """A config path: absolute as is, otherwise relative to the repo root."""
    p = Path(value)
    return p if p.is_absolute() else ROOT / p


def read_dotenv(path: Path) -> dict[str, str]:
    """KEY=value lines; blank lines, comments and missing files are ignored."""
    if not path.is_file():
        return {}
    out: dict[str, str] = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        k, v = line.split("=", 1)
        out[k.strip()] = v.strip().strip('"').strip("'")
    return out


def api_key(cfg: Config, dotenv: Path = DOTENV, env: Mapping[str, str] = os.environ) -> str:
    """Key from the repo root .env; the environment is only a fallback (e.g. CI)."""
    v = read_dotenv(dotenv).get(cfg.api_key_env) or env.get(cfg.api_key_env)
    if not v:
        raise RuntimeError(f"{cfg.api_key_env} is empty: set it in {dotenv} "
                           "(copy .env.example to .env)")
    return v


def request(cfg: Config, prompt: str, system: str | None = None,
            model: str | None = None) -> dict[str, Any]:
    """Arguments for client.chat.completions.create, built without network."""
    m = cfg.model(model)
    messages: list[dict[str, str]] = []
    if system:
        messages.append({"role": "system", "content": system})
    messages.append({"role": "user", "content": prompt})
    args: dict[str, Any] = {"model": m.id, "messages": messages, **m.params}
    if m.provider:
        args["extra_body"] = {"provider": m.provider}
    return args


def chat(cfg: Config, prompt: str, system: str | None = None, model: str | None = None) -> str:
    """One chat completion; returns the message text."""
    from openai import OpenAI
    from openai.types.chat import ChatCompletion

    client = OpenAI(base_url=cfg.base_url, api_key=api_key(cfg))
    resp = cast(ChatCompletion, client.chat.completions.create(**request(cfg, prompt, system, model)))
    return resp.choices[0].message.content or ""


def decision_request(cfg: Config, state: str, questions: Mapping[str, Any]) -> dict[str, Any]:
    """Body for POST /api/alpha/decisions, built without network."""
    if cfg.decisions is None:
        raise KeyError("config.yaml has no `decisions:` section")
    return {"model": cfg.decisions.model, "state": state, "questions": dict(questions)}


RETRY_STATUS = {429, 500, 502, 503, 504}


def decide(cfg: Config, state: str, questions: Mapping[str, Any],
           retries: int = 3, timeout: float = 60.0) -> dict[str, Any]:
    """One Decisions request; returns the parsed response. Retries 429/5xx with backoff."""
    body = json.dumps(decision_request(cfg, state, questions)).encode("utf-8")
    assert cfg.decisions is not None
    req = urllib.request.Request(cfg.decisions.url, data=body, method="POST", headers={
        "Authorization": f"Bearer {api_key(cfg)}", "Content-Type": "application/json"})
    for attempt in range(retries + 1):
        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                return cast(dict[str, Any], json.loads(resp.read().decode("utf-8")))
        except urllib.error.HTTPError as e:
            if e.code not in RETRY_STATUS or attempt == retries:
                detail = e.read().decode("utf-8", "replace")[:500]
                raise RuntimeError(f"Decisions API {e.code}: {detail}") from e
        time.sleep(2 ** attempt)
    raise AssertionError("unreachable")
