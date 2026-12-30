import math

from ..users.users import RecommendMode
from .errors import InvalidCursorError


def validate_score(value: object) -> float:
    if (
        isinstance(value, bool)
        or not isinstance(value, (int, float))
        or not math.isfinite(float(value))
    ):
        raise InvalidCursorError()
    return float(value)


def validate_post_id(value: object) -> str:
    if not isinstance(value, str) or not value.strip():
        raise InvalidCursorError()
    return value


def validate_anchor(
    score: object, post_id: object
) -> tuple[float, str] | tuple[None, None]:
    if score is None and post_id is None:
        return None, None
    return validate_score(score), validate_post_id(post_id)


def validate_recommend_mode(value: object) -> RecommendMode:
    try:
        return RecommendMode(value)
    except (TypeError, ValueError) as exc:
        raise InvalidCursorError() from exc


def validate_explorer_mode(value: object) -> None:
    if value != RecommendMode.EXPLORER.value:
        raise InvalidCursorError()


def validate_non_negative_int(value: object) -> int:
    if isinstance(value, bool) or not isinstance(value, int) or value < 0:
        raise InvalidCursorError()
    return value
