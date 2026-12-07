import re
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import settings  # noqa: E402

config = settings.config


def test_shipped_config_uses_kimi_and_its_own_file():
    cfg = settings.load()
    assert cfg.model().id == "moonshotai/kimi-k3.1-pro"
    assert set(settings.SECTIONS) <= set(cfg.sections)
    assert "generate" not in cfg.sections  # not persona-gen's config.yaml


def test_every_section_has_exactly_its_keys():
    cfg = settings.load()
    for name in settings.SECTIONS:
        opt = settings.section(cfg, name, {})
        assert set(opt) == set(settings.SECTIONS[name])


def test_missing_and_unknown_keys_stop(tmp_path: Path):
    text = settings.CONFIG.read_text(encoding="utf-8")
    missing = tmp_path / "missing.yaml"
    missing.write_text(re.sub(r"\n  tasks_per_day:[^\n]*", "", text), encoding="utf-8")
    with pytest.raises(config.ConfigError, match="missing tasks_per_day"):
        settings.section(settings.load(missing), "plan", {})
    unknown = tmp_path / "unknown.yaml"
    unknown.write_text(text.replace("\n  tasks_per_day:", "\n  colour: red\n  tasks_per_day:"), encoding="utf-8")
    with pytest.raises(config.ConfigError, match="unknown keys"):
        settings.section(settings.load(unknown), "plan", {})


def test_cli_overrides_and_levels_are_checked():
    cfg = settings.load()
    assert settings.section(cfg, "plan", {"roles": ["server-host"], "force": None})["roles"] == ["server-host"]
    with pytest.raises(config.ConfigError, match="levels"):
        settings.section(cfg, "execute", {"levels": ["extreme"]})
    with pytest.raises(config.ConfigError, match="days_back"):
        cfg.sections["plan"] = {**cfg.sections["plan"], "days_back": {"low": 30}}
        settings.section(cfg, "plan", {"levels": ["low", "high"]})


def test_every_role_has_a_base_image():
    roles = {p.stem for p in (config.ROOT / "persona-gen" / "roles").glob("*.json")}
    assert roles <= set(settings.section(settings.load(), "execute", {})["base_image"])


def test_network_is_set_per_level():
    cfg = settings.load()
    assert settings.section(cfg, "execute", {})["network"] == {"low": "none", "medium": "none", "high": "bridge"}
    cfg.sections["execute"] = {**cfg.sections["execute"], "network": {"low": "none"}}
    with pytest.raises(config.ConfigError, match="network: no value for"):
        settings.section(cfg, "execute", {"levels": ["low", "high"]})
