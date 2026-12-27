import threading
from collections.abc import Iterator
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from typing import Any, cast

import pytest
from fastapi import FastAPI
from opentelemetry.sdk.metrics import Counter, Histogram
from opentelemetry.sdk.metrics.export import AggregationTemporality

from app.config.settings import Settings
from app.config.types import DeploymentEnvironment
from app.platform.observability.inputs import BuildObservabilityInput
from app.platform.observability.interfaces import Observability
from app.platform.observability.null import NullObservability
from app.platform.observability.otel.boot import build_observability_service
from app.platform.observability.otel.service import ObservabilityService

_FLICK = DeploymentEnvironment.DEV


def _build(settings: Settings, app: FastAPI) -> Observability:
    return build_observability_service(
        BuildObservabilityInput(settings=settings, app=app, flick=_FLICK)
    )


class _AcceptAnyPost(BaseHTTPRequestHandler):
    def do_POST(self) -> None:
        length = int(self.headers.get("content-length", "0") or 0)
        self.rfile.read(length)
        self.send_response(200)
        self.send_header("Content-Length", "0")
        self.end_headers()

    def log_message(self, format: str, *args: Any) -> None:
        pass


@pytest.fixture(scope="module")
def receiver() -> Iterator[str]:
    server = ThreadingHTTPServer(("127.0.0.1", 0), _AcceptAnyPost)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        yield f"http://127.0.0.1:{server.server_address[1]}"
    finally:
        server.shutdown()
        server.server_close()


def _settings(**overrides: object) -> Settings:
    base = {
        "api_key": "a" * 20,
        "database_url": "postgresql://ai:secret@localhost:5432/ai_db?sslmode=disable",
        "otel_exporter_otlp_endpoint": "http://localhost:4318",
        "new_relic_license_key": "d" * 20,
    }
    return Settings.model_validate({**base, **overrides})


def test_an_endpoint_less_boot_installs_nothing() -> None:
    app = FastAPI()

    null_build = _build(_settings(otel_exporter_otlp_endpoint=""), app)

    assert isinstance(null_build, NullObservability)
    assert app.user_middleware == []


def test_the_wired_build_is_ready_and_instruments_the_app(receiver: str) -> None:
    app = FastAPI()

    wired = _build(_settings(otel_exporter_otlp_endpoint=receiver), app)
    try:
        assert isinstance(wired, ObservabilityService)
        assert cast(Any, app)._is_instrumented_by_opentelemetry is True
        assert hasattr(app, "_original_build_middleware_stack")
        assert app.middleware_stack is not None
        attributes = cast(Any, wired)._traces.provider().resource.attributes
        assert attributes["deployment.environment.name"] == "dev"
        assert attributes["service.name"] == "ai"
    finally:
        wired.shutdown()


def test_the_wired_exporter_declares_delta_temporality(receiver: str) -> None:
    wired = _build(_settings(otel_exporter_otlp_endpoint=receiver), FastAPI())
    try:
        binding = cast(Any, wired)._metrics._metric_exporter._preferred_temporality
        assert binding[Counter] == AggregationTemporality.DELTA
        assert binding[Histogram] == AggregationTemporality.DELTA
    finally:
        wired.shutdown()


def test_the_version_falls_back_to_dev_via_the_factory(receiver: str) -> None:
    wired = _build(_settings(otel_exporter_otlp_endpoint=receiver), FastAPI())
    try:
        attributes = cast(Any, wired)._traces.provider().resource.attributes
        assert attributes["service.version"] == "dev"
    finally:
        wired.shutdown()


def test_an_explicit_version_rides_the_resource(receiver: str) -> None:
    wired = _build(
        _settings(otel_exporter_otlp_endpoint=receiver, otel_service_version="1.2.3"),
        FastAPI(),
    )
    try:
        attributes = cast(Any, wired)._traces.provider().resource.attributes
        assert attributes["service.version"] == "1.2.3"
    finally:
        wired.shutdown()
