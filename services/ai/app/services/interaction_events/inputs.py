from dataclasses import dataclass
from datetime import timedelta
from enum import StrEnum
from typing import Protocol

from ...models.users.users import InteractionKind
from ...repository.interaction_events.interfaces import InteractionEventRepository


class InteractionOutcome(StrEnum):
    RECORDED = "RECORDED"
    DUPLICATE = "DUPLICATE"
    IN_PROGRESS = "IN_PROGRESS"


class InteractionRecorder(Protocol):
    def record(self, user_id: str, post_id: str, kind: InteractionKind) -> None: ...


@dataclass(frozen=True)
class InteractionEventDependencies:
    events: InteractionEventRepository
    recorder: InteractionRecorder
    lease: timedelta
