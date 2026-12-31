from uuid import UUID, uuid4

from ...models.post_index_events.post_index_events import (
    PostIndexEventOperation,
    PostIndexEventStatus,
)
from ...platform.embedding.errors import EmbeddingError
from ...platform.vector.errors import VectorStoreError
from ...platform.vector.inputs import PostIndexInput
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
from .inputs import PostIndexEventDependencies, PostIndexOutcome


class PostIndexEventServiceImpl:
    def __init__(self, dependencies: PostIndexEventDependencies) -> None:
        self._events = dependencies.events
        self._post_index = dependencies.post_index
        self._lease = dependencies.lease

    def index_post(self, event_id: str, post: PostIndexInput) -> PostIndexOutcome:
        claim = self._claim(event_id, post.post_id, PostIndexEventOperation.INDEX)
        if isinstance(claim, PostIndexOutcome):
            return claim
        try:
            self._post_index.index_post(post)
        except (EmbeddingError, VectorStoreError) as exc:
            self._mark_failed(event_id, claim, str(exc))
            raise
        return self._outcome_after(event_id, claim)

    def delete_post(self, event_id: str, post_id: str) -> PostIndexOutcome:
        claim = self._claim(event_id, post_id, PostIndexEventOperation.DELETE)
        if isinstance(claim, PostIndexOutcome):
            return claim
        try:
            self._post_index.delete_post(post_id)
        except VectorStoreError as exc:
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
            label="post index event",
        )

    def _outcome_after(self, event_id: str, claim: UUID) -> PostIndexOutcome:
        completed = complete_safely(
            lambda: self._events.complete(CONSUMER, event_id, claim),
            event_id=event_id,
            label="post index event",
        )
        if completed is False:
            return PostIndexOutcome.IN_PROGRESS
        return PostIndexOutcome.INDEXED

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
        post_id: str,
        operation: PostIndexEventOperation,
    ) -> UUID | PostIndexOutcome:
        token = uuid4()
        if self._events.create(CONSUMER, event_id, post_id, operation, token):
            return token
        row = self._events.get(CONSUMER, event_id)
        if row is None:
            return PostIndexOutcome.IN_PROGRESS
        if row.post_id != post_id or row.operation != operation:
            raise ValueError("event_id already used for a different post or operation")
        if row.status is PostIndexEventStatus.COMPLETED:
            return PostIndexOutcome.DUPLICATE
        if should_reclaim(row.status, row.claimed_at, self._lease):
            new_token = uuid4()
            if self._events.reclaim(CONSUMER, event_id, row.claim_token, new_token):
                return new_token
        return PostIndexOutcome.IN_PROGRESS
