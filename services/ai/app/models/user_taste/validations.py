from collections.abc import Sequence

from ..errors import ValidationError
from .user_taste import UserTasteProfile


def validate_fold_inputs(
    previous: UserTasteProfile | None,
    *,
    user_id: str,
    post_dense: Sequence[float],
    weight: float,
    tag_weight_cap: float,
    max_tags: int,
    seen_cap: int,
) -> None:
    if weight <= 0:
        raise ValidationError("weight", "must be positive")
    if not post_dense:
        raise ValidationError("post_dense", "must not be empty")
    if tag_weight_cap <= 0:
        raise ValidationError("tag_weight_cap", "must be positive")
    if max_tags < 1:
        raise ValidationError("max_tags", "must be at least 1")
    if seen_cap < 1:
        raise ValidationError("seen_cap", "must be at least 1")
    if previous is not None and previous.user_id != user_id:
        raise ValidationError("previous profile", "belongs to a different user")
