from datetime import UTC, datetime, timedelta
from uuid import UUID, uuid4

import structlog

from ...models.interaction_events.interaction_events import InteractionEventStatus
from ...models.users.users import InteractionKind
from ...platform.postgres.errors import PostgresError
from ...platform.vector.errors import VectorStoreError
from .constants import (
    CONSUMER,
    MAX_CLEANUP_BATCH,
    MAX_LAST_ERROR_CHARS,
    MAX_RETENTION_DAYS,
    MIN_RETENTION_DAYS,
)
from .inputs import InteractionEventDependencies, InteractionOutcome

logger = structlog.get_logger(__name__)


def _truncate_error(error: str) -> str:
    return error[:MAX_LAST_ERROR_CHARS]


class InteractionEventServiceImpl:
    def __init__(self, dependencies: InteractionEventDependencies) -> None:
        self._events = dependencies.events
        self._recorder = dependencies.recorder
        self._lease = dependencies.lease

    def record_interaction(
        self, event_id: str, user_id: str, post_id: str, kind: InteractionKind
    ) -> InteractionOutcome:
        claim = self._claim(event_id, user_id, post_id, kind)
        if isinstance(claim, InteractionOutcome):
            return claim
        try:
            self._recorder.record(user_id, post_id, kind)
        except (PostgresError, VectorStoreError) as exc:
            self._mark_failed(event_id, claim, str(exc))
            raise
        return self._outcome_after(event_id, claim)

    def _mark_failed(self, event_id: str, claim: UUID, error: str) -> None:
        try:
            self._events.fail(CONSUMER, event_id, claim, _truncate_error(error))
        except PostgresError as exc:
            logger.warning(
                "interaction event fail bookkeeping failed",
                event_id=event_id,
                error=str(exc),
            )

    def _outcome_after(self, event_id: str, claim: UUID) -> InteractionOutcome:
        try:
            completed = self._events.complete(CONSUMER, event_id, claim)
        except PostgresError as exc:
            logger.warning(
                "interaction event completion bookkeeping failed",
                event_id=event_id,
                error=str(exc),
            )
            return InteractionOutcome.RECORDED
        return (
            InteractionOutcome.RECORDED if completed else InteractionOutcome.IN_PROGRESS
        )

    def cleanup(self, batch_limit: int, retention_days: int) -> int:
        if batch_limit < 1 or batch_limit > MAX_CLEANUP_BATCH:
            raise ValueError(f"batch_limit must be between 1 and {MAX_CLEANUP_BATCH}")
        if retention_days < MIN_RETENTION_DAYS or retention_days > MAX_RETENTION_DAYS:
            raise ValueError(
                f"retention_days must be between {MIN_RETENTION_DAYS} "
                f"and {MAX_RETENTION_DAYS}"
            )
        cutoff = datetime.now(UTC) - timedelta(days=retention_days)
        return self._events.cleanup(batch_limit, cutoff)

    def _claim(
        self,
        event_id: str,
        user_id: str,
        post_id: str,
        kind: InteractionKind,
    ) -> UUID | InteractionOutcome:
        token = uuid4()
        if self._events.create(CONSUMER, event_id, user_id, post_id, kind, token):
            return token
        row = self._events.get(CONSUMER, event_id)
        if row is None:
            return InteractionOutcome.IN_PROGRESS
        if row.user_id != user_id or row.post_id != post_id or row.kind != kind:
            raise ValueError("event_id already used for a different user, post or kind")
        if row.status is InteractionEventStatus.COMPLETED:
            return InteractionOutcome.DUPLICATE
        stale = (
            row.status is InteractionEventStatus.PROCESSING
            and datetime.now(UTC) - row.claimed_at >= self._lease
        )
        if row.status is InteractionEventStatus.FAILED or stale:
            new_token = uuid4()
            if self._events.reclaim(CONSUMER, event_id, row.claim_token, new_token):
                return new_token
        return InteractionOutcome.IN_PROGRESS
