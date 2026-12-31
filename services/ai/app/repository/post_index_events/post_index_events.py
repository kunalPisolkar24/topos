from datetime import datetime
from typing import Any
from uuid import UUID

from ...models.post_index_events.post_index_events import (
    PostIndexEvent,
    PostIndexEventOperation,
    PostIndexEventStatus,
)
from ...platform.db.interfaces import Db
from ...platform.db.utils.execute import execute_changed, execute_count, fetch_one


def _to_event(row: tuple[Any, ...]) -> PostIndexEvent:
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


class DbPostIndexEventRepository:
    def __init__(self, db: Db) -> None:
        self._db = db

    def create(
        self,
        consumer: str,
        event_id: str,
        post_id: str,
        operation: PostIndexEventOperation,
        claim_token: UUID,
    ) -> bool:
        return execute_changed(
            self._db,
            "create post index event",
            "SELECT post_index_events_create(%s, %s, %s, %s, %s)",
            (consumer, event_id, post_id, operation.value, claim_token),
        )

    def get(self, consumer: str, event_id: str) -> PostIndexEvent | None:
        row = fetch_one(
            self._db,
            "get post index event",
            "SELECT * FROM post_index_events_get(%s, %s)",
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
            "reclaim post index event",
            "SELECT post_index_events_reclaim(%s, %s, %s, %s)",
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
            "complete post index event",
            "SELECT post_index_events_complete(%s, %s, %s)",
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
            "fail post index event",
            "SELECT post_index_events_fail(%s, %s, %s, %s)",
            (consumer, event_id, claim_token, error),
        )

    def cleanup(self, batch_limit: int, cutoff: datetime) -> int:
        return execute_count(
            self._db,
            "cleanup post index events",
            "SELECT post_index_events_cleanup(%s, %s)",
            (batch_limit, cutoff),
        )
