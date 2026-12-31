from ...models.users.users import InteractionKind
from ...platform.vector.errors import PostNotIndexedError
from .inputs import UserTasteDependencies


class UserTasteRecorder:
    def __init__(self, dependencies: UserTasteDependencies) -> None:
        self._post_index = dependencies.post_index
        self._profiles = dependencies.profiles
        self._view_weight = dependencies.view_weight
        self._like_weight = dependencies.like_weight
        self._save_weight = dependencies.save_weight

    def record(self, user_id: str, post_id: str, kind: InteractionKind) -> None:
        indexed = self._post_index.get_post_vector(post_id)
        if indexed is None:
            raise PostNotIndexedError(f"post {post_id!r} is not indexed")
        self._profiles.fold(
            user_id,
            post_id,
            indexed.dense,
            indexed.tags,
            self._weight(kind),
        )

    def _weight(self, kind: InteractionKind) -> float:
        match kind:
            case InteractionKind.VIEW:
                return self._view_weight
            case InteractionKind.LIKE:
                return self._like_weight
            case InteractionKind.SAVE:
                return self._save_weight
        raise ValueError(f"unsupported interaction kind: {kind}")
