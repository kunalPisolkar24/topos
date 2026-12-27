from datetime import datetime
from typing import Any
from uuid import UUID

from ...models.post_index_events.post_index_events import (
    PostIndexEvent,
    PostIndexEventOperation,
    PostIndexEventStatus,
)
from ...platform.postgres.errors import PostgresError, postgres_errors
from ...platform.postgres.interfaces import Postgres


def _changed(row: tuple[Any, ...] | None) -> bool:
    return bool(row[0]) if row is not None else False


class PostgresPostIndexEventRepository:
    def __init__(self, postgres: Postgres) -> None:
        self._postgres = postgres

    def create(
        self,
        consumer: str,
        event_id: str,
        post_id: str,
        operation: PostIndexEventOperation,
        claim_token: UUID,
    ) -> bool:
        with (
            postgres_errors("create post index event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT post_index_events_create(%s, %s, %s, %s, %s)",
                (consumer, event_id, post_id, operation.value, claim_token),
            ).fetchone()
        return _changed(row)

    def get(self, consumer: str, event_id: str) -> PostIndexEvent | None:
        with (
            postgres_errors("get post index event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT * FROM post_index_events_get(%s, %s)",
                (consumer, event_id),
            ).fetchone()
            if row is None:
                return None
            return PostIndexEvent(
                consumer=row[0],
                event_id=row[1],
                post_id=row[2],
                operation=PostIndexEventOperation(row[3]),
                status=PostIndexEventStatus(row[4]),
                attempts=row[5],
                claim_token=row[6],
                claimed_at=row[7],
                completed_at=row[8],
                last_error=row[9],
                created_at=row[10],
                updated_at=row[11],
            )

    def reclaim(
        self,
        consumer: str,
        event_id: str,
        expected_token: UUID,
        new_token: UUID,
    ) -> bool:
        with (
            postgres_errors("reclaim post index event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT post_index_events_reclaim(%s, %s, %s, %s)",
                (consumer, event_id, expected_token, new_token),
            ).fetchone()
        return _changed(row)

    def complete(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
    ) -> bool:
        with (
            postgres_errors("complete post index event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT post_index_events_complete(%s, %s, %s)",
                (consumer, event_id, claim_token),
            ).fetchone()
        return _changed(row)

    def fail(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
        error: str,
    ) -> bool:
        with (
            postgres_errors("fail post index event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT post_index_events_fail(%s, %s, %s, %s)",
                (consumer, event_id, claim_token, error),
            ).fetchone()
        return _changed(row)

    def cleanup(self, batch_limit: int, cutoff: datetime) -> int:
        deleted: int
        with (
            postgres_errors("cleanup post index events"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT post_index_events_cleanup(%s, %s)",
                (batch_limit, cutoff),
            ).fetchone()
            if row is None:
                raise PostgresError("cleanup post index events: no row returned")
            deleted = int(row[0])
        return deleted
