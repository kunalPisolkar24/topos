from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api import api_router
from app.middlewares import APIKeyMiddleware, RequestTelemetryMiddleware
from app.observability import NullObservability


def _app() -> FastAPI:
    app = FastAPI()
    app.add_middleware(RequestTelemetryMiddleware)
    app.add_middleware(APIKeyMiddleware)
    app.include_router(api_router)
    app.state.settings = SimpleNamespace(api_key="unit-test-key-000001")
    app.state.observability = NullObservability()
    return app


def test_the_composed_router_publishes_only_the_versioned_paths() -> None:
    app = _app()
    with TestClient(app):
        assert sorted(app.openapi()["paths"]) == [
            "/api/v1/health",
            "/api/v1/ready",
        ]


def test_the_probes_are_open() -> None:
    with TestClient(_app()) as client:
        assert client.post("/api/v1/anything").status_code == 404
        assert client.get("/api/v1/health").json() == {"status": "ok"}
        assert client.get("/api/v1/ready").json() == {"status": "ready"}
