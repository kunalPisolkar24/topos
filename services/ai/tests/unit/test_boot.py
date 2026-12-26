import asyncio
from types import SimpleNamespace
from typing import Any

import pytest
from fastapi import FastAPI

from app.boot import lifecycle as boot
from app.boot import wiring
from app.config import DeploymentEnvironment, Settings
from app.platform.observability import NullObservability


class StubProvider:
    def __init__(self, values: dict[str, str]) -> None:
        self._values = values

    def get(self, key: str, default: str | None = None) -> str | None:
        return self._values.get(key, default)


class SpyObservability(NullObservability):
    def __init__(self) -> None:
        self.shutdowns = 0

    def shutdown(self) -> None:
        self.shutdowns += 1


class _SettingsFactory:
    def __call__(self) -> Settings:
        return Settings.model_validate({"api_key": "a" * 20})


@pytest.fixture
def settings() -> _SettingsFactory:
    return _SettingsFactory()


def test_settings_come_from_the_config_plane(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(
        wiring,
        "ConfigFactory",
        SimpleNamespace(
            create=lambda flick: StubProvider({"API_KEY": "a" * 20, "LOG_LEVEL": "debug"})
        ),
    )

    resolved = wiring.resolve_settings(DeploymentEnvironment.DEV)

    assert resolved.api_key == "a" * 20
    assert resolved.log_level == "debug"


def test_lifespan_wires_state_and_flushes_on_exit(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    resolved = settings()
    obs = SpyObservability()
    monkeypatch.setattr(boot, "resolve_settings", lambda flick: resolved)
    monkeypatch.setattr(boot, "build_observability_service", lambda *_: obs)
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            assert app.state.settings is resolved
            assert app.state.observability is obs
            assert app.state.llm is not None
            assert obs.shutdowns == 0
        assert obs.shutdowns == 1

    asyncio.run(exercise())


def test_lifespan_configures_logging_from_the_settings(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    captured: dict[str, Any] = {}

    def capture(level: Any, service: str = "", version: str = "", environment: str = "") -> None:
        captured.update(level=level, service=service, version=version, environment=environment)

    monkeypatch.setattr(boot, "resolve_settings", lambda flick: settings())
    monkeypatch.setattr(boot, "configure_logging", capture)
    monkeypatch.setattr(boot, "build_observability_service", lambda *_: SpyObservability())
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            pass

    asyncio.run(exercise())

    assert captured == {
        "level": "info",
        "service": "ai",
        "version": "dev",
        "environment": "dev",
    }


def test_lifespan_flushes_when_a_later_wiring_step_fails(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    obs = SpyObservability()

    class FlakyLogger:
        def __init__(self) -> None:
            self.calls = 0

        def info(self, *_args: Any, **_kwargs: Any) -> None:
            self.calls += 1
            if self.calls == 1:
                raise RuntimeError("wiring broke")

    monkeypatch.setattr(boot, "resolve_settings", lambda flick: settings())
    monkeypatch.setattr(boot, "build_observability_service", lambda *_: obs)
    monkeypatch.setattr(boot, "logger", FlakyLogger())
    app = FastAPI()

    async def exercise() -> None:
        with pytest.raises(RuntimeError, match="wiring broke"):
            async with boot.lifespan(app):
                pass
        assert obs.shutdowns == 1

    asyncio.run(exercise())


def test_lifespan_does_not_flush_when_observability_never_starts(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    def fail(*_: Any) -> None:
        raise RuntimeError("no telemetry")

    monkeypatch.setattr(boot, "resolve_settings", lambda flick: settings())
    monkeypatch.setattr(boot, "build_observability_service", fail)
    app = FastAPI()

    async def exercise() -> None:
        with pytest.raises(RuntimeError, match="no telemetry"):
            async with boot.lifespan(app):
                pass

    asyncio.run(exercise())


def test_lifespan_wires_the_llm_from_settings(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    resolved = settings()
    sentinel = object()
    built_with: list[Settings] = []

    def build(candidate: Settings) -> object:
        built_with.append(candidate)
        return sentinel

    monkeypatch.setattr(boot, "resolve_settings", lambda flick: resolved)
    monkeypatch.setattr(boot, "build_llm", build)
    monkeypatch.setattr(boot, "build_observability_service", lambda *_: NullObservability())
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            assert app.state.llm is sentinel

    asyncio.run(exercise())
    assert built_with == [resolved]


def test_build_llm_wires_bedrock_with_endpoint_and_retry_config(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    built: dict[str, Any] = {}

    class FakeFactory:
        def __init__(self, region: str, endpoint_url: str | None = None) -> None:
            built["region"] = region
            built["endpoint_url"] = endpoint_url

        def create_client(self, service: str, *, config: Any = None) -> str:
            built["service"] = service
            built["config"] = config
            return "client"

    monkeypatch.setattr(wiring, "AWSClientFactory", FakeFactory)
    monkeypatch.setattr(wiring, "BedrockLLM", lambda client, model_id: (client, model_id))
    settings = Settings.model_validate(
        {
            "api_key": "a" * 20,
            "bedrock_model_id": "global.anthropic.claude-haiku-5-5",
            "aws_region": "ap-south-1",
            "aws_endpoint_url": "http://localhost:4566",
            "bedrock_timeout_seconds": 42,
        }
    )

    assert wiring.build_llm(settings) == ("client", "global.anthropic.claude-haiku-5-5")
    assert built["region"] == "ap-south-1"
    assert built["endpoint_url"] == "http://localhost:4566"
    assert built["service"] == "bedrock-runtime"
    assert built["config"].read_timeout == 42
    assert built["config"].retries["max_attempts"] == 3
