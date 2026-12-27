from dataclasses import dataclass
from datetime import timedelta
from enum import StrEnum

from ...platform.vector.interfaces import PostIndex
from ...repository.post_index_events.interfaces import PostIndexEventRepository


class PostIndexOutcome(StrEnum):
    INDEXED = "INDEXED"
    DUPLICATE = "DUPLICATE"
    IN_PROGRESS = "IN_PROGRESS"


@dataclass(frozen=True)
class PostIndexEventDependencies:
    events: PostIndexEventRepository
    post_index: PostIndex
    lease: timedelta
