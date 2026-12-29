import pytest

from app.platform.vector.inputs import PostChunk
from app.platform.vector.utils.chunk import split_post_chunks


def test_short_post_is_a_single_chunk() -> None:
    chunks = split_post_chunks(
        "<p>Hello <b>world</b></p>", target_chars=1000, max_chunks=20
    )
    assert chunks == [PostChunk(heading="", text="Hello world")]


def test_headings_are_tracked_and_flush_chunks() -> None:
    chunks = split_post_chunks(
        "<h2>Intro</h2><p>Alpha text.</p><h2>Deep</h2><p>Beta text.</p>",
        target_chars=1000,
        max_chunks=20,
    )
    assert chunks == [
        PostChunk(heading="Intro", text="Alpha text."),
        PostChunk(heading="Deep", text="Beta text."),
    ]


def test_blocks_under_one_heading_accumulate() -> None:
    chunks = split_post_chunks(
        "<h2>Intro</h2><p>First.</p><p>Second.</p>",
        target_chars=1000,
        max_chunks=20,
    )
    assert chunks == [PostChunk(heading="Intro", text="First. Second.")]


def test_hidden_tags_are_excluded() -> None:
    chunks = split_post_chunks(
        "<p>Visible</p><script>secret()</script><style>.x{}</style><p>After</p>",
        target_chars=1000,
        max_chunks=20,
    )
    assert chunks == [PostChunk(heading="", text="Visible After")]


def test_paragraphs_split_at_target_size() -> None:
    chunks = split_post_chunks(
        "<p>aaaa bbbb</p><p>cccc dddd</p><p>eeee ffff</p>",
        target_chars=20,
        max_chunks=20,
    )
    assert chunks == [
        PostChunk(heading="", text="aaaa bbbb cccc dddd"),
        PostChunk(heading="", text="eeee ffff"),
    ]


def test_long_block_splits_at_sentence_boundaries() -> None:
    chunks = split_post_chunks(
        "<p>One sentence here. Two sentence here. Three sentence here.</p>",
        target_chars=40,
        max_chunks=20,
    )
    assert chunks == [
        PostChunk(heading="", text="One sentence here. Two sentence here."),
        PostChunk(heading="", text="Three sentence here."),
    ]


def test_oversized_sentence_hard_splits() -> None:
    chunks = split_post_chunks(f"<p>{'x' * 50}</p>", target_chars=20, max_chunks=20)
    assert [len(chunk.text) for chunk in chunks] == [20, 20, 10]


def test_tiny_trailing_chunk_merges_into_previous() -> None:
    chunks = split_post_chunks(
        f"<p>{'a' * 38}</p><p>bbbbb</p>", target_chars=40, max_chunks=20
    )
    assert chunks == [PostChunk(heading="", text=f"{'a' * 38} bbbbb")]


def test_max_chunks_merges_the_tail() -> None:
    chunks = split_post_chunks(
        "<p>aaaa bbbb</p><p>cccc dddd</p><p>eeee ffff</p><p>gggg hhhh</p>",
        target_chars=10,
        max_chunks=2,
    )
    assert chunks == [
        PostChunk(heading="", text="aaaa bbbb"),
        PostChunk(heading="", text="cccc dddd eeee ffff gggg hhhh"),
    ]


@pytest.mark.parametrize("body", ["", "   ", "<script>only()</script>"])
def test_body_without_text_has_no_chunks(body: str) -> None:
    assert split_post_chunks(body, target_chars=1000, max_chunks=20) == []


def test_invalid_limits_raise() -> None:
    with pytest.raises(ValueError, match="target_chars"):
        split_post_chunks("<p>x</p>", target_chars=0, max_chunks=20)
    with pytest.raises(ValueError, match="max_chunks"):
        split_post_chunks("<p>x</p>", target_chars=1000, max_chunks=0)
