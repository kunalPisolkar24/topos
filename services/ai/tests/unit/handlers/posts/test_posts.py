from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api.router import api_router
from app.handlers.middlewares.auth import APIKeyMiddleware
from app.handlers.middlewares.telemetry import RequestTelemetryMiddleware
from app.platform.embedding.errors import EmbeddingError
from app.platform.observability.null import NullObservability
from app.platform.postgres.errors import PostgresError
from app.platform.vector.errors import VectorStoreError
from app.platform.vector.inputs import PostIndexInput
from app.services.post_index_events.inputs import PostIndexOutcome

_KEY = "unit-test-key-000001"
_BODY = {"title": "a title", "body": "a body"}


def _headers(event_id: str = "evt-1") -> dict[str, str]:
    return {"x-api-key": _KEY, "Idempotency-Key": event_id}


class _StubService:
    def __init__(self) -> None:
        self.index_outcome = PostIndexOutcome.INDEXED
        self.delete_outcome = PostIndexOutcome.INDEXED
        self.error: Exception | None = None
        self.index_calls: list[tuple[str, PostIndexInput]] = []
        self.delete_calls: list[tuple[str, str]] = []

    def index_post(self, event_id: str, post: PostIndexInput) -> PostIndexOutcome:
        self.index_calls.append((event_id, post))
        if self.error is not None:
            raise self.error
        return self.index_outcome

    def delete_post(self, event_id: str, post_id: str) -> PostIndexOutcome:
        self.delete_calls.append((event_id, post_id))
        if self.error is not None:
            raise self.error
        return self.delete_outcome

    def cleanup(self, batch_limit: int, retention_days: int) -> int:
        return 0


def _app(service: _StubService) -> FastAPI:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.add_middleware(APIKeyMiddleware)
    app.include_router(api_router)
    app.state.settings = SimpleNamespace(api_key=_KEY)
    app.state.observability = NullObservability()
    app.state.post_index_events = service
    return app


def test_put_requires_the_idempotency_key() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        missing = client.put(
            "/api/v1/ai/posts/post-1", json=_BODY, headers={"x-api-key": _KEY}
        )
        blank = client.put(
            "/api/v1/ai/posts/post-1", json=_BODY, headers=_headers("   ")
        )

    assert missing.status_code == 422
    assert missing.json() == {"detail": "Idempotency-Key header is required"}
    assert blank.status_code == 422
    assert service.index_calls == []


def test_put_passes_the_event_id_to_the_service() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        response = client.put(
            "/api/v1/ai/posts/post-1", json=_BODY, headers=_headers("evt-9")
        )

    assert response.status_code == 200
    assert response.json() == {}
    assert len(service.index_calls) == 1
    event_id, post = service.index_calls[0]
    assert event_id == "evt-9"
    assert post.post_id == "post-1"
    assert post.title == "a title"


def test_put_maps_in_progress_to_409_and_duplicate_to_200() -> None:
    service = _StubService()
    service.index_outcome = PostIndexOutcome.IN_PROGRESS
    with TestClient(_app(service)) as client:
        conflict = client.put("/api/v1/ai/posts/post-1", json=_BODY, headers=_headers())
        service.index_outcome = PostIndexOutcome.DUPLICATE
        duplicate = client.put(
            "/api/v1/ai/posts/post-1", json=_BODY, headers=_headers()
        )

    assert conflict.status_code == 409
    assert conflict.json() == {"detail": "post indexing already in progress"}
    assert duplicate.status_code == 200
    assert duplicate.json() == {}


def test_put_maps_service_errors() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        service.error = ValueError(
            "event_id already used for a different post or operation"
        )
        conflict = client.put("/api/v1/ai/posts/post-1", json=_BODY, headers=_headers())

        service.error = EmbeddingError("boom")
        embedding = client.put(
            "/api/v1/ai/posts/post-1", json=_BODY, headers=_headers()
        )

        service.error = VectorStoreError("boom")
        store = client.put("/api/v1/ai/posts/post-1", json=_BODY, headers=_headers())

        service.error = PostgresError("boom")
        idempotency = client.put(
            "/api/v1/ai/posts/post-1", json=_BODY, headers=_headers()
        )

    assert conflict.status_code == 422
    assert "different post" in conflict.json()["detail"]
    assert embedding.status_code == 502
    assert embedding.json() == {"detail": "embedding failed"}
    assert store.status_code == 503
    assert store.json() == {"detail": "vector store unavailable"}
    assert idempotency.status_code == 503
    assert idempotency.json() == {"detail": "idempotency store unavailable"}


def test_delete_requires_the_key_and_maps_in_progress() -> None:
    service = _StubService()
    service.delete_outcome = PostIndexOutcome.IN_PROGRESS
    with TestClient(_app(service)) as client:
        missing = client.delete("/api/v1/ai/posts/post-1", headers={"x-api-key": _KEY})
        conflict = client.delete("/api/v1/ai/posts/post-1", headers=_headers("evt-2"))

    assert missing.status_code == 422
    assert missing.json() == {"detail": "Idempotency-Key header is required"}
    assert conflict.status_code == 409
    assert conflict.json() == {"detail": "post indexing already in progress"}
    assert service.delete_calls == [("evt-2", "post-1")]


def test_delete_maps_duplicate_to_204_and_errors() -> None:
    service = _StubService()
    service.delete_outcome = PostIndexOutcome.DUPLICATE
    with TestClient(_app(service)) as client:
        duplicate = client.delete("/api/v1/ai/posts/post-1", headers=_headers("evt-2"))

        service.error = PostgresError("boom")
        idempotency = client.delete(
            "/api/v1/ai/posts/post-1", headers=_headers("evt-2")
        )

        service.error = ValueError(
            "event_id already used for a different post or operation"
        )
        conflict = client.delete("/api/v1/ai/posts/post-1", headers=_headers("evt-2"))

    assert duplicate.status_code == 204
    assert duplicate.content == b""
    assert idempotency.status_code == 503
    assert idempotency.json() == {"detail": "idempotency store unavailable"}
    assert conflict.status_code == 422
