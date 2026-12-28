from typing import Protocol

from ...models.users.users import InteractionKind
from .inputs import InteractionOutcome


class InteractionEventService(Protocol):
    def record_interaction(
        self, event_id: str, user_id: str, post_id: str, kind: InteractionKind
    ) -> InteractionOutcome: ...

    def cleanup(self, batch_limit: int, retention_days: int) -> int: ...
