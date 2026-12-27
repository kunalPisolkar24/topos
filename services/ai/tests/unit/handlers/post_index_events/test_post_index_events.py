from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api.router import api_router
from app.handlers.middlewares.auth import APIKeyMiddleware
from app.handlers.middlewares.telemetry import RequestTelemetryMiddleware
from app.platform.observability.null import NullObservability
from app.platform.postgres.errors import PostgresError
from app.platform.vector.inputs import PostIndexInput
from app.services.post_index_events.inputs import PostIndexOutcome

_KEY = "unit-test-key-000001"
_HEADERS = {"x-api-key": _KEY}
_PATH = "/api/v1/ai/post-index-events/cleanup"


class _StubService:
    def __init__(self) -> None:
        self.calls: list[tuple[int, int]] = []
        self.result = 5
        self.error: Exception | None = None

    def index_post(self, event_id: str, post: PostIndexInput) -> PostIndexOutcome:
        return PostIndexOutcome.INDEXED

    def delete_post(self, event_id: str, post_id: str) -> PostIndexOutcome:
        return PostIndexOutcome.INDEXED

    def cleanup(self, batch_limit: int, retention_days: int) -> int:
        self.calls.append((batch_limit, retention_days))
        if self.error is not None:
            raise self.error
        return self.result


def _app(service: _StubService) -> FastAPI:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.add_middleware(APIKeyMiddleware)
    app.include_router(api_router)
    app.state.settings = SimpleNamespace(api_key=_KEY)
    app.state.observability = NullObservability()
    app.state.post_index_events = service
    return app


def test_cleanup_defaults_to_a_thousand_rows_and_thirty_days() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        response = client.post(_PATH, json={}, headers=_HEADERS)

    assert response.status_code == 200
    assert response.json() == {"deleted": 5}
    assert service.calls == [(1000, 30)]


def test_cleanup_forwards_the_request_values() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        response = client.post(
            _PATH,
            json={"batch_limit": 10, "retention_days": 7},
            headers=_HEADERS,
        )

    assert response.status_code == 200
    assert response.json() == {"deleted": 5}
    assert service.calls == [(10, 7)]


def test_cleanup_rejects_out_of_range_values() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        batch = client.post(_PATH, json={"batch_limit": 0}, headers=_HEADERS)
        retention = client.post(_PATH, json={"retention_days": 366}, headers=_HEADERS)

    assert batch.status_code == 422
    assert retention.status_code == 422
    assert service.calls == []


def test_cleanup_maps_service_errors() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        service.error = ValueError("batch_limit must be between 1 and 10000")
        invalid = client.post(_PATH, json={}, headers=_HEADERS)

        service.error = PostgresError("boom")
        store = client.post(_PATH, json={}, headers=_HEADERS)

    assert invalid.status_code == 422
    assert invalid.json() == {"detail": "batch_limit must be between 1 and 10000"}
    assert store.status_code == 503
    assert store.json() == {"detail": "idempotency store unavailable"}


def test_cleanup_requires_the_api_key() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        response = client.post(_PATH, json={})

    assert response.status_code == 401
    assert service.calls == []
