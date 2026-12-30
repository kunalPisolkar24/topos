from dataclasses import FrozenInstanceError
from datetime import UTC, datetime, timedelta, timezone

import pytest

from app.platform.vector.inputs import PostIndexInput


def test_defaults_and_trimming() -> None:
    before = datetime.now(UTC)
    post = PostIndexInput(post_id=" post-1 ", title=" a title ", body="a body")
    after = datetime.now(UTC)

    assert post.post_id == "post-1"
    assert post.title == "a title"
    assert post.summary == ""
    assert post.tags == ()
    assert post.created_at is not None
    assert before <= post.created_at <= after


@pytest.mark.parametrize("post_id", ["", "   "])
def test_a_blank_post_id_is_rejected(post_id: str) -> None:
    with pytest.raises(ValueError, match="post_id"):
        PostIndexInput(post_id=post_id, title="a title", body="a body")


@pytest.mark.parametrize("title", ["", "   "])
def test_a_blank_title_is_rejected(title: str) -> None:
    with pytest.raises(ValueError, match="title"):
        PostIndexInput(post_id="post-1", title=title, body="a body")


def test_tags_are_trimmed_deduped_and_blanks_dropped() -> None:
    post = PostIndexInput(
        post_id="post-1",
        title="a title",
        body="a body",
        tags=(" rust ", "python", "rust", "", "  "),
    )

    assert post.tags == ("rust", "python")


def test_a_naive_created_at_is_treated_as_utc() -> None:
    post = PostIndexInput(
        post_id="post-1",
        title="a title",
        body="a body",
        created_at=datetime(2026, 1, 1, 12, 0),
    )

    assert post.created_at == datetime(2026, 1, 1, 12, 0, tzinfo=UTC)


def test_an_aware_created_at_is_converted_to_utc() -> None:
    post = PostIndexInput(
        post_id="post-1",
        title="a title",
        body="a body",
        created_at=datetime(
            2026, 1, 1, 17, 30, tzinfo=timezone(timedelta(hours=5, minutes=30))
        ),
    )

    assert post.created_at == datetime(2026, 1, 1, 12, 0, tzinfo=UTC)


def test_the_input_is_frozen() -> None:
    post = PostIndexInput(post_id="post-1", title="a title", body="a body")

    with pytest.raises(FrozenInstanceError):
        setattr(post, "title", "other")  # noqa: B010
