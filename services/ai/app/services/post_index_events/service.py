from datetime import UTC, datetime, timedelta
from uuid import UUID, uuid4

from ...models.post_index_events.post_index_events import (
    PostIndexEventOperation,
    PostIndexEventStatus,
)
from ...platform.embedding.errors import EmbeddingError
from ...platform.vector.errors import VectorStoreError
from ...platform.vector.inputs import PostIndexInput
from .constants import (
    CONSUMER,
    MAX_CLEANUP_BATCH,
    MAX_LAST_ERROR_CHARS,
    MAX_RETENTION_DAYS,
    MIN_RETENTION_DAYS,
)
from .inputs import PostIndexEventDependencies, PostIndexOutcome


def _truncate_error(error: str) -> str:
    return error[:MAX_LAST_ERROR_CHARS]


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
            self._events.fail(CONSUMER, event_id, claim, _truncate_error(str(exc)))
            raise
        outcome = PostIndexOutcome.INDEXED
        if not self._events.complete(CONSUMER, event_id, claim):
            outcome = PostIndexOutcome.IN_PROGRESS
        return outcome

    def delete_post(self, event_id: str, post_id: str) -> PostIndexOutcome:
        claim = self._claim(event_id, post_id, PostIndexEventOperation.DELETE)
        if isinstance(claim, PostIndexOutcome):
            return claim
        try:
            self._post_index.delete_post(post_id)
        except VectorStoreError as exc:
            self._events.fail(CONSUMER, event_id, claim, _truncate_error(str(exc)))
            raise
        outcome = PostIndexOutcome.INDEXED
        if not self._events.complete(CONSUMER, event_id, claim):
            outcome = PostIndexOutcome.IN_PROGRESS
        return outcome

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
        stale = (
            row.status is PostIndexEventStatus.PROCESSING
            and datetime.now(UTC) - row.claimed_at >= self._lease
        )
        if row.status is PostIndexEventStatus.FAILED or stale:
            new_token = uuid4()
            if self._events.reclaim(CONSUMER, event_id, row.claim_token, new_token):
                return new_token
        return PostIndexOutcome.IN_PROGRESS
