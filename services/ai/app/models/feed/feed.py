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


def _loads(value: str, fields: set[str]) -> dict[str, object]:
    try:
        padded = value + "=" * (-len(value) % 4)
        raw = base64.b64decode(padded.encode(), altchars=b"-_", validate=True)
        payload = json.loads(raw)
    except (binascii.Error, ValueError) as exc:
        raise ValueError("invalid feed cursor") from exc
    if not isinstance(payload, dict) or set(payload) != fields:
        raise ValueError("invalid feed cursor")
    return payload


def _valid_score(value: object) -> float:
    if (
        isinstance(value, bool)
        or not isinstance(value, (int, float))
        or not math.isfinite(float(value))
    ):
        raise ValueError("invalid feed cursor")
    return float(value)


def _valid_post_id(value: object) -> str:
    if not isinstance(value, str) or not value.strip():
        raise ValueError("invalid feed cursor")
    return value


def _valid_anchor(
    score: object, post_id: object
) -> tuple[float, str] | tuple[None, None]:
    if score is None and post_id is None:
        return None, None
    return _valid_score(score), _valid_post_id(post_id)


def decode_feed_cursor(value: str) -> FeedCursor:
    payload = _loads(value, {"score", "post_id", "mode"})
    try:
        mode = RecommendMode(payload["mode"])
    except (TypeError, ValueError) as exc:
        raise ValueError("invalid feed cursor") from exc
    return FeedCursor(
        score=_valid_score(payload["score"]),
        post_id=_valid_post_id(payload["post_id"]),
        mode=mode,
    )


@dataclass(frozen=True)
class ExplorerCursor:
    seed: int
    depth: int
    exploit_score: float | None
    exploit_post_id: str | None
    explore_score: float | None
    explore_post_id: str | None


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
    seed = payload["seed"]
    depth = payload["depth"]
    if (
        payload["mode"] != RecommendMode.EXPLORER.value
        or isinstance(seed, bool)
        or not isinstance(seed, int)
        or seed < 0
        or isinstance(depth, bool)
        or not isinstance(depth, int)
        or depth < 0
    ):
        raise ValueError("invalid feed cursor")
    exploit_score, exploit_post_id = _valid_anchor(
        payload["exploit_score"], payload["exploit_post_id"]
    )
    explore_score, explore_post_id = _valid_anchor(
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
