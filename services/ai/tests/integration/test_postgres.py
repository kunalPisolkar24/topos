from collections.abc import Iterator
from datetime import UTC, datetime, timedelta
from pathlib import Path
from typing import Any, LiteralString, cast
from uuid import uuid4

import psycopg
import pytest
from docker.errors import DockerException
from psycopg import Connection
from testcontainers.community.postgres import PostgresContainer

from app.boot.wiring import build_postgres
from app.config.settings import Settings
from app.models.interaction_events.interaction_events import InteractionEventStatus
from app.models.post_index_events.post_index_events import (
    PostIndexEventOperation,
    PostIndexEventStatus,
)
from app.models.users.users import InteractionKind
from app.repository.interaction_events.postgres import (
    PostgresInteractionEventRepository,
)
from app.repository.post_index_events.postgres import PostgresPostIndexEventRepository
from app.repository.user_taste.postgres import PostgresUserTasteRepository

MIGRATIONS_PATH = Path(__file__).resolve().parents[2] / "database" / "migrations"


@pytest.fixture(scope="module")
def postgres_url() -> Iterator[str]:
    container = PostgresContainer(
        "postgres:16-alpine",
        username="ai",
        password="local-dev-password-16-chars",
        dbname="ai_db",
        driver="psycopg",
    )
    try:
        container.start()
    except (DockerException, OSError, TimeoutError) as exc:
        pytest.skip(f"docker postgres unavailable: {exc}")
    try:
        yield container.get_connection_url()
    finally:
        container.stop()


def _pg_url(url: str) -> str:
    return url.replace("postgresql+psycopg://", "postgresql://", 1)


def _apply(url: str, section: str) -> None:
    with psycopg.connect(_pg_url(url)) as conn:
        for path in sorted(MIGRATIONS_PATH.glob("*.sql")):
            parts = path.read_text().split("-- migrate:down")
            up = parts[0].removeprefix("-- migrate:up").strip()
            down = parts[1].strip() if len(parts) > 1 else ""
            statement = up if section == "up" else down
            conn.execute(cast(LiteralString, statement))


def _settings(url: str) -> Settings:
    return Settings.model_validate(
        {
            "api_key": "a" * 20,
            "database_url": _pg_url(url),
        }
    )


def _scalar(conn: Connection, sql: str, params: tuple[Any, ...] = ()) -> Any:
    row = conn.execute(cast(LiteralString, sql), params).fetchone()
    assert row is not None
    return row[0]


def _get_event(conn: Connection, event_id: str) -> tuple[Any, ...] | None:
    return conn.execute(
        "SELECT status, attempts, claim_token, completed_at, last_error "
        "FROM post_index_events_get(%s, %s)",
        ("posts-indexer", event_id),
    ).fetchone()


def _get_interaction_event(conn: Connection, event_id: str) -> tuple[Any, ...] | None:
    return conn.execute(
        "SELECT status, attempts, claim_token, completed_at, last_error "
        "FROM interaction_events_get(%s, %s)",
        ("user-interactions", event_id),
    ).fetchone()


def test_build_postgres_pings_a_migrated_postgres(postgres_url: str) -> None:
    _apply(postgres_url, "up")

    postgres = build_postgres(_settings(postgres_url))
    try:
        postgres.ping()
    finally:
        postgres.close()


def test_post_index_events_claim_lifecycle(postgres_url: str) -> None:
    _apply(postgres_url, "up")
    first_token = uuid4()
    second_token = uuid4()

    with psycopg.connect(_pg_url(postgres_url)) as conn:
        create = (
            "SELECT post_index_events_create(%s, %s, %s, %s, %s)",
            ("posts-indexer", "evt-life", "post-1", "index", first_token),
        )
        assert _scalar(conn, *create) is True
        assert _scalar(conn, *create) is False
        assert _get_event(conn, "evt-life") == (
            "PROCESSING",
            1,
            first_token,
            None,
            "",
        )

        assert (
            _scalar(
                conn,
                "SELECT post_index_events_complete(%s, %s, %s)",
                ("posts-indexer", "evt-life", second_token),
            )
            is False
        )
        assert (
            _scalar(
                conn,
                "SELECT post_index_events_fail(%s, %s, %s, %s)",
                ("posts-indexer", "evt-life", first_token, "embedding exploded"),
            )
            is True
        )
        assert _get_event(conn, "evt-life") == (
            "FAILED",
            1,
            first_token,
            None,
            "embedding exploded",
        )

        assert (
            _scalar(
                conn,
                "SELECT post_index_events_reclaim(%s, %s, %s, %s)",
                ("posts-indexer", "evt-life", first_token, second_token),
            )
            is True
        )
        assert _get_event(conn, "evt-life") == (
            "PROCESSING",
            2,
            second_token,
            None,
            "",
        )
        assert (
            _scalar(
                conn,
                "SELECT post_index_events_reclaim(%s, %s, %s, %s)",
                ("posts-indexer", "evt-life", first_token, uuid4()),
            )
            is False
        )

        assert (
            _scalar(
                conn,
                "SELECT post_index_events_complete(%s, %s, %s)",
                ("posts-indexer", "evt-life", second_token),
            )
            is True
        )
        completed = _get_event(conn, "evt-life")
        assert completed is not None
        assert completed[0] == "COMPLETED"
        assert completed[3] is not None
        assert (
            _scalar(
                conn,
                "SELECT post_index_events_complete(%s, %s, %s)",
                ("posts-indexer", "evt-life", second_token),
            )
            is False
        )


def test_post_index_events_cleanup_deletes_only_stale_rows(
    postgres_url: str,
) -> None:
    _apply(postgres_url, "up")
    cutoff = datetime.now(UTC) - timedelta(days=30)

    with psycopg.connect(_pg_url(postgres_url)) as conn:
        events = (
            ("evt-old-completed", uuid4()),
            ("evt-old-failed", uuid4()),
            ("evt-old-processing", uuid4()),
            ("evt-fresh-completed", uuid4()),
        )
        for event_id, token in events:
            assert (
                _scalar(
                    conn,
                    "SELECT post_index_events_create(%s, %s, %s, %s, %s)",
                    ("posts-indexer", event_id, "post-1", "index", token),
                )
                is True
            )
        tokens = dict(events)
        assert (
            _scalar(
                conn,
                "SELECT post_index_events_complete(%s, %s, %s)",
                ("posts-indexer", "evt-old-completed", tokens["evt-old-completed"]),
            )
            is True
        )
        assert (
            _scalar(
                conn,
                "SELECT post_index_events_fail(%s, %s, %s, %s)",
                ("posts-indexer", "evt-old-failed", tokens["evt-old-failed"], "boom"),
            )
            is True
        )
        assert (
            _scalar(
                conn,
                "SELECT post_index_events_complete(%s, %s, %s)",
                (
                    "posts-indexer",
                    "evt-fresh-completed",
                    tokens["evt-fresh-completed"],
                ),
            )
            is True
        )

        conn.execute(
            "UPDATE post_index_events SET completed_at = now() - interval '31 days' "
            "WHERE event_id = %s",
            ("evt-old-completed",),
        )
        conn.execute(
            "UPDATE post_index_events SET updated_at = now() - interval '31 days' "
            "WHERE event_id = %s",
            ("evt-old-failed",),
        )
        conn.execute(
            "UPDATE post_index_events SET claimed_at = now() - interval '31 days' "
            "WHERE event_id = %s",
            ("evt-old-processing",),
        )

        deleted = _scalar(
            conn,
            "SELECT post_index_events_cleanup(%s, %s)",
            (1000, cutoff),
        )
        assert deleted == 3
        assert _get_event(conn, "evt-old-completed") is None
        assert _get_event(conn, "evt-old-failed") is None
        assert _get_event(conn, "evt-old-processing") is None
        fresh = _get_event(conn, "evt-fresh-completed")
        assert fresh is not None
        assert fresh[0] == "COMPLETED"


def test_migrating_down_removes_post_index_events(postgres_url: str) -> None:
    _apply(postgres_url, "down")

    with psycopg.connect(_pg_url(postgres_url)) as conn:
        tables = _scalar(
            conn,
            "SELECT count(*) FROM information_schema.tables WHERE table_name = %s",
            ("post_index_events",),
        )
        functions = _scalar(
            conn,
            "SELECT count(*) FROM pg_proc WHERE proname LIKE %s",
            ("post_index_events_%",),
        )
    assert tables == 0
    assert functions == 0

    _apply(postgres_url, "up")


def test_post_index_event_repository_round_trip(postgres_url: str) -> None:
    _apply(postgres_url, "up")
    postgres = build_postgres(_settings(postgres_url))
    repository = PostgresPostIndexEventRepository(postgres)
    first_token = uuid4()
    second_token = uuid4()

    try:
        assert (
            repository.create(
                "posts-indexer",
                "evt-repo",
                "post-1",
                PostIndexEventOperation.INDEX,
                first_token,
            )
            is True
        )
        assert (
            repository.create(
                "posts-indexer",
                "evt-repo",
                "post-1",
                PostIndexEventOperation.INDEX,
                uuid4(),
            )
            is False
        )

        event = repository.get("posts-indexer", "evt-repo")
        assert event is not None
        assert event.post_id == "post-1"
        assert event.operation is PostIndexEventOperation.INDEX
        assert event.status is PostIndexEventStatus.PROCESSING
        assert event.attempts == 1
        assert event.claim_token == first_token

        assert repository.complete("posts-indexer", "evt-repo", second_token) is False
        assert repository.fail("posts-indexer", "evt-repo", first_token, "boom") is True
        assert (
            repository.reclaim("posts-indexer", "evt-repo", first_token, second_token)
            is True
        )
        assert repository.complete("posts-indexer", "evt-repo", second_token) is True

        completed = repository.get("posts-indexer", "evt-repo")
        assert completed is not None
        assert completed.status is PostIndexEventStatus.COMPLETED
        assert completed.attempts == 2
        assert completed.claim_token == second_token
        assert completed.completed_at is not None

        cutoff = datetime.now(UTC) - timedelta(days=30)
        assert repository.cleanup(1000, cutoff) == 0
    finally:
        postgres.close()


def test_interaction_events_claim_lifecycle(postgres_url: str) -> None:
    _apply(postgres_url, "up")
    first_token = uuid4()
    second_token = uuid4()

    with psycopg.connect(_pg_url(postgres_url)) as conn:
        create = (
            "SELECT interaction_events_create(%s, %s, %s, %s, %s, %s)",
            ("user-interactions", "evt-life", "user-1", "post-1", "like", first_token),
        )
        assert _scalar(conn, *create) is True
        assert _scalar(conn, *create) is False
        assert _get_interaction_event(conn, "evt-life") == (
            "PROCESSING",
            1,
            first_token,
            None,
            "",
        )

        assert (
            _scalar(
                conn,
                "SELECT interaction_events_complete(%s, %s, %s)",
                ("user-interactions", "evt-life", second_token),
            )
            is False
        )
        assert (
            _scalar(
                conn,
                "SELECT interaction_events_fail(%s, %s, %s, %s)",
                ("user-interactions", "evt-life", first_token, "recorder exploded"),
            )
            is True
        )
        assert _get_interaction_event(conn, "evt-life") == (
            "FAILED",
            1,
            first_token,
            None,
            "recorder exploded",
        )

        assert (
            _scalar(
                conn,
                "SELECT interaction_events_reclaim(%s, %s, %s, %s)",
                ("user-interactions", "evt-life", first_token, second_token),
            )
            is True
        )
        assert _get_interaction_event(conn, "evt-life") == (
            "PROCESSING",
            2,
            second_token,
            None,
            "",
        )
        assert (
            _scalar(
                conn,
                "SELECT interaction_events_reclaim(%s, %s, %s, %s)",
                ("user-interactions", "evt-life", first_token, uuid4()),
            )
            is False
        )

        assert (
            _scalar(
                conn,
                "SELECT interaction_events_complete(%s, %s, %s)",
                ("user-interactions", "evt-life", second_token),
            )
            is True
        )
        completed = _get_interaction_event(conn, "evt-life")
        assert completed is not None
        assert completed[0] == "COMPLETED"
        assert completed[3] is not None
        assert (
            _scalar(
                conn,
                "SELECT interaction_events_complete(%s, %s, %s)",
                ("user-interactions", "evt-life", second_token),
            )
            is False
        )


def test_interaction_events_cleanup_deletes_only_stale_rows(
    postgres_url: str,
) -> None:
    _apply(postgres_url, "up")
    cutoff = datetime.now(UTC) - timedelta(days=30)

    with psycopg.connect(_pg_url(postgres_url)) as conn:
        events = (
            ("evt-old-completed", uuid4()),
            ("evt-old-failed", uuid4()),
            ("evt-old-processing", uuid4()),
            ("evt-fresh-completed", uuid4()),
        )
        for event_id, token in events:
            assert (
                _scalar(
                    conn,
                    "SELECT interaction_events_create(%s, %s, %s, %s, %s, %s)",
                    (
                        "user-interactions",
                        event_id,
                        "user-1",
                        "post-1",
                        "like",
                        token,
                    ),
                )
                is True
            )
        tokens = dict(events)
        assert (
            _scalar(
                conn,
                "SELECT interaction_events_complete(%s, %s, %s)",
                ("user-interactions", "evt-old-completed", tokens["evt-old-completed"]),
            )
            is True
        )
        assert (
            _scalar(
                conn,
                "SELECT interaction_events_fail(%s, %s, %s, %s)",
                (
                    "user-interactions",
                    "evt-old-failed",
                    tokens["evt-old-failed"],
                    "boom",
                ),
            )
            is True
        )
        assert (
            _scalar(
                conn,
                "SELECT interaction_events_complete(%s, %s, %s)",
                (
                    "user-interactions",
                    "evt-fresh-completed",
                    tokens["evt-fresh-completed"],
                ),
            )
            is True
        )

        conn.execute(
            "UPDATE interaction_events SET completed_at = now() - interval '31 days' "
            "WHERE event_id = %s",
            ("evt-old-completed",),
        )
        conn.execute(
            "UPDATE interaction_events SET updated_at = now() - interval '31 days' "
            "WHERE event_id = %s",
            ("evt-old-failed",),
        )
        conn.execute(
            "UPDATE interaction_events SET claimed_at = now() - interval '31 days' "
            "WHERE event_id = %s",
            ("evt-old-processing",),
        )

        deleted = _scalar(
            conn,
            "SELECT interaction_events_cleanup(%s, %s)",
            (1000, cutoff),
        )
        assert deleted == 3
        assert _get_interaction_event(conn, "evt-old-completed") is None
        assert _get_interaction_event(conn, "evt-old-failed") is None
        assert _get_interaction_event(conn, "evt-old-processing") is None
        fresh = _get_interaction_event(conn, "evt-fresh-completed")
        assert fresh is not None
        assert fresh[0] == "COMPLETED"


def test_interaction_event_repository_round_trip(postgres_url: str) -> None:
    _apply(postgres_url, "up")
    postgres = build_postgres(_settings(postgres_url))
    repository = PostgresInteractionEventRepository(postgres)
    first_token = uuid4()
    second_token = uuid4()

    try:
        assert (
            repository.create(
                "user-interactions",
                "evt-repo",
                "user-1",
                "post-1",
                InteractionKind.LIKE,
                first_token,
            )
            is True
        )
        assert (
            repository.create(
                "user-interactions",
                "evt-repo",
                "user-1",
                "post-1",
                InteractionKind.LIKE,
                uuid4(),
            )
            is False
        )

        event = repository.get("user-interactions", "evt-repo")
        assert event is not None
        assert event.user_id == "user-1"
        assert event.post_id == "post-1"
        assert event.kind is InteractionKind.LIKE
        assert event.status is InteractionEventStatus.PROCESSING
        assert event.attempts == 1
        assert event.claim_token == first_token

        assert (
            repository.complete("user-interactions", "evt-repo", second_token) is False
        )
        assert (
            repository.fail("user-interactions", "evt-repo", first_token, "boom")
            is True
        )
        assert (
            repository.reclaim(
                "user-interactions", "evt-repo", first_token, second_token
            )
            is True
        )
        assert (
            repository.complete("user-interactions", "evt-repo", second_token) is True
        )

        completed = repository.get("user-interactions", "evt-repo")
        assert completed is not None
        assert completed.status is InteractionEventStatus.COMPLETED
        assert completed.attempts == 2
        assert completed.claim_token == second_token
        assert completed.completed_at is not None

        cutoff = datetime.now(UTC) - timedelta(days=30)
        assert repository.cleanup(1000, cutoff) == 0
    finally:
        postgres.close()


def test_user_taste_profiles_fold_accumulates(postgres_url: str) -> None:
    _apply(postgres_url, "up")

    postgres = build_postgres(_settings(postgres_url))
    try:
        repository = PostgresUserTasteRepository(
            postgres,
            embedding_model="model-a",
            tag_weight_cap=10.0,
            max_tags=64,
            seen_cap=200,
        )

        assert repository.get("taste-user-1") is None

        first = repository.fold("taste-user-1", "post-1", (1.0, 0.0), ("go",), 3.0)
        assert first.total_weight == 3.0
        assert first.dense_vector == (1.0, 0.0)
        assert first.tag_weights == {"go": 3.0}
        assert first.seen_post_ids == ("post-1",)

        second = repository.fold(
            "taste-user-1", "post-2", (0.0, 1.0), ("go", "rust"), 5.0
        )
        assert second.total_weight == 8.0
        assert sum(component**2 for component in second.dense_vector) == pytest.approx(
            1.0
        )
        assert second.tag_weights == {"go": 8.0, "rust": 5.0}
        assert second.seen_post_ids == ("post-1", "post-2")

        fetched = repository.get("taste-user-1")
        assert fetched is not None
        assert fetched.total_weight == 8.0
        assert fetched.tag_weights == {"go": 8.0, "rust": 5.0}
        assert fetched.seen_post_ids == ("post-1", "post-2")
        assert fetched.embedding_model == "model-a"

        repository.fold("taste-user-2", "post-9", (0.0, 1.0), ("rust",), 1.0)
        other = repository.get("taste-user-2")
        assert other is not None
        assert other.seen_post_ids == ("post-9",)

        still = repository.get("taste-user-1")
        assert still is not None
        assert still.seen_post_ids == ("post-1", "post-2")
    finally:
        postgres.close()
