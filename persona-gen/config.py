"""Load persona-gen/config.yaml and send requests to OpenRouter.

  cfg = config.load()
  text = config.chat(cfg, "Describe ...")                 # generator model from `use:`
  resp = config.decide(cfg, "persona text", questions)    # Jev, OpenRouter Decisions API

config.yaml is the only source of settings: a missing key raises ConfigError
instead of falling back to a value hidden in code.
"""

from __future__ import annotations

import http.client
import json
import os
import sys
import time
import urllib.error
import urllib.request
from collections.abc import Callable, Mapping, Sequence
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, cast

import yaml

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
CONFIG = HERE / "config.yaml"
CORE_SECTIONS = ("provider", "use", "defaults", "models", "decisions")  # the rest are script sections
DOTENV = ROOT / ".env"  # repo root, git-ignored; copy of .env.example


class ConfigError(ValueError):
    """config.yaml is missing a setting or has an unknown one."""


def require(data: Mapping[str, Any], keys: Sequence[str], where: str) -> None:
    missing = [k for k in keys if k not in data]
    if missing:
        raise ConfigError(f"config.yaml [{where}]: missing {', '.join(missing)}")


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
    retries: int                  # extra attempts after a network error, 429 or 5xx
    timeout: float                # seconds per request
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
    data: dict[str, Any] = yaml.safe_load(path.read_text(encoding="utf-8")) or {}
    require(data, ("provider", "use", "models"), "top level")
    prov = cast(Mapping[str, Any], data["provider"])
    require(prov, ("base_url", "api_key_env", "retries", "timeout"), "provider")
    if int(prov["retries"]) < 0 or float(prov["timeout"]) <= 0:
        raise ConfigError("config.yaml [provider]: retries must be >= 0 and timeout > 0")
    defaults: dict[str, Any] = data.get("defaults", {})
    raw: dict[str, dict[str, Any]] = data["models"]
    models = {
        name: ModelProfile(name=name, id=str(m["id"]),
                           params={**defaults, **m.get("params", {})},
                           provider=m.get("provider"), notes=str(m.get("notes", "")))
        for name, m in raw.items()
    }
    dec: dict[str, Any] | None = data.get("decisions")
    if dec is not None:
        require(dec, ("url", "model"), "decisions")
    sections = {k: dict(cast(Mapping[str, Any], v)) for k, v in data.items()
                if k not in CORE_SECTIONS and isinstance(v, Mapping)}
    cfg = Config(base_url=str(prov["base_url"]), api_key_env=str(prov["api_key_env"]),
                 retries=int(prov["retries"]), timeout=float(prov["timeout"]),
                 use=data["use"], models=models,
                 decisions=Decisions(url=str(dec["url"]), model=str(dec["model"])) if dec else None,
                 sections=sections)
    cfg.model()  # fail early if `use` names no profile
    return cfg


def options(cfg: Config, section: str, keys: Sequence[str],
            cli: Mapping[str, Any]) -> dict[str, Any]:
    """Script settings: the config.yaml section, then command-line overrides.
    Every key must be set in config.yaml (null is a value); a missing or unknown
    key raises ConfigError. A CLI value of None means "not given"."""
    if section not in cfg.sections:
        raise ConfigError(f"config.yaml has no [{section}] section")
    conf = cfg.sections[section]
    require(conf, keys, section)
    unknown = set(conf) - set(keys)
    if unknown:
        raise ConfigError(f"config.yaml [{section}]: unknown keys {sorted(unknown)}; "
                          f"known: {', '.join(sorted(keys))}")
    given = {k: v for k, v in cli.items() if v is not None and k in keys}
    return {**conf, **given}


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
    messages: list[dict[str, Any]] = []
    if system:
        messages.append({"role": "system", "content": system})
    messages.append({"role": "user", "content": prompt})
    return messages_request(cfg, messages, model=model)


def messages_request(cfg: Config, messages: Sequence[Mapping[str, Any]],
                     tools: Sequence[Mapping[str, Any]] | None = None,
                     model: str | None = None) -> dict[str, Any]:
    """The same for a whole conversation, optionally with tools (OpenAI function format)."""
    m = cfg.model(model)
    args: dict[str, Any] = {"model": m.id, "messages": [dict(x) for x in messages], **m.params}
    if tools:
        args["tools"] = [dict(t) for t in tools]
    if m.provider:
        args["extra_body"] = {"provider": m.provider}
    return args


def _create(cfg: Config, args: Mapping[str, Any]) -> Any:
    from openai import OpenAI
    from openai.types.chat import ChatCompletion

    client = OpenAI(base_url=cfg.base_url, api_key=api_key(cfg),
                    max_retries=cfg.retries, timeout=cfg.timeout)
    return cast(ChatCompletion, client.chat.completions.create(**args)).choices[0].message


def chat(cfg: Config, prompt: str, system: str | None = None, model: str | None = None) -> str:
    """One chat completion; returns the message text."""
    return _create(cfg, request(cfg, prompt, system, model)).content or ""


def complete(cfg: Config, messages: Sequence[Mapping[str, Any]],
             tools: Sequence[Mapping[str, Any]] | None = None,
             model: str | None = None) -> dict[str, Any]:
    """One turn of a conversation; returns the assistant message as a dict
    (role, content, tool_calls), ready to append to messages."""
    msg = _create(cfg, messages_request(cfg, messages, tools, model))
    return cast(dict[str, Any], msg.model_dump(exclude_none=True))


def decision_request(cfg: Config, state: str, questions: Mapping[str, Any]) -> dict[str, Any]:
    """Body for POST /api/alpha/decisions, built without network."""
    if cfg.decisions is None:
        raise KeyError("config.yaml has no `decisions:` section")
    return {"model": cfg.decisions.model, "state": state, "questions": dict(questions)}


RETRY_STATUS = {429, 500, 502, 503, 504}
# Dropped connection, DNS failure, timeout, truncated response; HTTPError is handled first.
NETWORK_ERRORS = (urllib.error.URLError, TimeoutError, ConnectionError, http.client.HTTPException)


def decide(cfg: Config, state: str, questions: Mapping[str, Any],
           opener: Callable[..., Any] = urllib.request.urlopen,
           sleep: Callable[[float], None] = time.sleep) -> dict[str, Any]:
    """One Decisions request; returns the parsed response. Retries network errors,
    429 and 5xx up to provider.retries times with backoff (1, 2, 4 ... s)."""
    body = json.dumps(decision_request(cfg, state, questions)).encode("utf-8")
    assert cfg.decisions is not None
    req = urllib.request.Request(cfg.decisions.url, data=body, method="POST", headers={
        "Authorization": f"Bearer {api_key(cfg)}", "Content-Type": "application/json"})
    for attempt in range(cfg.retries + 1):
        last = attempt == cfg.retries
        try:
            with opener(req, timeout=cfg.timeout) as resp:
                return cast(dict[str, Any], json.loads(resp.read().decode("utf-8")))
        except urllib.error.HTTPError as e:
            if e.code not in RETRY_STATUS or last:
                detail = e.read().decode("utf-8", "replace")[:500]
                raise RuntimeError(f"Decisions API {e.code}: {detail}") from e
            why = f"HTTP {e.code}"
        except NETWORK_ERRORS as e:
            if last:
                raise RuntimeError(f"Decisions API unreachable after {attempt + 1} attempt(s): "
                                   f"{type(e).__name__}: {e}") from e
            why = type(e).__name__
        wait = 2.0 ** attempt
        print(f"  Decisions API {why}; retry {attempt + 1}/{cfg.retries} in {wait:.0f}s", file=sys.stderr)
        sleep(wait)
    raise AssertionError("unreachable")
