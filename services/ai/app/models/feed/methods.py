import base64
import binascii
import json
from collections.abc import Mapping, Sequence

from ..users.users import RecommendMode
from .errors import InvalidCursorError
from .feed import ExplorerCursor, FeedCursor
from .validations import (
    validate_anchor,
    validate_explorer_mode,
    validate_non_negative_int,
    validate_post_id,
    validate_recommend_mode,
    validate_score,
)


def _loads(value: str, fields: set[str]) -> dict[str, object]:
    try:
        padded = value + "=" * (-len(value) % 4)
        raw = base64.b64decode(padded.encode(), altchars=b"-_", validate=True)
        payload = json.loads(raw)
    except (binascii.Error, ValueError) as exc:
        raise InvalidCursorError() from exc
    if not isinstance(payload, dict) or set(payload) != fields:
        raise InvalidCursorError()
    return payload


def encode_feed_cursor(cursor: FeedCursor) -> str:
    payload = json.dumps(
        {
            "score": cursor.score,
            "post_id": cursor.post_id,
            "mode": cursor.mode.value,
        },
        separators=(",", ":"),
        sort_keys=True,
    ).encode()
    return base64.urlsafe_b64encode(payload).decode().rstrip("=")


def decode_feed_cursor(value: str) -> FeedCursor:
    payload = _loads(value, {"score", "post_id", "mode"})
    return FeedCursor(
        score=validate_score(payload["score"]),
        post_id=validate_post_id(payload["post_id"]),
        mode=validate_recommend_mode(payload["mode"]),
    )


def encode_explorer_cursor(cursor: ExplorerCursor) -> str:
    payload = json.dumps(
        {
            "mode": RecommendMode.EXPLORER.value,
            "seed": cursor.seed,
            "depth": cursor.depth,
            "exploit_score": cursor.exploit_score,
            "exploit_post_id": cursor.exploit_post_id,
            "explore_score": cursor.explore_score,
            "explore_post_id": cursor.explore_post_id,
        },
        separators=(",", ":"),
        sort_keys=True,
    ).encode()
    return base64.urlsafe_b64encode(payload).decode().rstrip("=")


def decode_explorer_cursor(value: str) -> ExplorerCursor:
    payload = _loads(
        value,
        {
            "mode",
            "seed",
            "depth",
            "exploit_score",
            "exploit_post_id",
            "explore_score",
            "explore_post_id",
        },
    )
    validate_explorer_mode(payload["mode"])
    seed = validate_non_negative_int(payload["seed"])
    depth = validate_non_negative_int(payload["depth"])
    exploit_score, exploit_post_id = validate_anchor(
        payload["exploit_score"], payload["exploit_post_id"]
    )
    explore_score, explore_post_id = validate_anchor(
        payload["explore_score"], payload["explore_post_id"]
    )
    return ExplorerCursor(
        seed=seed,
        depth=depth,
        exploit_score=exploit_score,
        exploit_post_id=exploit_post_id,
        explore_score=explore_score,
        explore_post_id=explore_post_id,
    )


def build_reasons(
    tag_weights: Mapping[str, float],
    post_tags: Mapping[str, Sequence[str]],
) -> dict[str, str]:
    reasons: dict[str, str] = {}
    for post_id, tags in post_tags.items():
        shared = [tag for tag in tags if tag in tag_weights]
        if not shared:
            continue
        top = max(shared, key=lambda tag: tag_weights[tag])
        reasons[post_id] = f"Because you engage with {top} posts"
    return reasons
