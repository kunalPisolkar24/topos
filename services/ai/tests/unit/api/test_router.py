from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api.router import api_router
from app.handlers.middlewares.auth import APIKeyMiddleware
from app.handlers.middlewares.telemetry import RequestTelemetryMiddleware
from app.platform.observability.null import NullObservability


def _app() -> FastAPI:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.add_middleware(APIKeyMiddleware)
    app.include_router(api_router)
    app.state.settings = SimpleNamespace(api_key="unit-test-key-000001")
    app.state.observability = NullObservability()
    app.state.postgres = SimpleNamespace(ping=lambda: None)
    app.state.post_index = SimpleNamespace(ping=lambda: None)
    return app


def test_the_composed_router_publishes_only_the_versioned_paths() -> None:
    app = _app()
    with TestClient(app):
        assert sorted(app.openapi()["paths"]) == [
            "/api/v1/ai/chat",
            "/api/v1/ai/chat/stream",
            "/api/v1/ai/interaction-events/cleanup",
            "/api/v1/ai/post-index-events/cleanup",
            "/api/v1/ai/posts/generate",
            "/api/v1/ai/posts/{post_id}",
            "/api/v1/ai/posts/{post_id}/related",
            "/api/v1/ai/search",
            "/api/v1/ai/summary",
            "/api/v1/ai/tags",
            "/api/v1/ai/users/{user_id}/feed",
            "/api/v1/ai/users/{user_id}/interactions",
            "/api/v1/health",
            "/api/v1/ready",
        ]


def test_the_probes_are_open() -> None:
    with TestClient(_app()) as client:
        assert client.post("/api/v1/anything").status_code == 404
        assert client.get("/api/v1/health").json() == {"status": "ok"}
        assert client.get("/api/v1/ready").json() == {"status": "ready"}
