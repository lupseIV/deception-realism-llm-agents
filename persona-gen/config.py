"""Load persona-gen/config.yaml and send chat requests to OpenRouter.

  cfg = config.load()
  text = config.chat(cfg, "Describe ...")                  # model from `use:`
  text = config.chat(cfg, "Describe ...", model="gemma4-31b-free")
"""

from __future__ import annotations

import os
from collections.abc import Mapping, Sequence
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, cast

import yaml

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
CONFIG = HERE / "config.yaml"
DOTENVS = (HERE / ".env", ROOT / ".env")


@dataclass(frozen=True)
class ModelProfile:
    name: str
    id: str
    params: dict[str, Any] = field(default_factory=dict[str, Any])
    provider: dict[str, Any] | None = None
    notes: str = ""


@dataclass(frozen=True)
class Config:
    base_url: str
    api_key_env: str
    use: str
    models: dict[str, ModelProfile]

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
    cfg = Config(base_url=data["provider"]["base_url"],
                 api_key_env=data["provider"]["api_key_env"], use=data["use"], models=models)
    cfg.model()  # fail early if `use` names no profile
    return cfg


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


def api_key(cfg: Config, env: Mapping[str, str] = os.environ,
            dotenvs: Sequence[Path] = DOTENVS) -> str:
    """Key from the environment, then the first .env that sets it to a non-empty value."""
    if env.get(cfg.api_key_env):
        return env[cfg.api_key_env]
    for p in dotenvs:
        v = read_dotenv(p).get(cfg.api_key_env)
        if v:
            return v
    raise RuntimeError(f"{cfg.api_key_env} is not set (environment, "
                       + ", ".join(str(p) for p in dotenvs) + ")")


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
