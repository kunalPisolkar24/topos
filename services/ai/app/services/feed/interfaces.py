from typing import Protocol

from ...models.users.users import RecommendMode
from .inputs import FeedPage


class FeedService(Protocol):
    def recommend(
        self,
        user_id: str,
        mode: RecommendMode,
        cursor: str | None,
        limit: int,
    ) -> FeedPage: ...
