import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import config  # noqa: E402


def write(tmp: Path, text: str) -> Path:
    p = tmp / "config.yaml"
    p.write_text(text, encoding="utf-8")
    return p


TWO_PROFILES = """
provider: {base_url: https://openrouter.ai/api/v1, api_key_env: OPENROUTER_API_KEY}
use: a
defaults: {temperature: 0.7, seed: 1234}
models:
  a: {id: vendor/a}
  b: {id: vendor/b, params: {temperature: 0.2}, provider: {order: [x], allow_fallbacks: false}}
"""


def test_shipped_config_uses_kimi():
    cfg = config.load()
    m = cfg.model()
    assert cfg.base_url.startswith("https://openrouter.ai/")
    assert cfg.api_key_env == "OPENROUTER_API_KEY"
    assert m.id == "moonshotai/kimi-k3.1-pro" and "temperature" in m.params


def test_profile_params_override_defaults(tmp_path: Path):
    cfg = config.load(write(tmp_path, TWO_PROFILES))
    assert cfg.model("b").params == {"temperature": 0.2, "seed": 1234}
    assert cfg.model().params == {"temperature": 0.7, "seed": 1234}


def test_unknown_profile_raises(tmp_path: Path):
    with pytest.raises(KeyError):
        config.load().model("nope")
    with pytest.raises(KeyError):
        config.load(write(tmp_path, TWO_PROFILES.replace("use: a", "use: missing")))


def test_key_from_root_dotenv_then_environment(tmp_path: Path):
    cfg = config.load()
    assert config.DOTENV == config.ROOT / ".env"
    filled, empty = tmp_path / "a.env", tmp_path / "b.env"
    filled.write_text('# c\nOPENROUTER_API_KEY="sk-root"\n', encoding="utf-8")
    empty.write_text("OPENROUTER_API_KEY=\n", encoding="utf-8")
    assert config.api_key(cfg, dotenv=filled, env={"OPENROUTER_API_KEY": "sk-env"}) == "sk-root"
    assert config.api_key(cfg, dotenv=empty, env={"OPENROUTER_API_KEY": "sk-env"}) == "sk-env"
    with pytest.raises(RuntimeError):
        config.api_key(cfg, dotenv=empty, env={})
    with pytest.raises(RuntimeError):
        config.api_key(cfg, dotenv=tmp_path / "missing.env", env={})


def test_request_has_routing_and_messages(tmp_path: Path):
    cfg = config.load(write(tmp_path, TWO_PROFILES))
    args = config.request(cfg, "hi", system="sys", model="b")
    assert args["model"] == "vendor/b"
    assert [m["role"] for m in args["messages"]] == ["system", "user"]
    assert args["extra_body"]["provider"]["allow_fallbacks"] is False
    assert "extra_body" not in config.request(cfg, "hi")   # no routing on profile a


def test_options_defaults_config_cli(tmp_path: Path):
    cfg = config.load(write(tmp_path, TWO_PROFILES + "seeds: {top: 20, limit: null}\n"))
    defaults = {"top": 8, "limit": None, "out": "x.json"}
    assert config.options(cfg, "seeds", defaults, {"top": None}) == {"top": 20, "limit": None, "out": "x.json"}
    assert config.options(cfg, "seeds", defaults, {"top": 5, "limit": 100})["top"] == 5
    assert config.options(cfg, "classify", {"a": 1}, {}) == {"a": 1}          # missing section
    bad = config.load(write(tmp_path, TWO_PROFILES + "seeds: {topp: 20}\n"))
    with pytest.raises(ValueError):
        config.options(bad, "seeds", defaults, {})


def test_repo_path():
    assert config.repo_path("personas/seeds.json") == config.ROOT / "personas" / "seeds.json"
    assert config.repo_path(config.ROOT / "a") == config.ROOT / "a"
