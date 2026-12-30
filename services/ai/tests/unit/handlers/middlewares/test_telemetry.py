from collections.abc import Iterator
from contextlib import contextmanager

import pytest
from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.handlers.middlewares.telemetry import RequestTelemetryMiddleware


class SpyObservability:
    def __init__(self) -> None:
        self.entered = 0
        self.exited = 0

    @contextmanager
    def track_request(self) -> Iterator[None]:
        self.entered += 1
        try:
            yield
        finally:
            self.exited += 1


def _app(spy: SpyObservability) -> FastAPI:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.state.observability = spy

    @app.get("/ok")
    def ok() -> dict[str, str]:
        return {"status": "ok"}

    @app.get("/boom")
    def boom() -> None:
        raise RuntimeError("boom")

    return app


def test_the_bracket_opens_and_closes_for_a_normal_request() -> None:
    spy = SpyObservability()

    with TestClient(_app(spy)) as client:
        assert client.get("/ok").status_code == 200

    assert (spy.entered, spy.exited) == (1, 1)


def test_missing_observability_state_is_a_noop() -> None:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)

    @app.get("/ok")
    def ok() -> dict[str, str]:
        return {"status": "ok"}

    assert TestClient(app).get("/ok").status_code == 200


def test_an_unrelated_failure_propagates() -> None:
    spy = SpyObservability()

    with TestClient(_app(spy)) as client, pytest.raises(RuntimeError, match="boom"):
        client.get("/boom")

    assert (spy.entered, spy.exited) == (1, 1)
