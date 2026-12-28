from collections.abc import Iterator
from contextlib import contextmanager
from datetime import UTC, datetime
from typing import Any, cast
from uuid import uuid4

import pytest

from app.models.interaction_events.interaction_events import InteractionEventStatus
from app.models.users.users import InteractionKind
from app.platform.postgres.errors import PostgresError
from app.platform.postgres.interfaces import Postgres
from app.repository.interaction_events.postgres import (
    PostgresInteractionEventRepository,
)

_NOW = datetime(2026, 12, 27, 10, 0, tzinfo=UTC)


class _Cursor:
    def __init__(self, row: tuple[Any, ...] | None) -> None:
        self._row = row

    def fetchone(self) -> tuple[Any, ...] | None:
        return self._row


class _Connection:
    def __init__(
        self,
        row: tuple[Any, ...] | None,
        error: Exception | None,
    ) -> None:
        self._row = row
        self._error = error
        self.calls: list[tuple[Any, Any]] = []

    def execute(self, sql: Any, params: Any = None) -> _Cursor:
        self.calls.append((sql, params))
        if self._error is not None:
            raise self._error
        return _Cursor(self._row)


class _FakePostgres:
    def __init__(
        self,
        connection: _Connection,
    ) -> None:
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
) -> tuple[PostgresInteractionEventRepository, _Connection]:
    postgres = cast(Postgres, cast(object, _FakePostgres(connection)))
    return PostgresInteractionEventRepository(postgres), connection


def test_create_returns_true_when_the_insert_lands() -> None:
    token = uuid4()
    repository, connection = _repository(_Connection((True,), None))

    created = repository.create(
        "user-interactions",
        "evt-1",
        "user-1",
        "post-1",
        InteractionKind.LIKE,
        token,
    )

    assert created is True
    assert connection.calls == [
        (
            "SELECT interaction_events_create(%s, %s, %s, %s, %s, %s)",
            ("user-interactions", "evt-1", "user-1", "post-1", "like", token),
        )
    ]


def test_create_returns_false_on_conflict() -> None:
    repository, _connection = _repository(_Connection((False,), None))

    created = repository.create(
        "user-interactions",
        "evt-1",
        "user-1",
        "post-1",
        InteractionKind.LIKE,
        uuid4(),
    )

    assert created is False


def test_get_maps_the_row() -> None:
    token = uuid4()
    row = (
        "user-interactions",
        "evt-1",
        "user-1",
        "post-1",
        "like",
        "PROCESSING",
        2,
        token,
        _NOW,
        None,
        "",
        _NOW,
        _NOW,
    )
    repository, _connection = _repository(_Connection(row, None))

    event = repository.get("user-interactions", "evt-1")

    assert event is not None
    assert event.consumer == "user-interactions"
    assert event.event_id == "evt-1"
    assert event.user_id == "user-1"
    assert event.post_id == "post-1"
    assert event.kind is InteractionKind.LIKE
    assert event.status is InteractionEventStatus.PROCESSING
    assert event.attempts == 2
    assert event.claim_token == token
    assert event.claimed_at == _NOW
    assert event.completed_at is None
    assert event.last_error == ""
    assert event.created_at == _NOW
    assert event.updated_at == _NOW


def test_get_returns_none_without_a_row() -> None:
    repository, _connection = _repository(_Connection(None, None))

    assert repository.get("user-interactions", "evt-missing") is None


def test_reclaim_complete_and_fail_delegate_to_the_functions() -> None:
    expected = uuid4()
    new = uuid4()
    repository, connection = _repository(_Connection((True,), None))

    assert repository.reclaim("user-interactions", "evt-1", expected, new) is True
    assert repository.complete("user-interactions", "evt-1", new) is True
    assert (
        repository.fail("user-interactions", "evt-1", new, "recorder exploded") is True
    )
    assert connection.calls == [
        (
            "SELECT interaction_events_reclaim(%s, %s, %s, %s)",
            ("user-interactions", "evt-1", expected, new),
        ),
        (
            "SELECT interaction_events_complete(%s, %s, %s)",
            ("user-interactions", "evt-1", new),
        ),
        (
            "SELECT interaction_events_fail(%s, %s, %s, %s)",
            ("user-interactions", "evt-1", new, "recorder exploded"),
        ),
    ]


def test_cleanup_returns_the_deleted_count() -> None:
    repository, connection = _repository(_Connection((7,), None))

    deleted = repository.cleanup(500, _NOW)

    assert deleted == 7
    assert connection.calls == [
        ("SELECT interaction_events_cleanup(%s, %s)", (500, _NOW))
    ]


def test_driver_failures_surface_as_postgres_errors() -> None:
    repository, _connection = _repository(
        _Connection(None, RuntimeError("connection refused"))
    )

    with pytest.raises(PostgresError, match="create interaction event"):
        repository.create(
            "user-interactions",
            "evt-1",
            "user-1",
            "post-1",
            InteractionKind.LIKE,
            uuid4(),
        )
