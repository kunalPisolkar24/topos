import json
from collections.abc import Iterator, Sequence
from datetime import datetime
from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api.router import api_router
from app.handlers.middlewares.auth import APIKeyMiddleware
from app.handlers.middlewares.telemetry import RequestTelemetryMiddleware
from app.models.feed.feed import FeedCursor
from app.models.feed.methods import decode_feed_cursor, encode_feed_cursor
from app.models.users.users import InteractionKind, RecommendMode
from app.platform.embedding.errors import EmbeddingError
from app.platform.llm.interfaces import ToolReply, ToolSpec, TurnMessage
from app.platform.llm.prompts import (
    POST_PROMPT,
    REWRITE_QUERY_PROMPT,
    SUMMARY_PROMPT,
    TAGS_PROMPT,
)
from app.platform.observability.null import NullObservability
from app.platform.vector.errors import VectorStoreError
from app.platform.vector.inputs import (
    ChunkHit,
    FeedCandidate,
    IndexedPostVector,
    PostIndexInput,
)
from app.services.chat.inputs import ChatDependencies
from app.services.chat.service import ChatServiceImpl
from app.services.feed.inputs import FeedPage
from app.services.interaction_events.inputs import InteractionOutcome
from app.services.post_index_events.inputs import PostIndexOutcome

_KEY = "unit-test-key-000001"
_HEADERS = {"x-api-key": _KEY}
_INDEX_HEADERS = {**_HEADERS, "Idempotency-Key": "evt-1"}

_POST_BODY = "<p>intro</p><h2>One</h2><p>first</p><h2>Two</h2><p>second</p>"


class StubLLM:
    def __init__(self) -> None:
        self._replies = {
            REWRITE_QUERY_PROMPT: "what is rust",
            SUMMARY_PROMPT: "stub summary",
            TAGS_PROMPT: '["rust", "python"]',
            POST_PROMPT: json.dumps(
                {
                    "title": "stub title",
                    "body": _POST_BODY,
                    "summary": "stub post summary",
                    "tags": ["rust", "python"],
                }
            ),
        }

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str:
        return self._replies[system]

    def stream(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Iterator[str]:
        yield "stub answer "
        yield "[1]"

    def tool_turn(
        self,
        system: str,
        messages: Sequence[TurnMessage],
        tools: Sequence[ToolSpec],
        *,
        max_tokens: int,
        temperature: float,
    ) -> ToolReply:
        return ToolReply(text="enough")


class StubPostIndex:
    def __init__(self) -> None:
        self.indexed: list[PostIndexInput] = []
        self.deleted: list[str] = []
        self.searches: list[tuple[str, int, int]] = []
        self.search_results: list[str] = []
        self.related_calls: list[str] = []
        self.related_results: list[str] = []
        self.fail_embedding = False
        self.fail_store = False

    def ping(self) -> None:
        pass

    def ensure_collection(self) -> None:
        pass

    def index_post(self, post: PostIndexInput) -> None:
        if self.fail_embedding:
            raise EmbeddingError("stub embedding failure")
        if self.fail_store:
            raise VectorStoreError("stub store failure")
        self.indexed.append(post)

    def delete_post(self, post_id: str) -> None:
        if self.fail_store:
            raise VectorStoreError("stub store failure")
        self.deleted.append(post_id)

    def search(self, query: str, *, offset: int, limit: int) -> list[str]:
        if self.fail_embedding:
            raise EmbeddingError("stub embedding failure")
        if self.fail_store:
            raise VectorStoreError("stub store failure")
        self.searches.append((query, offset, limit))
        return self.search_results[offset : offset + limit]

    def related(self, post_id: str) -> list[str]:
        if self.fail_store:
            raise VectorStoreError("stub store failure")
        self.related_calls.append(post_id)
        return self.related_results

    def get_post_vector(self, post_id: str) -> IndexedPostVector | None:
        return None

    def search_chunks(self, query: str, *, limit: int) -> list[ChunkHit]:
        if self.fail_store:
            raise VectorStoreError("stub store failure")
        return [
            ChunkHit(
                post_id="post-1",
                title="Rust",
                heading="",
                text="Rust is a language.",
                chunk_index=0,
            ),
            ChunkHit(
                post_id="post-2",
                title="Cargo",
                heading="",
                text="Cargo builds projects.",
                chunk_index=0,
            ),
            ChunkHit(
                post_id="post-3",
                title="Borrowing",
                heading="",
                text="Ownership matters.",
                chunk_index=0,
            ),
        ]

    def get_post_chunks(self, post_id: str) -> list[ChunkHit]:
        return []

    def feed_candidates(
        self,
        dense: Sequence[float],
        *,
        exclude_post_ids: Sequence[str],
        created_after: datetime,
        limit: int,
    ) -> list[FeedCandidate]:
        return []

    def close(self) -> None:
        pass


class StubPostIndexEventService:
    def __init__(self, post_index: StubPostIndex) -> None:
        self._post_index = post_index
        self.index_events: list[str] = []
        self.delete_events: list[str] = []
        self.cleanup_calls: list[tuple[int, int]] = []
        self.cleanup_result = 0

    def index_post(self, event_id: str, post: PostIndexInput) -> PostIndexOutcome:
        self.index_events.append(event_id)
        self._post_index.index_post(post)
        return PostIndexOutcome.INDEXED

    def delete_post(self, event_id: str, post_id: str) -> PostIndexOutcome:
        self.delete_events.append(event_id)
        self._post_index.delete_post(post_id)
        return PostIndexOutcome.INDEXED

    def cleanup(self, batch_limit: int, retention_days: int) -> int:
        self.cleanup_calls.append((batch_limit, retention_days))
        return self.cleanup_result


class StubFeedService:
    def __init__(self) -> None:
        self.ranked = [
            ("post-1", 0.9),
            ("post-2", 0.7),
            ("post-3", 0.5),
            ("post-4", 0.3),
        ]
        self.calls: list[tuple[str, RecommendMode, str | None, int]] = []

    def recommend(
        self,
        user_id: str,
        mode: RecommendMode,
        cursor: str | None,
        limit: int,
    ) -> FeedPage:
        self.calls.append((user_id, mode, cursor, limit))
        anchor = decode_feed_cursor(cursor) if cursor is not None else None
        if anchor is not None and anchor.mode is not mode:
            raise ValueError("feed cursor mode does not match mode")
        remaining = [
            (post_id, score)
            for post_id, score in self.ranked
            if anchor is None
            or score < anchor.score
            or (score == anchor.score and post_id > anchor.post_id)
        ]
        page = remaining[:limit]
        next_cursor = None
        if len(remaining) > limit:
            last_id, last_score = page[-1]
            next_cursor = encode_feed_cursor(
                FeedCursor(score=last_score, post_id=last_id, mode=mode)
            )
        reasons = (
            {"post-1": "Because you engage with rust posts"}
            if any(post_id == "post-1" for post_id, _ in page)
            else {}
        )
        return FeedPage(
            post_ids=[post_id for post_id, _ in page],
            reasons=reasons,
            next_cursor=next_cursor,
            total=len(remaining),
        )


class StubInteractionEventService:
    def __init__(self) -> None:
        self.recorded: list[tuple[str, str, str, InteractionKind]] = []

    def record_interaction(
        self, event_id: str, user_id: str, post_id: str, kind: InteractionKind
    ) -> InteractionOutcome:
        self.recorded.append((event_id, user_id, post_id, kind))
        return InteractionOutcome.RECORDED

    def cleanup(self, batch_limit: int, retention_days: int) -> int:
        return 0


def _app() -> FastAPI:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.add_middleware(APIKeyMiddleware)
    app.include_router(api_router)
    app.state.settings = SimpleNamespace(api_key=_KEY)
    app.state.observability = NullObservability()
    llm = StubLLM()
    app.state.llm = llm
    post_index = StubPostIndex()
    app.state.post_index = post_index
    app.state.chat = ChatServiceImpl(
        ChatDependencies(
            llm=llm,
            post_index=post_index,
            reranker=None,
            top_k_default=5,
            max_history_turns=10,
            max_history_chars=12000,
            max_context_chars=12000,
            judge_enabled=True,
        )
    )
    app.state.post_index_events = StubPostIndexEventService(post_index)
    app.state.interaction_events = StubInteractionEventService()
    app.state.feed = StubFeedService()
    return app


def test_ai_paths_reject_missing_and_wrong_keys() -> None:
    with TestClient(_app()) as client:
        missing = client.post("/api/v1/ai/summary", json={"text": "hello"})
        wrong = client.post(
            "/api/v1/ai/summary",
            json={"text": "hello"},
            headers={"x-api-key": "wrong-key-000000000"},
        )
        assert missing.status_code == 401
        assert wrong.status_code == 401


def test_summary_and_tags_return_model_content() -> None:
    with TestClient(_app()) as client:
        summary = client.post(
            "/api/v1/ai/summary", json={"text": "hello world"}, headers=_HEADERS
        )
        tags = client.post(
            "/api/v1/ai/tags",
            json={"title": "a title", "body": "a body"},
            headers=_HEADERS,
        )

    assert summary.status_code == 200
    assert summary.json() == {"summary": "stub summary"}
    assert tags.status_code == 200
    assert tags.json() == {"tags": ["rust", "python"]}


def test_generate_post_returns_model_content() -> None:
    with TestClient(_app()) as client:
        response = client.post(
            "/api/v1/ai/posts/generate",
            json={"prompt": "write about rust", "tone": "technical", "length": "quick"},
            headers=_HEADERS,
        )

    assert response.status_code == 200
    assert response.json() == {
        "title": "stub title",
        "body": _POST_BODY,
        "summary": "stub post summary",
        "tags": ["rust", "python"],
    }


def test_joint_validation_rejects_missing_and_invalid_fields() -> None:
    with TestClient(_app()) as client:
        empty_summary = client.post("/api/v1/ai/summary", json={}, headers=_HEADERS)
        bad_tone = client.post(
            "/api/v1/ai/posts/generate",
            json={"prompt": "p", "tone": "loud"},
            headers=_HEADERS,
        )
        bad_kind = client.post(
            "/api/v1/ai/users/user-1/interactions",
            json={"post_id": "post-1", "kind": "love"},
            headers=_HEADERS,
        )
        bad_limit = client.post(
            "/api/v1/ai/search",
            json={"query": "rust", "limit": 0},
            headers=_HEADERS,
        )
        bad_mode = client.get(
            "/api/v1/ai/users/user-1/feed?mode=wild", headers=_HEADERS
        )

    assert empty_summary.status_code == 422
    assert bad_tone.status_code == 422
    assert bad_kind.status_code == 422
    assert bad_limit.status_code == 422
    assert bad_mode.status_code == 422


def test_post_index_search_and_related_use_the_store() -> None:
    app = _app()
    stub: StubPostIndex = app.state.post_index
    events: StubPostIndexEventService = app.state.post_index_events
    stub.search_results = ["post-1", "post-2", "post-3"]
    stub.related_results = ["post-2", "post-3"]
    with TestClient(app) as client:
        indexed = client.put(
            "/api/v1/ai/posts/post-1",
            json={
                "title": "a title",
                "body": "a body",
                "summary": "a summary",
                "tags": ["rust", " rust ", ""],
                "created_at": "2026-01-01T00:00:00Z",
            },
            headers=_INDEX_HEADERS,
        )
        search = client.post(
            "/api/v1/ai/search",
            json={"query": "rust", "offset": 1, "limit": 2},
            headers=_HEADERS,
        )
        related = client.get("/api/v1/ai/posts/post-1/related", headers=_HEADERS)
        deleted = client.delete(
            "/api/v1/ai/posts/post-1",
            headers={**_HEADERS, "Idempotency-Key": "evt-2"},
        )

    assert indexed.status_code == 200
    assert indexed.json() == {}
    assert events.index_events == ["evt-1"]
    assert search.status_code == 200
    assert search.json() == {"post_ids": ["post-2", "post-3"], "total": 2}
    assert stub.searches == [("rust", 1, 2)]
    assert related.status_code == 200
    assert related.json() == {"post_ids": ["post-2", "post-3"], "total": 2}
    assert stub.related_calls == ["post-1"]
    assert deleted.status_code == 204
    assert deleted.content == b""
    assert events.delete_events == ["evt-2"]
    assert len(stub.indexed) == 1
    assert stub.indexed[0].post_id == "post-1"
    assert stub.indexed[0].title == "a title"
    assert stub.indexed[0].tags == ("rust",)
    assert stub.deleted == ["post-1"]


def test_post_index_maps_failures_and_blank_title() -> None:
    app = _app()
    stub: StubPostIndex = app.state.post_index
    with TestClient(app) as client:
        blank = client.put(
            "/api/v1/ai/posts/post-1",
            json={"title": "   ", "body": "a body"},
            headers=_INDEX_HEADERS,
        )
        stub.fail_embedding = True
        embedding = client.put(
            "/api/v1/ai/posts/post-1",
            json={"title": "a title", "body": "a body"},
            headers=_INDEX_HEADERS,
        )
        embedding_search = client.post(
            "/api/v1/ai/search", json={"query": "rust"}, headers=_HEADERS
        )
        stub.fail_embedding = False
        stub.fail_store = True
        store_put = client.put(
            "/api/v1/ai/posts/post-1",
            json={"title": "a title", "body": "a body"},
            headers=_INDEX_HEADERS,
        )
        store_delete = client.delete("/api/v1/ai/posts/post-1", headers=_INDEX_HEADERS)
        store_search = client.post(
            "/api/v1/ai/search", json={"query": "rust"}, headers=_HEADERS
        )
        store_related = client.get("/api/v1/ai/posts/post-1/related", headers=_HEADERS)

    assert blank.status_code == 422
    assert embedding.status_code == 502
    assert embedding_search.status_code == 502
    assert store_put.status_code == 503
    assert store_delete.status_code == 503
    assert store_search.status_code == 503
    assert store_related.status_code == 503


def test_interaction_records_through_the_service() -> None:
    with TestClient(_app()) as client:
        response = client.post(
            "/api/v1/ai/users/user-1/interactions",
            json={"post_id": "post-1", "kind": "save"},
            headers=_INDEX_HEADERS,
        )

    assert response.status_code == 200
    assert response.json() == {}


def test_feed_cursor_walks_pages_and_ends() -> None:
    with TestClient(_app()) as client:
        first = client.get("/api/v1/ai/users/user-1/feed?limit=2", headers=_HEADERS)
        cursor = first.json()["next_cursor"]
        second = client.get(
            f"/api/v1/ai/users/user-1/feed?limit=2&cursor={cursor}", headers=_HEADERS
        )
        bogus = client.get(
            "/api/v1/ai/users/user-1/feed?limit=2&cursor=bogus", headers=_HEADERS
        )
        explorer = client.get(
            "/api/v1/ai/users/user-1/feed?mode=explorer&limit=2", headers=_HEADERS
        )

    first_body = first.json()
    second_body = second.json()
    assert first.status_code == 200
    assert first_body["post_ids"] == ["post-1", "post-2"]
    assert first_body["total"] == 4
    assert first_body["reasons"] == {"post-1": "Because you engage with rust posts"}
    assert cursor is not None
    assert set(first_body["post_ids"]).isdisjoint(second_body["post_ids"])
    assert second_body["next_cursor"] is None
    assert bogus.status_code == 422
    assert bogus.json() == {"detail": "invalid feed cursor"}
    assert explorer.status_code == 200
    assert explorer.json()["post_ids"] == ["post-1", "post-2"]


def test_chat_direct_answer_returns_content_and_citations() -> None:
    with TestClient(_app()) as client:
        response = client.post(
            "/api/v1/ai/chat",
            json={
                "query": "what is rust?",
                "history": [{"role": "user", "content": "hi"}],
            },
            headers=_HEADERS,
        )

    assert response.status_code == 200
    assert response.json() == {
        "content": "stub answer [1]",
        "cited_post_ids": ["post-1"],
    }


def test_chat_streams_answers_as_sse() -> None:
    with TestClient(_app()) as client:
        response = client.post(
            "/api/v1/ai/chat/stream",
            json={
                "query": "what is rust?",
                "history": [{"role": "user", "content": "hi"}],
            },
            headers=_HEADERS,
        )

    assert response.status_code == 200
    assert response.headers["content-type"].startswith("text/event-stream")
    frames = [
        json.loads(line.removeprefix("data: "))
        for line in response.text.splitlines()
        if line.startswith("data: ")
    ]
    assert "".join(frame["delta"] for frame in frames) == "stub answer [1]"
    assert frames[-1]["done"] is True
    assert frames[-1]["cited_post_ids"] == ["post-1"]
    assert all(frame["error"] == "" for frame in frames)
