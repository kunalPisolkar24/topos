import inspect
from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api.v1.routes.probes import router
from app.handlers.probes.probes import health, ready
from app.platform.db.errors import DbError
from app.platform.vector.errors import VectorStoreError


class _PingableDb:
    def ping(self) -> None:
        pass


class _FailingDb:
    def ping(self) -> None:
        raise DbError("failed to ping db: boom")


class _PingablePostIndex:
    def ping(self) -> None:
        pass


class _FailingPostIndex:
    def ping(self) -> None:
        raise VectorStoreError("failed to ping vector store: boom")


def _client(db: object, post_index: object | None = None) -> TestClient:
    app = FastAPI()
    app.include_router(router)
    app.state.db = db
    app.state.post_index = _PingablePostIndex() if post_index is None else post_index
    return TestClient(app, raise_server_exceptions=False)


def test_probes_are_async_so_they_skip_the_threadpool() -> None:
    assert inspect.iscoroutinefunction(health)
    assert inspect.iscoroutinefunction(ready)


def test_ready_is_ready_when_db_answers() -> None:
    with _client(_PingableDb()) as client:
        response = client.get("/ready")

    assert response.status_code == 200
    assert response.json() == {"status": "ready"}


def test_ready_is_not_ready_when_the_vector_store_fails() -> None:
    with _client(_PingableDb(), _FailingPostIndex()) as client:
        response = client.get("/ready")

    assert response.status_code == 503
    assert response.json() == {"status": "not_ready"}


def test_ready_is_not_ready_when_db_fails() -> None:
    with _client(_FailingDb()) as client:
        response = client.get("/ready")

    assert response.status_code == 503
    assert response.json() == {"status": "not_ready"}


def test_health_stays_open_when_db_fails() -> None:
    with _client(SimpleNamespace()) as client:
        response = client.get("/health")

    assert response.status_code == 200
    assert response.json() == {"status": "ok"}
