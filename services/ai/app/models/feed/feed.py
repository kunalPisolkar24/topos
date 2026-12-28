import base64
import binascii
import json
import math
from collections.abc import Mapping, Sequence
from dataclasses import dataclass

from ..users.users import RecommendMode


@dataclass(frozen=True)
class FeedCursor:
    score: float
    post_id: str
    mode: RecommendMode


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
    try:
        padded = value + "=" * (-len(value) % 4)
        raw = base64.b64decode(padded.encode(), altchars=b"-_", validate=True)
        payload = json.loads(raw)
    except (binascii.Error, ValueError) as exc:
        raise ValueError("invalid feed cursor") from exc
    if not isinstance(payload, dict) or set(payload) != {"score", "post_id", "mode"}:
        raise ValueError("invalid feed cursor")
    score = payload["score"]
    post_id = payload["post_id"]
    if (
        isinstance(score, bool)
        or not isinstance(score, (int, float))
        or not math.isfinite(float(score))
        or not isinstance(post_id, str)
        or not post_id.strip()
    ):
        raise ValueError("invalid feed cursor")
    try:
        mode = RecommendMode(payload["mode"])
    except ValueError as exc:
        raise ValueError("invalid feed cursor") from exc
    return FeedCursor(score=float(score), post_id=post_id, mode=mode)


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
