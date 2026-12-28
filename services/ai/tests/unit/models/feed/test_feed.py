import base64
import json

import pytest

from app.models.feed.feed import (
    FeedCursor,
    build_reasons,
    decode_feed_cursor,
    encode_feed_cursor,
)
from app.models.users.users import RecommendMode


def _raw(payload: object) -> str:
    return base64.urlsafe_b64encode(json.dumps(payload).encode()).decode().rstrip("=")


def test_cursor_round_trips() -> None:
    cursor = FeedCursor(score=0.75, post_id="post-1", mode=RecommendMode.FRESH)

    assert decode_feed_cursor(encode_feed_cursor(cursor)) == cursor


@pytest.mark.parametrize(
    "value",
    [
        "",
        "bogus",
        "!!!not-base64!!!",
        _raw(["score"]),
        _raw({"score": 0.5, "post_id": "post-1"}),
        _raw({"score": 0.5, "post_id": "post-1", "mode": "default", "extra": 1}),
        _raw({"score": "0.5", "post_id": "post-1", "mode": "default"}),
        _raw({"score": True, "post_id": "post-1", "mode": "default"}),
        _raw({"score": 0.5, "post_id": "  ", "mode": "default"}),
        _raw({"score": 0.5, "post_id": "post-1", "mode": "wild"}),
        _raw({"score": 0.5, "post_id": 7, "mode": "default"}),
    ],
)
def test_cursor_rejects_malformed_values(value: str) -> None:
    with pytest.raises(ValueError, match="invalid feed cursor"):
        decode_feed_cursor(value)


def test_reasons_pick_the_strongest_shared_tag() -> None:
    reasons = build_reasons(
        {"go": 2.0, "rust": 5.0},
        {"post-1": ("go", "rust"), "post-2": ("python",)},
    )

    assert reasons == {"post-1": "Because you engage with rust posts"}


def test_reasons_are_empty_without_overlap() -> None:
    assert build_reasons({}, {"post-1": ("go",)}) == {}
    assert build_reasons({"go": 1.0}, {}) == {}
