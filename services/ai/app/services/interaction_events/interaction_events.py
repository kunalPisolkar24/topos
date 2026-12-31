from uuid import UUID, uuid4

from ...models.interaction_events.interaction_events import InteractionEventStatus
from ...models.users.users import InteractionKind
from ...platform.db.errors import DbError
from ...platform.vector.errors import VectorStoreError
from ..utils.errors import truncate_error
from ..utils.lifecycle import (
    cleanup_cutoff,
    complete_safely,
    mark_failed_safely,
    should_reclaim,
)
from .constants import (
    CONSUMER,
    MAX_CLEANUP_BATCH,
    MAX_LAST_ERROR_CHARS,
    MAX_RETENTION_DAYS,
    MIN_RETENTION_DAYS,
)
from .inputs import InteractionEventDependencies, InteractionOutcome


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
        except (DbError, VectorStoreError) as exc:
            self._mark_failed(event_id, claim, str(exc))
            raise
        return self._outcome_after(event_id, claim)

    def _mark_failed(self, event_id: str, claim: UUID, error: str) -> None:
        mark_failed_safely(
            lambda: self._events.fail(
                CONSUMER,
                event_id,
                claim,
                truncate_error(error, MAX_LAST_ERROR_CHARS),
            ),
            event_id=event_id,
            label="interaction event",
        )

    def _outcome_after(self, event_id: str, claim: UUID) -> InteractionOutcome:
        completed = complete_safely(
            lambda: self._events.complete(CONSUMER, event_id, claim),
            event_id=event_id,
            label="interaction event",
        )
        if completed is False:
            return InteractionOutcome.IN_PROGRESS
        return InteractionOutcome.RECORDED

    def cleanup(self, batch_limit: int, retention_days: int) -> int:
        cutoff = cleanup_cutoff(
            batch_limit,
            retention_days,
            max_batch_limit=MAX_CLEANUP_BATCH,
            min_retention_days=MIN_RETENTION_DAYS,
            max_retention_days=MAX_RETENTION_DAYS,
        )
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
        if should_reclaim(row.status, row.claimed_at, self._lease):
            new_token = uuid4()
            if self._events.reclaim(CONSUMER, event_id, row.claim_token, new_token):
                return new_token
        return InteractionOutcome.IN_PROGRESS
