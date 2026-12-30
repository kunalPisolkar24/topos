import inspect
from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api.v1.routes.probes import router
from app.handlers.probes.probes import health, ready
from app.platform.postgres.errors import PostgresError


class _PingablePostgres:
    def ping(self) -> None:
        pass


class _FailingPostgres:
    def ping(self) -> None:
        raise PostgresError("failed to ping postgres: boom")


def _client(postgres: object) -> TestClient:
    app = FastAPI()
    app.include_router(router)
    app.state.postgres = postgres
    return TestClient(app, raise_server_exceptions=False)


def test_probes_are_async_so_they_skip_the_threadpool() -> None:
    assert inspect.iscoroutinefunction(health)
    assert inspect.iscoroutinefunction(ready)


def test_ready_is_ready_when_postgres_answers() -> None:
    with _client(_PingablePostgres()) as client:
        response = client.get("/ready")

    assert response.status_code == 200
    assert response.json() == {"status": "ready"}


def test_ready_is_not_ready_when_postgres_fails() -> None:
    with _client(_FailingPostgres()) as client:
        response = client.get("/ready")

    assert response.status_code == 503
    assert response.json() == {"status": "not_ready"}


def test_health_stays_open_when_postgres_fails() -> None:
    with _client(SimpleNamespace()) as client:
        response = client.get("/health")

    assert response.status_code == 200
    assert response.json() == {"status": "ok"}
