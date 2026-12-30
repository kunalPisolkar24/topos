import json
from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api.router import api_router
from app.handlers.middlewares.auth import APIKeyMiddleware
from app.handlers.middlewares.telemetry import RequestTelemetryMiddleware
from app.platform.llm.errors import (
    ContentFilteredError,
    LLMOutputError,
    LLMTimeoutError,
    LLMUnavailableError,
)
from app.platform.observability.null import NullObservability

_KEY = "unit-test-key-000001"
_HEADERS = {"x-api-key": _KEY}
_QUICK_BODY = "<p>intro</p><h2>One</h2><p>first</p><h2>Two</h2><p>second</p>"


class ScriptedLLM:
    def __init__(self, script: list[object]) -> None:
        self._script = list(script)
        self.calls: list[tuple[str, str]] = []

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str:
        self.calls.append((system, user))
        reply = self._script.pop(0)
        if isinstance(reply, BaseException):
            raise reply
        assert isinstance(reply, str)
        return reply


def _app(
    script: list[object], *, bedrock_timeout_seconds: float = 60.0
) -> tuple[FastAPI, ScriptedLLM]:
    llm = ScriptedLLM(script)
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.add_middleware(APIKeyMiddleware)
    app.include_router(api_router)
    app.state.settings = SimpleNamespace(
        api_key=_KEY, bedrock_timeout_seconds=bedrock_timeout_seconds
    )
    app.state.observability = NullObservability()
    app.state.llm = llm
    return app, llm


def _post_json(body: str = _QUICK_BODY, **overrides: object) -> str:
    payload: dict[str, object] = {
        "title": "rust basics",
        "body": body,
        "summary": "a summary",
        "tags": ["rust"],
    }
    payload.update(overrides)
    return json.dumps(payload)


def test_summary_sends_cleaned_text_and_strips_output() -> None:
    app, llm = _app(["  three sentences  "])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/summary",
            json={"text": "<p>Hello <strong>rust</strong></p><script>x()</script>"},
            headers=_HEADERS,
        )
    assert response.status_code == 200
    assert response.json() == {"summary": "three sentences"}
    assert llm.calls[0][1] == "Hello rust"


def test_summary_without_readable_text_is_422_without_a_call() -> None:
    app, llm = _app(["unused"])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/summary",
            json={"text": "<script>only script</script>"},
            headers=_HEADERS,
        )
    assert response.status_code == 422
    assert llm.calls == []


def test_summary_provider_errors_map_to_http() -> None:
    cases = [
        (LLMUnavailableError("down"), 503),
        (LLMTimeoutError("slow"), 504),
        (ContentFilteredError("no"), 422),
        (LLMOutputError("empty"), 502),
    ]
    for error, status in cases:
        app, _ = _app([error])
        with TestClient(app) as client:
            response = client.post(
                "/api/v1/ai/summary", json={"text": "hello"}, headers=_HEADERS
            )
        assert response.status_code == status, error


def test_summary_overlong_text_is_422() -> None:
    app, llm = _app(["unused"])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/summary",
            json={"text": "x" * 5001},
            headers=_HEADERS,
        )
    assert response.status_code == 422
    assert llm.calls == []


def test_tags_parse_fences_and_normalize() -> None:
    raw = json.dumps(
        {"tags": [" Rust ", "rust", "", 3, "python", "rust", "a", "b", "c", "d", "e"]}
    )
    app, _ = _app([f"```json\n{raw}\n```"])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/tags",
            json={"title": "t", "body": "<p>body text</p>"},
            headers=_HEADERS,
        )
    assert response.status_code == 200
    assert response.json() == {"tags": ["Rust", "python", "a", "b", "c", "d", "e"]}


def test_tags_repair_once_then_succeed() -> None:
    app, llm = _app(["not json", '["rust"]'])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/tags",
            json={"title": "t", "body": "body text"},
            headers=_HEADERS,
        )
    assert response.status_code == 200
    assert response.json() == {"tags": ["rust"]}
    assert len(llm.calls) == 2
    assert "previous answer was not a raw JSON array" in llm.calls[1][1]


def test_tags_unparseable_twice_is_502() -> None:
    app, llm = _app(["nope", "still nope"])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/tags",
            json={"title": "t", "body": "body text"},
            headers=_HEADERS,
        )
    assert response.status_code == 502
    assert len(llm.calls) == 2


def test_post_sanitizes_body() -> None:
    dirty = (
        "<p>intro</p><script>alert(1)</script><h2>One</h2><p>first</p>"
        '<h2>Two</h2><p>second <a href="javascript:alert(1)">link</a></p>'
    )
    app, _ = _app([_post_json(body=dirty)])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/posts/generate",
            json={"prompt": "rust", "length": "quick"},
            headers=_HEADERS,
        )
    assert response.status_code == 200
    body = response.json()["body"]
    assert "<script" not in body
    assert "javascript:" not in body
    assert "<h2>One</h2>" in body


def test_tags_deadline_skips_the_repair_attempt() -> None:
    app, llm = _app(["not json", '["rust"]'], bedrock_timeout_seconds=0.0)
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/tags",
            json={"title": "rust", "body": "hello rust world"},
            headers=_HEADERS,
        )
    assert response.status_code == 504
    assert len(llm.calls) == 1


def test_post_repairs_unparseable_output() -> None:
    app, llm = _app(["not json", _post_json()])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/posts/generate",
            json={"prompt": "rust", "length": "quick"},
            headers=_HEADERS,
        )
    assert response.status_code == 200
    assert response.json()["title"] == "rust basics"
    assert len(llm.calls) == 2


def test_post_structural_problems_return_best_effort_after_repair() -> None:
    thin = "<p>intro</p><h2>Only</h2><p>lonely</p>"
    app, llm = _app([_post_json(body=thin), _post_json(body=thin)])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/posts/generate",
            json={"prompt": "rust", "length": "quick"},
            headers=_HEADERS,
        )
    assert response.status_code == 200
    assert response.json()["body"] == thin
    assert len(llm.calls) == 2
    assert "previous answer had these problems" in llm.calls[1][1]


def test_post_deadline_returns_best_effort_without_repair() -> None:
    thin = "<p>intro</p><h2>Only</h2><p>lonely</p>"
    app, llm = _app([_post_json(body=thin)], bedrock_timeout_seconds=0.0)
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/posts/generate",
            json={"prompt": "rust", "length": "quick"},
            headers=_HEADERS,
        )
    assert response.status_code == 200
    assert response.json()["body"] == thin
    assert len(llm.calls) == 1


def test_post_deadline_without_a_candidate_is_504() -> None:
    app, llm = _app(["not json", _post_json()], bedrock_timeout_seconds=0.0)
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/posts/generate",
            json={"prompt": "rust", "length": "quick"},
            headers=_HEADERS,
        )
    assert response.status_code == 504
    assert len(llm.calls) == 1


def test_post_unparseable_twice_is_502() -> None:
    app, llm = _app(["nope", json.dumps({"title": "only title"})])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/posts/generate",
            json={"prompt": "rust", "length": "quick"},
            headers=_HEADERS,
        )
    assert response.status_code == 502
    assert len(llm.calls) == 2


def test_post_brief_reaches_the_user_prompt() -> None:
    app, llm = _app([_post_json()])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/posts/generate",
            json={
                "prompt": "rust",
                "audience": "beginner",
                "tone": "technical",
                "length": "quick",
                "structure": "tutorial",
                "keywords": "ownership, borrowing",
                "key_points": "explain the borrow checker",
            },
            headers=_HEADERS,
        )
    assert response.status_code == 200
    user_prompt = llm.calls[0][1]
    assert "written for beginners" in user_prompt
    assert "a tutorial:" in user_prompt
    assert "explain the borrow checker" in user_prompt
    assert "ownership, borrowing" in user_prompt


def test_post_provider_unavailable_is_503_without_repair() -> None:
    app, llm = _app([LLMUnavailableError("down"), _post_json()])
    with TestClient(app) as client:
        response = client.post(
            "/api/v1/ai/posts/generate",
            json={"prompt": "rust", "length": "quick"},
            headers=_HEADERS,
        )
    assert response.status_code == 503
    assert len(llm.calls) == 1
