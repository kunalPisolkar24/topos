from datetime import datetime
from typing import Any
from uuid import UUID

from ...models.interaction_events.interaction_events import (
    InteractionEvent,
    InteractionEventStatus,
)
from ...models.users.users import InteractionKind
from ...platform.db.interfaces import Db
from ...platform.db.utils.execute import execute_changed, execute_count, fetch_one


def _to_event(row: tuple[Any, ...]) -> InteractionEvent:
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
        return execute_changed(
            self._db,
            "create interaction event",
            "SELECT interaction_events_create(%s, %s, %s, %s, %s, %s)",
            (consumer, event_id, user_id, post_id, kind.value, claim_token),
        )

    def get(self, consumer: str, event_id: str) -> InteractionEvent | None:
        row = fetch_one(
            self._db,
            "get interaction event",
            "SELECT * FROM interaction_events_get(%s, %s)",
            (consumer, event_id),
        )
        return _to_event(row) if row is not None else None

    def reclaim(
        self,
        consumer: str,
        event_id: str,
        expected_token: UUID,
        new_token: UUID,
    ) -> bool:
        return execute_changed(
            self._db,
            "reclaim interaction event",
            "SELECT interaction_events_reclaim(%s, %s, %s, %s)",
            (consumer, event_id, expected_token, new_token),
        )

    def complete(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
    ) -> bool:
        return execute_changed(
            self._db,
            "complete interaction event",
            "SELECT interaction_events_complete(%s, %s, %s)",
            (consumer, event_id, claim_token),
        )

    def fail(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
        error: str,
    ) -> bool:
        return execute_changed(
            self._db,
            "fail interaction event",
            "SELECT interaction_events_fail(%s, %s, %s, %s)",
            (consumer, event_id, claim_token, error),
        )

    def cleanup(self, batch_limit: int, cutoff: datetime) -> int:
        return execute_count(
            self._db,
            "cleanup interaction events",
            "SELECT interaction_events_cleanup(%s, %s)",
            (batch_limit, cutoff),
        )
