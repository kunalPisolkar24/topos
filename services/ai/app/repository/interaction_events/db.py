from datetime import datetime
from uuid import UUID

from ...models.interaction_events.interaction_events import (
    InteractionEvent,
    InteractionEventStatus,
)
from ...models.users.users import InteractionKind
from ...platform.db.errors import db_errors
from ...platform.db.interfaces import Db
from ...platform.db.utils.row import changed, require_row


class DbInteractionEventRepository:
    def __init__(self, db: Db) -> None:
        self._db = db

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
            db_errors("create interaction event"),
            self._db.connection() as conn,
        ):
            row = conn.execute(
                "SELECT interaction_events_create(%s, %s, %s, %s, %s, %s)",
                (consumer, event_id, user_id, post_id, kind.value, claim_token),
            ).fetchone()
        return changed(row)

    def get(self, consumer: str, event_id: str) -> InteractionEvent | None:
        with (
            db_errors("get interaction event"),
            self._db.connection() as conn,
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
            db_errors("reclaim interaction event"),
            self._db.connection() as conn,
        ):
            row = conn.execute(
                "SELECT interaction_events_reclaim(%s, %s, %s, %s)",
                (consumer, event_id, expected_token, new_token),
            ).fetchone()
        return changed(row)

    def complete(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
    ) -> bool:
        with (
            db_errors("complete interaction event"),
            self._db.connection() as conn,
        ):
            row = conn.execute(
                "SELECT interaction_events_complete(%s, %s, %s)",
                (consumer, event_id, claim_token),
            ).fetchone()
        return changed(row)

    def fail(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
        error: str,
    ) -> bool:
        with (
            db_errors("fail interaction event"),
            self._db.connection() as conn,
        ):
            row = conn.execute(
                "SELECT interaction_events_fail(%s, %s, %s, %s)",
                (consumer, event_id, claim_token, error),
            ).fetchone()
        return changed(row)

    def cleanup(self, batch_limit: int, cutoff: datetime) -> int:
        deleted: int
        with (
            db_errors("cleanup interaction events"),
            self._db.connection() as conn,
        ):
            row = require_row(
                conn.execute(
                    "SELECT interaction_events_cleanup(%s, %s)",
                    (batch_limit, cutoff),
                ).fetchone(),
                "cleanup interaction events",
            )
            deleted = int(row[0])
        return deleted
