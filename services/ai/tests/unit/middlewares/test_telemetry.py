"""The telemetry middleware brackets requests and settles transport refusals."""

from collections.abc import Iterator
from contextlib import contextmanager

import pytest
from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.handlers import CORRUPT_DETAIL, TransportRejection
from app.middlewares import RequestTelemetryMiddleware
from app.observability.types import RejectionReason


class SpyObservability:
    def __init__(self) -> None:
        self.entered = 0
        self.exited = 0
        self.rejections: list[str] = []

    @contextmanager
    def track_request(self) -> Iterator[None]:
        self.entered += 1
        try:
            yield
        finally:
            self.exited += 1

    def record_rejection(self, reason: str) -> None:
        self.rejections.append(reason)


def _app(spy: SpyObservability) -> FastAPI:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.state.observability = spy

    @app.get("/ok")
    def ok() -> dict[str, str]:
        return {"status": "ok"}

    @app.get("/reject")
    def reject() -> None:
        raise TransportRejection(RejectionReason.MALFORMED, 422, CORRUPT_DETAIL)

    @app.get("/boom")
    def boom() -> None:
        raise RuntimeError("boom")

    return app


def test_the_bracket_opens_and_closes_for_a_normal_request() -> None:
    spy = SpyObservability()

    with TestClient(_app(spy)) as client:
        assert client.get("/ok").status_code == 200

    assert (spy.entered, spy.exited) == (1, 1)


def test_a_transport_rejection_is_recorded_and_mapped() -> None:
    spy = SpyObservability()

    with TestClient(_app(spy)) as client:
        response = client.get("/reject")

    assert response.status_code == 422
    assert response.json() == {"detail": CORRUPT_DETAIL}
    assert spy.rejections == ["malformed"]
    assert (spy.entered, spy.exited) == (1, 1)


def test_an_unrelated_failure_propagates_without_recording() -> None:
    spy = SpyObservability()

    with TestClient(_app(spy)) as client, pytest.raises(RuntimeError, match="boom"):
        client.get("/boom")

    assert spy.rejections == []
    assert (spy.entered, spy.exited) == (1, 1)
