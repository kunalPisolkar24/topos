"""The boot: settings resolve once, the pipeline wires from them, shutdown flushes."""

import asyncio
from types import SimpleNamespace
from typing import Any

import pytest
from fastapi import FastAPI

from app.boot import lifecycle as boot
from app.boot import wiring
from app.config import DeploymentEnvironment, Settings
from app.observability import NullObservability
from app.processing import (
    BuildExtractionServiceInput,
    BuildValidationServiceInput,
    CleaningKnobs,
    DocumentProcessingService,
)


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
        return Settings.model_validate(
            {
                "api_key": "a" * 20,
                "max_pdf_pages": 7,
                "docx_max_uncompressed_bytes": 999,
                "processing_budget_seconds": 3.0,
                "output_char_limit": 100,
                "header_repetition_ratio": 0.7,
                "repetition_min_pages": 3,
                "header_edge_zone_ratio": 0.1,
                "edge_zone_ratio": 0.05,
                "edge_tolerance_ratio": 0.01,
                "folio_monotonic_ratio": 0.6,
            }
        )


@pytest.fixture
def settings() -> _SettingsFactory:
    return _SettingsFactory()


def test_settings_come_from_the_config_plane(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(
        wiring,
        "ConfigFactory",
        SimpleNamespace(
            create=lambda flick: StubProvider({"API_KEY": "a" * 20, "MAX_PDF_PAGES": "7"})
        ),
    )

    resolved = wiring.resolve_settings(DeploymentEnvironment.DEV)

    assert resolved.api_key == "a" * 20
    assert resolved.max_pdf_pages == 7


def test_processing_is_built_from_the_settings_knobs(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    captured: dict[str, Any] = {}
    validation = object()
    extraction = object()

    def capture_validation(build: Any) -> object:
        captured["validation"] = build
        return validation

    def capture_extraction(build: Any) -> object:
        captured["extraction"] = build
        return extraction

    monkeypatch.setattr(wiring, "build_default_service", capture_validation)
    monkeypatch.setattr(wiring, "build_default_extraction_service", capture_extraction)

    service = wiring.build_processing(settings(), NullObservability())

    assert isinstance(service, DocumentProcessingService)
    assert captured["validation"] == BuildValidationServiceInput(
        max_pdf_pages=7,
        docx_max_uncompressed_bytes=999,
    )
    assert captured["extraction"] == BuildExtractionServiceInput(
        processing_budget_seconds=3.0,
        output_char_limit=100,
        cleaning_knobs=CleaningKnobs(
            header_repetition_ratio=0.7,
            repetition_min_pages=3,
            header_edge_zone_ratio=0.1,
            edge_zone_ratio=0.05,
            edge_tolerance_ratio=0.01,
            folio_monotonic_ratio=0.6,
        ),
    )


def test_lifespan_wires_state_and_flushes_on_exit(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    resolved = settings()
    obs = SpyObservability()
    processing = object()
    monkeypatch.setattr(boot, "resolve_settings", lambda flick: resolved)
    monkeypatch.setattr(boot, "build_observability_service", lambda *_: obs)
    monkeypatch.setattr(boot, "build_processing", lambda *_: processing)
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            assert app.state.settings is resolved
            assert app.state.observability is obs
            assert app.state.document_processing_service is processing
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
    monkeypatch.setattr(boot, "build_processing", lambda *_: object())
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            pass

    asyncio.run(exercise())

    assert captured == {
        "level": "info",
        "service": "document-parser",
        "version": "dev",
        "environment": "dev",
    }


def test_lifespan_flushes_when_a_later_wiring_step_fails(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    obs = SpyObservability()

    def fail(*_: Any) -> None:
        raise RuntimeError("wiring broke")

    monkeypatch.setattr(boot, "resolve_settings", lambda flick: settings())
    monkeypatch.setattr(boot, "build_observability_service", lambda *_: obs)
    monkeypatch.setattr(boot, "build_processing", fail)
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
