from collections.abc import Iterator
from contextlib import contextmanager
from typing import Any, cast

import pytest
from psycopg_pool import ConnectionPool

from app.platform.db.adapters.psycopg import PsycopgDb
from app.platform.db.errors import DbError


class _Connection:
    def __init__(self, error: Exception | None) -> None:
        self._error = error

    def execute(self, statement: Any) -> None:
        if self._error is not None:
            raise self._error


class _PoolStub:
    def __init__(
        self,
        error: Exception | None = None,
        close_error: Exception | None = None,
    ) -> None:
        self._error = error
        self._close_error = close_error
        self.closed = False

    @contextmanager
    def connection(self) -> Iterator[_Connection]:
        yield _Connection(self._error)

    def close(self) -> None:
        self.closed = True
        if self._close_error is not None:
            raise self._close_error


def _db(stub: _PoolStub) -> PsycopgDb:
    return PsycopgDb(cast(ConnectionPool, cast(object, stub)))


def test_ping_succeeds_when_the_select_succeeds() -> None:
    _db(_PoolStub()).ping()


def test_ping_wraps_a_driver_failure() -> None:
    db = _db(_PoolStub(error=RuntimeError("connection refused")))

    with pytest.raises(DbError, match="failed to ping db"):
        db.ping()


def test_close_closes_the_pool() -> None:
    stub = _PoolStub()

    _db(stub).close()

    assert stub.closed


def test_close_wraps_a_close_failure() -> None:
    db = _db(_PoolStub(close_error=RuntimeError("boom")))

    with pytest.raises(DbError, match="failed to close db"):
        db.close()
