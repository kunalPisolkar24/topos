from dataclasses import dataclass

from ...platform.vector.interfaces import PostIndex
from ...repository.user_taste.interfaces import UserTasteRepository


@dataclass(frozen=True)
class FeedPage:
    post_ids: list[str]
    reasons: dict[str, str]
    next_cursor: str | None
    total: int


@dataclass(frozen=True)
class FeedDependencies:
    profiles: UserTasteRepository
    post_index: PostIndex
    embedding_model: str
    vector_size: int
    default_recency_days: int
    fresh_recency_days: int
    window: int
    explorer_interval: int
