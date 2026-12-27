import socket
from pathlib import Path

import pytest

from app.config.adapters.dotenv import DotEnvAdapter
from app.config.errors import ConfigFetchError
from app.config.factories.config_factory import ConfigFactory
from app.config.settings import Settings, deployment_flick

LOCAL_AWS_ADDR = ("127.0.0.1", 4566)
PLANE_PATH = Path(__file__).resolve().parents[3] / "infra" / "environments" / ".env"

_SECRET_NAMES = ("API_KEY", "NEW_RELIC_LICENSE_KEY")
_TEXT_KNOBS = ("OTEL_SERVICE_NAME",)
_OPTIONAL_KNOBS = ("OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_SERVICE_VERSION")


def _local_aws_reachable() -> bool:
    try:
        with socket.create_connection(LOCAL_AWS_ADDR, timeout=1.0):
            return True
    except OSError:
        return False


def _plane(monkeypatch: pytest.MonkeyPatch, tmp_path: Path, region: str) -> None:
    monkeypatch.setenv("ENV_TYPE", "prod")
    monkeypatch.setenv("AWS_REGION", region)
    monkeypatch.setenv("AWS_ACCESS_KEY_ID", "test")
    monkeypatch.setenv("AWS_SECRET_ACCESS_KEY", "test")
    monkeypatch.setenv("AWS_CONFIG_FILE", str(tmp_path / "config"))
    monkeypatch.setenv("AWS_SHARED_CREDENTIALS_FILE", str(tmp_path / "credentials"))
    monkeypatch.setenv("AWS_ENDPOINT_URL", "http://localhost:4566")


def test_the_prod_plane_reads_the_seeded_local_planes(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch
) -> None:
    if not _local_aws_reachable():
        pytest.skip("local AWS emulator not reachable on :4566")

    env = DotEnvAdapter(PLANE_PATH).fetch()
    _plane(monkeypatch, tmp_path, env["AWS_REGION"])

    settings = Settings.from_provider(ConfigFactory.create(deployment_flick()))

    for name in _SECRET_NAMES:
        seeded = env.get(name, "")
        resolved = getattr(settings, name.lower())
        if seeded == "":
            assert resolved is None, f"{name} must stay unset when the plane does not seed it"
        elif resolved != seeded:
            pytest.fail(f"{name} did not come off the seeded secrets blob")

    for name in _TEXT_KNOBS:
        seeded = env.get(name, "")
        if seeded == "":
            continue
        assert getattr(settings, name.lower()) == seeded, (
            f"{name} did not come off the seeded SSM tree"
        )

    for name in _OPTIONAL_KNOBS:
        seeded = env.get(name, "")
        assert getattr(settings, name.lower()) == (seeded or None), (
            f"{name} did not come off the seeded SSM tree"
        )


def test_a_dead_plane_fails_the_boot_loudly(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch
) -> None:
    _plane(monkeypatch, tmp_path, "ap-southeast-2")
    monkeypatch.setenv("AWS_ENDPOINT_URL", "http://localhost:9999")

    with pytest.raises(ConfigFetchError) as excinfo:
        Settings.from_provider(ConfigFactory.create(deployment_flick()))

    assert "topos/ai/secrets" in str(excinfo.value)
    assert "check the runtime role" in str(excinfo.value)
