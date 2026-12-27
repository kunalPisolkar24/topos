from collections.abc import Iterator
from contextlib import contextmanager
from typing import Any, cast

import pytest
from sqlalchemy.engine import Engine

from app.platform.postgres.adapters.psycopg import PsycopgPostgres
from app.platform.postgres.errors import PostgresError


class _Result:
    def __init__(self, row: tuple[bool, ...] | None) -> None:
        self._row = row

    def first(self) -> tuple[bool, ...] | None:
        return self._row


class _Connection:
    def __init__(self, row: tuple[bool, ...] | None, error: Exception | None) -> None:
        self._row = row
        self._error = error

    def execute(self, statement: Any) -> _Result:
        if self._error is not None:
            raise self._error
        return _Result(self._row)


class _EngineStub:
    def __init__(
        self,
        row: tuple[bool, ...] | None = (True,),
        error: Exception | None = None,
        dispose_error: Exception | None = None,
    ) -> None:
        self._row = row
        self._error = error
        self._dispose_error = dispose_error
        self.disposed = False

    @contextmanager
    def connect(self) -> Iterator[_Connection]:
        yield _Connection(self._row, self._error)

    def dispose(self) -> None:
        self.disposed = True
        if self._dispose_error is not None:
            raise self._dispose_error


def _postgres(stub: _EngineStub) -> PsycopgPostgres:
    return PsycopgPostgres(cast(Engine, cast(object, stub)))


def test_ping_succeeds_when_db_ping_returns_true() -> None:
    _postgres(_EngineStub()).ping()


def test_ping_wraps_a_driver_failure() -> None:
    postgres = _postgres(_EngineStub(error=RuntimeError("connection refused")))

    with pytest.raises(PostgresError, match="failed to ping postgres"):
        postgres.ping()


@pytest.mark.parametrize("row", [None, (False,)])
def test_ping_fails_when_db_ping_returns_no_row(
    row: tuple[bool, ...] | None,
) -> None:
    postgres = _postgres(_EngineStub(row=row))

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
