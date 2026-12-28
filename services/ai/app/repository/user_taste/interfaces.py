from collections.abc import Sequence
from typing import Protocol

from ...models.user_taste.user_taste import UserTasteProfile


class UserTasteRepository(Protocol):
    def get(self, user_id: str) -> UserTasteProfile | None: ...

    def fold(
        self,
        user_id: str,
        post_id: str,
        post_dense: Sequence[float],
        post_tags: Sequence[str],
        weight: float,
    ) -> UserTasteProfile: ...
