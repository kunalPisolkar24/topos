import base64
import json

import pytest

from app.models.feed.errors import InvalidCursorError
from app.models.feed.feed import ExplorerCursor, FeedCursor
from app.models.feed.methods import (
    build_reasons,
    decode_explorer_cursor,
    decode_feed_cursor,
    encode_explorer_cursor,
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
    with pytest.raises(InvalidCursorError, match="invalid feed cursor"):
        decode_feed_cursor(value)


def test_explorer_cursor_round_trips() -> None:
    cursor = ExplorerCursor(
        seed=42,
        depth=8,
        exploit_score=0.75,
        exploit_post_id="post-1",
        explore_score=None,
        explore_post_id=None,
    )

    assert decode_explorer_cursor(encode_explorer_cursor(cursor)) == cursor


@pytest.mark.parametrize(
    "value",
    [
        "",
        "bogus",
        _raw(
            {
                "mode": "default",
                "seed": 1,
                "depth": 0,
                "exploit_score": None,
                "exploit_post_id": None,
                "explore_score": None,
                "explore_post_id": None,
            }
        ),
        _raw(
            {
                "mode": "explorer",
                "seed": -1,
                "depth": 0,
                "exploit_score": None,
                "exploit_post_id": None,
                "explore_score": None,
                "explore_post_id": None,
            }
        ),
        _raw(
            {
                "mode": "explorer",
                "seed": True,
                "depth": 0,
                "exploit_score": None,
                "exploit_post_id": None,
                "explore_score": None,
                "explore_post_id": None,
            }
        ),
        _raw(
            {
                "mode": "explorer",
                "seed": 1,
                "depth": -2,
                "exploit_score": None,
                "exploit_post_id": None,
                "explore_score": None,
                "explore_post_id": None,
            }
        ),
        _raw(
            {
                "mode": "explorer",
                "seed": 1,
                "depth": 0.5,
                "exploit_score": None,
                "exploit_post_id": None,
                "explore_score": None,
                "explore_post_id": None,
            }
        ),
        _raw(
            {
                "mode": "explorer",
                "seed": 1,
                "depth": 0,
                "exploit_score": 0.5,
                "exploit_post_id": None,
                "explore_score": None,
                "explore_post_id": None,
            }
        ),
        _raw(
            {
                "mode": "explorer",
                "seed": 1,
                "depth": 0,
                "exploit_score": None,
                "exploit_post_id": "post-1",
                "explore_score": None,
                "explore_post_id": None,
            }
        ),
        _raw(
            {
                "mode": "explorer",
                "seed": 1,
                "depth": 0,
                "exploit_score": "0.5",
                "exploit_post_id": "post-1",
                "explore_score": None,
                "explore_post_id": None,
            }
        ),
        _raw(
            {
                "mode": "explorer",
                "seed": 1,
                "depth": 0,
                "exploit_score": None,
                "exploit_post_id": None,
                "explore_score": None,
                "explore_post_id": None,
                "extra": 1,
            }
        ),
    ],
)
def test_explorer_cursor_rejects_malformed_values(value: str) -> None:
    with pytest.raises(InvalidCursorError, match="invalid feed cursor"):
        decode_explorer_cursor(value)


def test_reasons_pick_the_strongest_shared_tag() -> None:
    reasons = build_reasons(
        {"go": 2.0, "rust": 5.0},
        {"post-1": ("go", "rust"), "post-2": ("python",)},
    )

    assert reasons == {"post-1": "Because you engage with rust posts"}


def test_reasons_are_empty_without_overlap() -> None:
    assert build_reasons({}, {"post-1": ("go",)}) == {}
    assert build_reasons({"go": 1.0}, {}) == {}
