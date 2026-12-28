from collections.abc import Iterator
from contextlib import contextmanager
from datetime import UTC, datetime
from typing import Any, cast

import pytest

from app.platform.postgres.errors import PostgresError
from app.platform.postgres.interfaces import Postgres
from app.repository.user_taste.postgres import PostgresUserTasteRepository

_NOW = datetime(2026, 12, 28, 10, 0, tzinfo=UTC)
_STORED_AT = datetime(2026, 12, 28, 11, 0, tzinfo=UTC)


def _row(
    total: float = 1.0,
    dense: list[float] | None = None,
    tags: dict[str, float] | None = None,
    seen: list[str] | None = None,
    model: str = "model-a",
    at: datetime = _NOW,
) -> tuple[Any, ...]:
    return (
        "user-1",
        total,
        [1.0, 0.0] if dense is None else dense,
        {"go": 1.0} if tags is None else tags,
        ["post-0"] if seen is None else seen,
        model,
        at,
        at,
    )


class _Cursor:
    def __init__(self, connection: "_Connection") -> None:
        self._connection = connection

    def fetchone(self) -> tuple[Any, ...] | None:
        if self._connection.rows:
            return self._connection.rows.pop(0)
        return None


class _Connection:
    def __init__(
        self,
        rows: list[tuple[Any, ...] | None],
        error: Exception | None = None,
    ) -> None:
        self.rows = rows
        self._error = error
        self.calls: list[tuple[Any, Any]] = []

    def execute(self, sql: Any, params: Any = None) -> _Cursor:
        self.calls.append((sql, params))
        if self._error is not None:
            raise self._error
        return _Cursor(self)


class _FakePostgres:
    def __init__(self, connection: _Connection) -> None:
        self._connection = connection

    def ping(self) -> None:
        pass

    @contextmanager
    def connection(self) -> Iterator[_Connection]:
        yield self._connection

    def close(self) -> None:
        pass


def _repository(
    connection: _Connection,
) -> tuple[PostgresUserTasteRepository, _Connection]:
    postgres = cast(Postgres, cast(object, _FakePostgres(connection)))
    repository = PostgresUserTasteRepository(
        postgres,
        embedding_model="model-a",
        tag_weight_cap=10.0,
        max_tags=64,
        seen_cap=200,
    )
    return repository, connection


def test_get_maps_the_row() -> None:
    repository, connection = _repository(_Connection([_row()]))

    profile = repository.get("user-1")

    assert profile is not None
    assert profile.user_id == "user-1"
    assert profile.total_weight == 1.0
    assert profile.dense_vector == (1.0, 0.0)
    assert profile.tag_weights == {"go": 1.0}
    assert profile.seen_post_ids == ("post-0",)
    assert profile.embedding_model == "model-a"
    assert profile.created_at == _NOW
    assert connection.calls == [
        ("SELECT * FROM user_taste_profiles_get(%s)", ("user-1",))
    ]


def test_get_returns_none_when_missing() -> None:
    repository, connection = _repository(_Connection([None]))

    assert repository.get("user-1") is None
    assert len(connection.calls) == 1


def test_fold_locks_reads_and_upserts_on_one_connection() -> None:
    stored = _row(
        total=4.0,
        dense=[0.25, 0.75],
        tags={"go": 1.0, "rust": 3.0},
        seen=["post-0", "post-1"],
        at=_STORED_AT,
    )
    repository, connection = _repository(_Connection([_row(), stored]))

    profile = repository.fold("user-1", "post-1", (0.0, 1.0), ("rust",), 3.0)

    assert [sql for sql, _params in connection.calls] == [
        "SELECT user_taste_profiles_lock(%s)",
        "SELECT * FROM user_taste_profiles_get(%s)",
        "SELECT * FROM user_taste_profiles_upsert(%s, %s, %s, %s, %s, %s)",
    ]
    assert connection.calls[0][1] == ("user-1",)
    assert connection.calls[1][1] == ("user-1",)
    upsert_params = connection.calls[2][1]
    assert upsert_params[0] == "user-1"
    assert upsert_params[1] == 4.0
    assert upsert_params[2] == pytest.approx([0.25 / (0.625**0.5), 0.75 / (0.625**0.5)])
    assert upsert_params[3].obj == {"go": 1.0, "rust": 3.0}
    assert upsert_params[4] == ["post-0", "post-1"]
    assert upsert_params[5] == "model-a"
    assert profile is not None
    assert profile.total_weight == 4.0
    assert profile.dense_vector == (0.25, 0.75)
    assert profile.created_at == _STORED_AT


def test_fold_without_previous_upserts_the_first_profile() -> None:
    stored = _row(total=3.0, dense=[0.6, 0.8], tags={"go": 3.0}, seen=["post-1"])
    repository, connection = _repository(_Connection([None, stored]))

    profile = repository.fold("user-1", "post-1", (3.0, 4.0), ("go",), 3.0)

    upsert_params = connection.calls[2][1]
    assert upsert_params[1] == 3.0
    assert upsert_params[2] == pytest.approx([0.6, 0.8])
    assert upsert_params[3].obj == {"go": 3.0}
    assert upsert_params[4] == ["post-1"]
    assert profile.dense_vector == (0.6, 0.8)


def test_fold_raises_when_the_upsert_returns_no_row() -> None:
    repository, _connection = _repository(_Connection([_row(), None]))

    with pytest.raises(PostgresError):
        repository.fold("user-1", "post-1", (0.0, 1.0), ("rust",), 1.0)


def test_fold_rejects_non_positive_weight_without_sql() -> None:
    repository, connection = _repository(_Connection([]))

    with pytest.raises(ValueError):
        repository.fold("user-1", "post-1", (0.0, 1.0), ("rust",), 0.0)

    assert connection.calls == []


def test_fold_rejects_empty_dense_without_sql() -> None:
    repository, connection = _repository(_Connection([]))

    with pytest.raises(ValueError):
        repository.fold("user-1", "post-1", (), ("rust",), 1.0)

    assert connection.calls == []


def test_get_wraps_sql_errors() -> None:
    repository, _connection = _repository(_Connection([], error=RuntimeError("boom")))

    with pytest.raises(PostgresError):
        repository.get("user-1")
