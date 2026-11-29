import io
import sys
import urllib.error
from pathlib import Path
from typing import Any

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import config  # noqa: E402


def write(tmp: Path, text: str) -> Path:
    p = tmp / "config.yaml"
    p.write_text(text, encoding="utf-8")
    return p


TWO_PROFILES = """
provider: {base_url: https://openrouter.ai/api/v1, api_key_env: OPENROUTER_API_KEY, retries: 2, timeout: 5}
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


def test_options_config_then_cli_every_key_required(tmp_path: Path):
    cfg = config.load(write(tmp_path, TWO_PROFILES + "seeds: {top: 20, limit: null}\n"))
    keys = ("top", "limit")
    assert config.options(cfg, "seeds", keys, {"top": None}) == {"top": 20, "limit": None}
    assert config.options(cfg, "seeds", keys, {"top": 5, "limit": 100}) == {"top": 5, "limit": 100}
    with pytest.raises(config.ConfigError, match="missing out"):
        config.options(cfg, "seeds", ("top", "limit", "out"), {})
    with pytest.raises(config.ConfigError, match="no \\[classify\\]"):
        config.options(cfg, "classify", ("a",), {})
    bad = config.load(write(tmp_path, TWO_PROFILES + "seeds: {top: 20, limit: null, topp: 1}\n"))
    with pytest.raises(config.ConfigError, match="unknown"):
        config.options(bad, "seeds", keys, {})


def test_any_extra_top_level_mapping_is_a_script_section(tmp_path: Path):
    cfg = config.load(write(tmp_path, TWO_PROFILES + "generate: {out: personas}\n"))
    assert cfg.sections == {"generate": {"out": "personas"}}
    assert set(config.load().sections) >= {"seeds", "classify"}


def test_missing_provider_setting_stops(tmp_path: Path):
    with pytest.raises(config.ConfigError, match="missing retries"):
        config.load(write(tmp_path, TWO_PROFILES.replace(" retries: 2,", "")))
    with pytest.raises(config.ConfigError, match="missing use"):
        config.load(write(tmp_path, TWO_PROFILES.replace("use: a\n", "")))


DEC = TWO_PROFILES + "decisions: {url: https://x/decisions, model: typesafe/jev-1.14}\n"


class Reply(io.BytesIO):
    def __enter__(self) -> "Reply":
        return self

    def __exit__(self, *exc: object) -> None:
        self.close()


def opener(outcomes: list[Exception | str], calls: list[float]) -> Any:
    def urlopen(req: object, timeout: float) -> Reply:
        calls.append(timeout)
        o = outcomes.pop(0)
        if isinstance(o, Exception):
            raise o
        return Reply(o.encode("utf-8"))
    return urlopen


def http_error(code: int) -> urllib.error.HTTPError:
    return urllib.error.HTTPError("https://x", code, "err", {}, io.BytesIO(b"detail"))  # type: ignore[arg-type]


def test_decide_retries_network_errors_and_5xx(tmp_path: Path, monkeypatch: pytest.MonkeyPatch):
    monkeypatch.setenv("OPENROUTER_API_KEY", "sk-test")
    monkeypatch.setattr(config, "DOTENV", tmp_path / "none.env")
    cfg = config.load(write(tmp_path, DEC))
    calls: list[float] = []
    waits: list[float] = []
    outs: list[Exception | str] = [urllib.error.URLError("dns"), http_error(503), '{"answers": {}}']
    got = config.decide(cfg, "s", {}, opener=opener(outs, calls), sleep=waits.append)
    assert got == {"answers": {}} and calls == [5.0, 5.0, 5.0] and waits == [1.0, 2.0]


def test_decide_gives_up_after_retries_and_not_on_4xx(tmp_path: Path, monkeypatch: pytest.MonkeyPatch):
    monkeypatch.setenv("OPENROUTER_API_KEY", "sk-test")
    monkeypatch.setattr(config, "DOTENV", tmp_path / "none.env")
    cfg = config.load(write(tmp_path, DEC))
    calls: list[float] = []
    outs: list[Exception | str] = [TimeoutError(), ConnectionResetError(), TimeoutError()]
    with pytest.raises(RuntimeError, match="unreachable after 3"):
        config.decide(cfg, "s", {}, opener=opener(outs, calls), sleep=lambda _: None)
    calls.clear()
    with pytest.raises(RuntimeError, match="400"):
        config.decide(cfg, "s", {}, opener=opener([http_error(400)], calls), sleep=lambda _: None)
    assert len(calls) == 1


def test_repo_path():
    assert config.repo_path("personas/seeds.json") == config.ROOT / "personas" / "seeds.json"
    assert config.repo_path(config.ROOT / "a") == config.ROOT / "a"
