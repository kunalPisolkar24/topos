import json
from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api import api_router
from app.handlers.middlewares import APIKeyMiddleware, RequestTelemetryMiddleware
from app.platform.llm.prompts import POST_PROMPT, SUMMARY_PROMPT, TAGS_PROMPT
from app.platform.observability import NullObservability

_KEY = "unit-test-key-000001"
_HEADERS = {"x-api-key": _KEY}

_POST_BODY = "<p>intro</p><h2>One</h2><p>first</p><h2>Two</h2><p>second</p>"


class StubLLM:
    def __init__(self) -> None:
        self._replies = {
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


def _app() -> FastAPI:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.add_middleware(APIKeyMiddleware)
    app.include_router(api_router)
    app.state.settings = SimpleNamespace(api_key=_KEY)
    app.state.observability = NullObservability()
    app.state.llm = StubLLM()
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


def test_post_index_search_and_related_return_dummy_content() -> None:
    with TestClient(_app()) as client:
        indexed = client.put(
            "/api/v1/ai/posts/post-1",
            json={
                "title": "a title",
                "body": "a body",
                "summary": "a summary",
                "tags": ["rust"],
                "created_at": "2026-01-01T00:00:00Z",
            },
            headers=_HEADERS,
        )
        search = client.post(
            "/api/v1/ai/search", json={"query": "rust"}, headers=_HEADERS
        )
        related = client.get("/api/v1/ai/posts/post-1/related", headers=_HEADERS)
        deleted = client.delete("/api/v1/ai/posts/post-1", headers=_HEADERS)

    assert indexed.status_code == 200
    assert indexed.json() == {}
    assert search.status_code == 200
    assert search.json() == {"post_ids": ["dummy-post-1", "dummy-post-2"], "total": 2}
    assert related.status_code == 200
    assert related.json()["total"] == 3
    assert len(related.json()["post_ids"]) == 3
    assert deleted.status_code == 204
    assert deleted.content == b""


def test_interaction_records_a_dummy_noop() -> None:
    with TestClient(_app()) as client:
        response = client.post(
            "/api/v1/ai/users/user-1/interactions",
            json={"post_id": "post-1", "kind": "save"},
            headers=_HEADERS,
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

    first_body = first.json()
    second_body = second.json()
    assert first.status_code == 200
    assert cursor is not None
    assert set(first_body["post_ids"]).isdisjoint(second_body["post_ids"])
    assert second_body["next_cursor"] is None
    assert all(isinstance(tag, str) for tag in first_body["reasons"].values())
    assert bogus.json()["post_ids"] == first_body["post_ids"]


def test_chat_streams_dummy_chunks_as_sse() -> None:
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
    assert response.headers["content-type"].startswith("text/event-stream")
    frames = [
        json.loads(line.removeprefix("data: "))
        for line in response.text.splitlines()
        if line.startswith("data: ")
    ]
    assert frames[-1]["done"] is True
    assert all(frame["error"] == "" for frame in frames)
