from datetime import datetime
from typing import Any
from uuid import UUID

from ...models.interaction_events.interaction_events import (
    InteractionEvent,
    InteractionEventStatus,
)
from ...models.users.users import InteractionKind
from ...platform.postgres.errors import PostgresError, postgres_errors
from ...platform.postgres.interfaces import Postgres


def _changed(row: tuple[Any, ...] | None) -> bool:
    return bool(row[0]) if row is not None else False


class PostgresInteractionEventRepository:
    def __init__(self, postgres: Postgres) -> None:
        self._postgres = postgres

    def create(
        self,
        consumer: str,
        event_id: str,
        user_id: str,
        post_id: str,
        kind: InteractionKind,
        claim_token: UUID,
    ) -> bool:
        with (
            postgres_errors("create interaction event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT interaction_events_create(%s, %s, %s, %s, %s, %s)",
                (consumer, event_id, user_id, post_id, kind.value, claim_token),
            ).fetchone()
        return _changed(row)

    def get(self, consumer: str, event_id: str) -> InteractionEvent | None:
        with (
            postgres_errors("get interaction event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT * FROM interaction_events_get(%s, %s)",
                (consumer, event_id),
            ).fetchone()
            if row is None:
                return None
            return InteractionEvent(
                consumer=row[0],
                event_id=row[1],
                user_id=row[2],
                post_id=row[3],
                kind=InteractionKind(row[4]),
                status=InteractionEventStatus(row[5]),
                attempts=row[6],
                claim_token=row[7],
                claimed_at=row[8],
                completed_at=row[9],
                last_error=row[10],
                created_at=row[11],
                updated_at=row[12],
            )

    def reclaim(
        self,
        consumer: str,
        event_id: str,
        expected_token: UUID,
        new_token: UUID,
    ) -> bool:
        with (
            postgres_errors("reclaim interaction event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT interaction_events_reclaim(%s, %s, %s, %s)",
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
            postgres_errors("complete interaction event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT interaction_events_complete(%s, %s, %s)",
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
            postgres_errors("fail interaction event"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT interaction_events_fail(%s, %s, %s, %s)",
                (consumer, event_id, claim_token, error),
            ).fetchone()
        return _changed(row)

    def cleanup(self, batch_limit: int, cutoff: datetime) -> int:
        deleted: int
        with (
            postgres_errors("cleanup interaction events"),
            self._postgres.connection() as conn,
        ):
            row = conn.execute(
                "SELECT interaction_events_cleanup(%s, %s)",
                (batch_limit, cutoff),
            ).fetchone()
            if row is None:
                raise PostgresError("cleanup interaction events: no row returned")
            deleted = int(row[0])
        return deleted
