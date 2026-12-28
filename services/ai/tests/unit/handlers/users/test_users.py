from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api.router import api_router
from app.handlers.middlewares.auth import APIKeyMiddleware
from app.handlers.middlewares.telemetry import RequestTelemetryMiddleware
from app.models.users.users import InteractionKind, RecommendMode
from app.platform.observability.null import NullObservability
from app.platform.postgres.errors import PostgresError
from app.platform.vector.errors import PostNotIndexedError, VectorStoreError
from app.services.feed.inputs import FeedPage
from app.services.interaction_events.inputs import InteractionOutcome

_KEY = "unit-test-key-000001"
_HEADERS = {"x-api-key": _KEY, "Idempotency-Key": "evt-1"}
_PATH = "/api/v1/ai/users/user-1/interactions"


class _StubService:
    def __init__(self) -> None:
        self.calls: list[tuple[str, str, str, InteractionKind]] = []
        self.outcome = InteractionOutcome.RECORDED
        self.error: Exception | None = None

    def record_interaction(
        self, event_id: str, user_id: str, post_id: str, kind: InteractionKind
    ) -> InteractionOutcome:
        self.calls.append((event_id, user_id, post_id, kind))
        if self.error is not None:
            raise self.error
        return self.outcome

    def cleanup(self, batch_limit: int, retention_days: int) -> int:
        return 0


class _StubFeedService:
    def __init__(self) -> None:
        self.calls: list[tuple[str, RecommendMode, str | None, int]] = []
        self.page = FeedPage(
            post_ids=["post-1"],
            reasons={"post-1": "Because you engage with rust posts"},
            next_cursor="cursor-1",
            total=3,
        )
        self.error: Exception | None = None

    def recommend(
        self,
        user_id: str,
        mode: RecommendMode,
        cursor: str | None,
        limit: int,
    ) -> FeedPage:
        self.calls.append((user_id, mode, cursor, limit))
        if self.error is not None:
            raise self.error
        return self.page


def _app(service: _StubService, feed: _StubFeedService | None = None) -> FastAPI:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.add_middleware(APIKeyMiddleware)
    app.include_router(api_router)
    app.state.settings = SimpleNamespace(api_key=_KEY)
    app.state.observability = NullObservability()
    app.state.interaction_events = service
    app.state.feed = feed if feed is not None else _StubFeedService()
    return app


def test_record_interaction_forwards_the_request() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        response = client.post(
            _PATH, json={"post_id": "post-1", "kind": "like"}, headers=_HEADERS
        )

    assert response.status_code == 200
    assert response.json() == {}
    assert service.calls == [("evt-1", "user-1", "post-1", InteractionKind.LIKE)]


def test_record_interaction_strips_the_ids() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        response = client.post(
            "/api/v1/ai/users/%20user-1%20/interactions",
            json={"post_id": " post-1 ", "kind": "view"},
            headers=_HEADERS,
        )

    assert response.status_code == 200
    assert service.calls == [("evt-1", "user-1", "post-1", InteractionKind.VIEW)]


def test_record_interaction_requires_the_idempotency_key() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        missing = client.post(
            _PATH,
            json={"post_id": "post-1", "kind": "like"},
            headers={"x-api-key": _KEY},
        )
        blank = client.post(
            _PATH,
            json={"post_id": "post-1", "kind": "like"},
            headers={"x-api-key": _KEY, "Idempotency-Key": "   "},
        )

    assert missing.status_code == 422
    assert missing.json() == {"detail": "Idempotency-Key header is required"}
    assert blank.status_code == 422
    assert service.calls == []


def test_record_interaction_rejects_an_overlong_idempotency_key() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        response = client.post(
            _PATH,
            json={"post_id": "post-1", "kind": "like"},
            headers={"x-api-key": _KEY, "Idempotency-Key": "x" * 256},
        )

    assert response.status_code == 422
    assert response.json() == {"detail": "Idempotency-Key header is too long"}
    assert service.calls == []


def test_record_interaction_rejects_blank_ids() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        blank_user = client.post(
            "/api/v1/ai/users/%20%20/interactions",
            json={"post_id": "post-1", "kind": "like"},
            headers=_HEADERS,
        )
        blank_post = client.post(
            _PATH, json={"post_id": "  ", "kind": "like"}, headers=_HEADERS
        )

    assert blank_user.status_code == 422
    assert blank_user.json() == {"detail": "user_id must not be empty"}
    assert blank_post.status_code == 422
    assert blank_post.json() == {"detail": "post_id must not be empty"}
    assert service.calls == []


def test_record_interaction_returns_ok_for_a_duplicate() -> None:
    service = _StubService()
    service.outcome = InteractionOutcome.DUPLICATE
    with TestClient(_app(service)) as client:
        response = client.post(
            _PATH, json={"post_id": "post-1", "kind": "like"}, headers=_HEADERS
        )

    assert response.status_code == 200
    assert response.json() == {}


def test_record_interaction_reports_an_in_progress_recording() -> None:
    service = _StubService()
    service.outcome = InteractionOutcome.IN_PROGRESS
    with TestClient(_app(service)) as client:
        response = client.post(
            _PATH, json={"post_id": "post-1", "kind": "like"}, headers=_HEADERS
        )

    assert response.status_code == 409
    assert response.json() == {"detail": "interaction recording already in progress"}


def test_record_interaction_maps_service_errors() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        service.error = ValueError(
            "event_id already used for a different user, post or kind"
        )
        invalid = client.post(
            _PATH, json={"post_id": "post-1", "kind": "like"}, headers=_HEADERS
        )

        service.error = PostgresError("boom")
        store = client.post(
            _PATH, json={"post_id": "post-1", "kind": "like"}, headers=_HEADERS
        )

    assert invalid.status_code == 422
    assert invalid.json() == {
        "detail": "event_id already used for a different user, post or kind"
    }
    assert store.status_code == 503
    assert store.json() == {"detail": "idempotency store unavailable"}


def test_record_interaction_maps_taste_store_errors() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        service.error = PostNotIndexedError("post 'post-1' is not indexed")
        not_indexed = client.post(
            _PATH, json={"post_id": "post-1", "kind": "like"}, headers=_HEADERS
        )

        service.error = VectorStoreError("boom")
        store = client.post(
            _PATH, json={"post_id": "post-1", "kind": "like"}, headers=_HEADERS
        )

    assert not_indexed.status_code == 409
    assert not_indexed.json() == {"detail": "post not indexed yet"}
    assert store.status_code == 503
    assert store.json() == {"detail": "vector store unavailable"}


def test_record_interaction_requires_the_api_key() -> None:
    service = _StubService()
    with TestClient(_app(service)) as client:
        response = client.post(
            _PATH,
            json={"post_id": "post-1", "kind": "like"},
            headers={"Idempotency-Key": "evt-1"},
        )

    assert response.status_code == 401
    assert service.calls == []


def test_recommend_feed_forwards_to_the_service() -> None:
    feed = _StubFeedService()
    with TestClient(_app(_StubService(), feed)) as client:
        response = client.get(
            "/api/v1/ai/users/user-1/feed?mode=fresh&limit=2&cursor=abc",
            headers=_HEADERS,
        )

    assert response.status_code == 200
    assert response.json() == {
        "post_ids": ["post-1"],
        "reasons": {"post-1": "Because you engage with rust posts"},
        "next_cursor": "cursor-1",
        "total": 3,
    }
    assert feed.calls == [("user-1", RecommendMode.FRESH, "abc", 2)]


def test_recommend_feed_rejects_a_blank_user_id() -> None:
    feed = _StubFeedService()
    with TestClient(_app(_StubService(), feed)) as client:
        response = client.get("/api/v1/ai/users/%20%20/feed", headers=_HEADERS)

    assert response.status_code == 422
    assert response.json() == {"detail": "user_id must not be empty"}
    assert feed.calls == []


def test_recommend_feed_maps_service_errors() -> None:
    feed = _StubFeedService()
    with TestClient(_app(_StubService(), feed)) as client:
        feed.error = ValueError("invalid feed cursor")
        invalid = client.get("/api/v1/ai/users/user-1/feed", headers=_HEADERS)

        feed.error = PostgresError("boom")
        profile_store = client.get("/api/v1/ai/users/user-1/feed", headers=_HEADERS)

        feed.error = VectorStoreError("boom")
        vector_store = client.get("/api/v1/ai/users/user-1/feed", headers=_HEADERS)

    assert invalid.status_code == 422
    assert invalid.json() == {"detail": "invalid feed cursor"}
    assert profile_store.status_code == 503
    assert profile_store.json() == {"detail": "profile store unavailable"}
    assert vector_store.status_code == 503
    assert vector_store.json() == {"detail": "vector store unavailable"}
