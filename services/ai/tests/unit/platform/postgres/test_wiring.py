from typing import Any

import pytest

from app.boot import wiring
from app.config.settings import Settings
from app.platform.postgres.errors import PostgresError

_DATABASE_URL = "postgresql://ai:secret@localhost:5432/ai_db?sslmode=disable"


class _FakePostgres:
    def __init__(self, engine: object, failures: int) -> None:
        self.engine = engine
        self._failures = failures
        self.pings = 0
        self.closed = False

    def ping(self) -> None:
        self.pings += 1
        if self.pings <= self._failures:
            raise PostgresError("failed to ping postgres: boom")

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
) -> tuple[dict[str, Any], _FakePostgres]:
    captured: dict[str, Any] = {}
    fake = _FakePostgres(object(), failures)

    def create_engine(url: str, **kwargs: Any) -> object:
        captured["url"] = url
        captured["kwargs"] = kwargs
        return fake.engine

    monkeypatch.setattr(wiring, "create_engine", create_engine)
    monkeypatch.setattr(wiring, "PsycopgPostgres", lambda engine: fake)
    return captured, fake


def test_build_postgres_maps_the_settings_onto_the_engine(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    captured, fake = _wire(monkeypatch, failures=0)

    postgres = wiring.build_postgres(
        _settings(
            postgres_max_conns=25,
            postgres_min_idle_conns=5,
            postgres_max_idle_seconds=600,
            postgres_max_lifetime_seconds=7200,
            postgres_connect_timeout_seconds=3,
        )
    )

    assert postgres is fake
    assert captured["url"] == (
        "postgresql+psycopg://ai:secret@localhost:5432/ai_db?sslmode=disable"
    )
    assert captured["kwargs"] == {
        "pool_size": 5,
        "max_overflow": 20,
        "pool_pre_ping": True,
        "pool_recycle": 600,
        "pool_timeout": 3,
        "connect_args": {"prepare_threshold": None, "connect_timeout": 3},
    }
    assert fake.pings == 1


def test_build_postgres_accepts_the_short_scheme(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    captured, _fake = _wire(monkeypatch, failures=0)

    wiring.build_postgres(
        _settings(database_url="postgres://ai:secret@localhost:5432/ai_db")
    )

    assert captured["url"].startswith("postgresql+psycopg://")


def test_build_postgres_retries_until_the_ping_succeeds(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    _captured, fake = _wire(monkeypatch, failures=2)
    monkeypatch.setattr(wiring, "_POSTGRES_CONNECT_RETRY_SECONDS", 0.0)

    postgres = wiring.build_postgres(_settings())

    assert postgres is fake
    assert fake.pings == 3
    assert not fake.closed


def test_build_postgres_fails_loudly_when_the_budget_runs_out(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    _captured, fake = _wire(monkeypatch, failures=999)
    monkeypatch.setattr(wiring, "_POSTGRES_CONNECT_BUDGET_SECONDS", 0.03)
    monkeypatch.setattr(wiring, "_POSTGRES_CONNECT_RETRY_SECONDS", 0.01)

    with pytest.raises(PostgresError, match="connect postgres"):
        wiring.build_postgres(_settings())

    assert fake.closed


def test_engine_url_passes_an_unknown_scheme_through() -> None:
    assert wiring._engine_url("sqlite:///:memory:") == "sqlite:///:memory:"
