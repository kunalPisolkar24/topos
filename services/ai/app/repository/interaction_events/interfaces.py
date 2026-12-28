from datetime import datetime
from typing import Protocol
from uuid import UUID

from ...models.interaction_events.interaction_events import InteractionEvent
from ...models.users.users import InteractionKind


class InteractionEventRepository(Protocol):
    def create(
        self,
        consumer: str,
        event_id: str,
        user_id: str,
        post_id: str,
        kind: InteractionKind,
        claim_token: UUID,
    ) -> bool: ...

    def get(self, consumer: str, event_id: str) -> InteractionEvent | None: ...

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
