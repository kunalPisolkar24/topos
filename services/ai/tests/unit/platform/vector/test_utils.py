import uuid
from datetime import UTC, datetime
from typing import Any

import pytest
from qdrant_client import models

from app.platform.embedding.interfaces import EmbeddedText
from app.platform.vector.adapters.utils.point import (
    chunk_hit,
    post_id_filter,
    to_payload,
    to_point_id,
    to_post_id,
    to_tags,
    to_vectors,
)
from app.platform.vector.errors import VectorStoreError, store_errors
from app.platform.vector.inputs import ChunkHit, PostChunk, PostIndexInput
from app.platform.vector.utils.text import chunk_embedding_text, embedding_text


def _post(**overrides: Any) -> PostIndexInput:
    fields: dict[str, Any] = {
        "post_id": "post-1",
        "title": "My Title",
        "body": "<p>Hello <b>world</b></p>",
        "summary": "A summary",
        "tags": ("rust", "python"),
        "created_at": datetime(2026, 1, 1, tzinfo=UTC),
    }
    fields.update(overrides)
    return PostIndexInput(**fields)


def test_embedding_text_joins_title_summary_and_cleaned_body() -> None:
    assert embedding_text(_post(), 8000) == "My Title A summary Hello world"


def test_embedding_text_skips_an_empty_summary() -> None:
    assert embedding_text(_post(summary=""), 8000) == "My Title Hello world"


def test_embedding_text_caps_at_max_chars() -> None:
    assert len(embedding_text(_post(), 10)) == 10


def test_to_point_id_is_deterministic() -> None:
    expected = uuid.uuid5(uuid.NAMESPACE_URL, "post-1")

    assert to_point_id("post-1") == expected
    assert to_point_id("post-1") == to_point_id("post-1")
    assert to_point_id("post-1") != to_point_id("post-2")


def test_to_vectors_with_and_without_sparse() -> None:
    sparse = models.SparseVector(indices=[1], values=[1.0])

    dense_only = to_vectors(EmbeddedText(dense=[0.1, 0.2]))
    with_sparse = to_vectors(EmbeddedText(dense=[0.1, 0.2], sparse=sparse))

    assert dense_only == {"dense": [0.1, 0.2]}
    assert with_sparse == {"dense": [0.1, 0.2], "sparse": sparse}


def test_to_payload_includes_created_at_when_present() -> None:
    assert to_payload(_post()) == {
        "post_id": "post-1",
        "tags": ["rust", "python"],
        "created_at": "2026-01-01T00:00:00+00:00",
    }


def test_to_payload_stamps_created_at_when_absent() -> None:
    payload = to_payload(_post(created_at=None))

    assert payload["post_id"] == "post-1"
    assert payload["tags"] == ["rust", "python"]
    assert "created_at" in payload


def test_store_errors_wraps_other_exceptions() -> None:
    with (
        pytest.raises(VectorStoreError, match="failed to index post 'post-1': boom"),
        store_errors("failed to index post 'post-1'"),
    ):
        raise RuntimeError("boom")


def test_store_errors_reraises_vector_store_errors_unwrapped() -> None:
    original = VectorStoreError("already a store error")

    with pytest.raises(VectorStoreError) as excinfo, store_errors("failed"):
        raise original

    assert excinfo.value is original


def test_store_errors_passes_through_on_success() -> None:
    with store_errors("anything"):
        pass


def test_chunk_embedding_text_includes_heading_when_present() -> None:
    chunk = PostChunk(heading="Intro", text="body text")

    assert chunk_embedding_text("My Title", chunk) == "My Title\nIntro\nbody text"
    assert (
        chunk_embedding_text("My Title", PostChunk(heading="", text="body text"))
        == "My Title\nbody text"
    )


def test_to_post_id_stringifies_and_defaults_to_none() -> None:
    assert to_post_id({"post_id": 123}) == "123"
    assert to_post_id({"post_id": "post-1"}) == "post-1"
    assert to_post_id({}) is None
    assert to_post_id({"post_id": None}) is None


def test_to_tags_stringifies_and_defaults_to_empty() -> None:
    assert to_tags({"tags": ["rust", 42]}) == ("rust", "42")
    assert to_tags({}) == ()
    assert to_tags({"tags": None}) == ()


def test_post_id_filter_matches_the_post_id_field() -> None:
    assert post_id_filter("post-1") == models.Filter(
        must=[
            models.FieldCondition(
                key="post_id",
                match=models.MatchValue(value="post-1"),
            )
        ]
    )


def test_chunk_hit_builds_hit_from_payload() -> None:
    hit = chunk_hit(
        {
            "post_id": "post-9",
            "title": "Nine",
            "heading": "Intro",
            "text": "chunk text",
            "chunk_index": "2",
        },
        0.75,
    )

    assert hit == ChunkHit(
        post_id="post-9",
        title="Nine",
        heading="Intro",
        text="chunk text",
        chunk_index=2,
        score=0.75,
    )


def test_chunk_hit_rejects_missing_fields_and_bad_index() -> None:
    assert chunk_hit({"text": "chunk text"}, 0.0) is None
    assert chunk_hit({"post_id": "post-9"}, 0.0) is None
    assert chunk_hit({"post_id": "post-9", "text": ""}, 0.0) is None

    hit = chunk_hit({"post_id": "post-9", "text": "x", "chunk_index": "bad"}, 0.0)

    assert hit is not None
    assert hit.chunk_index == 0
