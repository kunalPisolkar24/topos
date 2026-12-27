from collections.abc import Iterator
from contextlib import contextmanager
from typing import Any, cast

import pytest
from sqlalchemy.engine import Engine

from app.platform.postgres.adapters.psycopg import PsycopgPostgres
from app.platform.postgres.errors import PostgresError


class _Connection:
    def __init__(self, error: Exception | None) -> None:
        self._error = error

    def execute(self, statement: Any) -> None:
        if self._error is not None:
            raise self._error


class _EngineStub:
    def __init__(
        self,
        error: Exception | None = None,
        dispose_error: Exception | None = None,
    ) -> None:
        self._error = error
        self._dispose_error = dispose_error
        self.disposed = False

    @contextmanager
    def connect(self) -> Iterator[_Connection]:
        yield _Connection(self._error)

    def dispose(self) -> None:
        self.disposed = True
        if self._dispose_error is not None:
            raise self._dispose_error


def _postgres(stub: _EngineStub) -> PsycopgPostgres:
    return PsycopgPostgres(cast(Engine, cast(object, stub)))


def test_ping_succeeds_when_the_select_succeeds() -> None:
    _postgres(_EngineStub()).ping()


def test_ping_wraps_a_driver_failure() -> None:
    postgres = _postgres(_EngineStub(error=RuntimeError("connection refused")))

    with pytest.raises(PostgresError, match="failed to ping postgres"):
        postgres.ping()


def test_close_disposes_the_engine() -> None:
    stub = _EngineStub()

    _postgres(stub).close()

    assert stub.disposed


def test_close_wraps_a_dispose_failure() -> None:
    postgres = _postgres(_EngineStub(dispose_error=RuntimeError("boom")))

    with pytest.raises(PostgresError, match="failed to close postgres"):
        postgres.close()
