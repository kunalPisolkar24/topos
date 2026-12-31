from typing import Any

import pytest

from app.boot import wiring
from app.boot.utils import db as boot_db_wait
from app.config.settings import Settings
from app.platform.db.errors import DbError

_DATABASE_URL = "postgresql://ai:secret@localhost:5432/ai_db?sslmode=disable"


class _FakeDb:
    def __init__(self, pool: object, failures: int) -> None:
        self.pool = pool
        self._failures = failures
        self.pings = 0
        self.closed = False

    def ping(self) -> None:
        self.pings += 1
        if self.pings <= self._failures:
            raise DbError("failed to ping db: boom")

    def close(self) -> None:
        self.closed = True


def _settings(**overrides: object) -> Settings:
    values: dict[str, object] = {
        "api_key": "a" * 20,
        "database_url": _DATABASE_URL,
    }
    values.update(overrides)
    return Settings.model_validate(values)


def _wire(
    monkeypatch: pytest.MonkeyPatch, failures: int
) -> tuple[dict[str, Any], _FakeDb]:
    captured: dict[str, Any] = {}
    fake = _FakeDb(object(), failures)

    def connection_pool(conninfo: str, **kwargs: Any) -> object:
        captured["conninfo"] = conninfo
        captured["kwargs"] = kwargs
        return fake.pool

    monkeypatch.setattr(wiring, "ConnectionPool", connection_pool)
    monkeypatch.setattr(wiring, "PsycopgDb", lambda pool: fake)
    return captured, fake


def test_build_db_maps_the_settings_onto_the_pool(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    captured, fake = _wire(monkeypatch, failures=0)

    db = wiring.build_db(
        _settings(
            db_max_conns=25,
            db_min_idle_conns=5,
            db_max_idle_seconds=600,
            db_max_lifetime_seconds=7200,
            db_connect_timeout_seconds=3,
        )
    )

    assert db is fake
    assert captured["conninfo"] == _DATABASE_URL
    assert captured["kwargs"] == {
        "min_size": 5,
        "max_size": 25,
        "timeout": 3,
        "max_idle": 600,
        "max_lifetime": 7200,
        "kwargs": {"prepare_threshold": None, "connect_timeout": 3},
        "open": True,
    }
    assert fake.pings == 1


def test_build_db_retries_until_the_ping_succeeds(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    _captured, fake = _wire(monkeypatch, failures=2)
    monkeypatch.setattr(boot_db_wait, "DB_CONNECT_RETRY_SECONDS", 0.0)

    db = wiring.build_db(_settings())

    assert db is fake
    assert fake.pings == 3
    assert not fake.closed


def test_build_db_fails_loudly_when_the_budget_runs_out(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    _captured, fake = _wire(monkeypatch, failures=999)
    monkeypatch.setattr(boot_db_wait, "DB_CONNECT_BUDGET_SECONDS", 0.03)
    monkeypatch.setattr(boot_db_wait, "DB_CONNECT_RETRY_SECONDS", 0.01)

    with pytest.raises(DbError, match="connect db"):
        wiring.build_db(_settings())

    assert fake.closed
