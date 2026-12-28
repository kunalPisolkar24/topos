from dataclasses import dataclass

from ...platform.vector.interfaces import PostIndex
from ...repository.user_taste.interfaces import UserTasteRepository


@dataclass(frozen=True)
class UserTasteDependencies:
    post_index: PostIndex
    profiles: UserTasteRepository
    view_weight: float
    like_weight: float
    save_weight: float
