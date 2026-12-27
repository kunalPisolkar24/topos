from datetime import datetime
from typing import Protocol
from uuid import UUID

from ...models.post_index_events.post_index_events import (
    PostIndexEvent,
    PostIndexEventOperation,
)


class PostIndexEventRepository(Protocol):
    def create(
        self,
        consumer: str,
        event_id: str,
        post_id: str,
        operation: PostIndexEventOperation,
        claim_token: UUID,
    ) -> bool: ...

    def get(self, consumer: str, event_id: str) -> PostIndexEvent | None: ...

    def reclaim(
        self,
        consumer: str,
        event_id: str,
        expected_token: UUID,
        new_token: UUID,
    ) -> bool: ...

    def complete(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
    ) -> bool: ...

    def fail(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
        error: str,
    ) -> bool: ...

    def cleanup(self, batch_limit: int, cutoff: datetime) -> int: ...
