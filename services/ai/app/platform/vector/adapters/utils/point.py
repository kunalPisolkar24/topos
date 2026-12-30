import uuid
from typing import Any

from qdrant_client import models

from ....embedding.interfaces import EmbeddedText
from ...inputs import ChunkHit, PostChunk, PostIndexInput

DENSE_VECTOR = "dense"
SPARSE_VECTOR = "sparse"
CHUNK_PAYLOAD_FIELDS = ["post_id", "title", "heading", "text", "chunk_index"]


def to_point_id(post_id: str) -> uuid.UUID:
    return uuid.uuid5(uuid.NAMESPACE_URL, post_id)


def to_vectors(embedded: EmbeddedText) -> dict[str, Any]:
    vectors: dict[str, Any] = {DENSE_VECTOR: embedded.dense}
    if embedded.sparse is not None:
        vectors[SPARSE_VECTOR] = embedded.sparse
    return vectors


def to_chunk_point_id(post_id: str, index: int) -> uuid.UUID:
    return uuid.uuid5(uuid.NAMESPACE_URL, f"{post_id}#chunk:{index}")


def to_chunk_payload(
    post: PostIndexInput, chunk: PostChunk, index: int
) -> dict[str, Any]:
    return {
        "post_id": post.post_id,
        "title": post.title,
        "heading": chunk.heading,
        "text": chunk.text,
        "chunk_index": index,
    }


def to_payload(post: PostIndexInput) -> dict[str, Any]:
    payload: dict[str, Any] = {
        "post_id": post.post_id,
        "tags": list(post.tags),
    }
    if post.created_at is not None:
        payload["created_at"] = post.created_at.isoformat()
    return payload


def post_id_filter(post_id: str) -> models.Filter:
    return models.Filter(
        must=[
            models.FieldCondition(
                key="post_id",
                match=models.MatchValue(value=post_id),
            )
        ]
    )


def to_post_id(payload: dict[str, Any]) -> str | None:
    post_id = payload.get("post_id")
    if post_id is None:
        return None
    return str(post_id)


def to_tags(payload: dict[str, Any]) -> tuple[str, ...]:
    return tuple(str(tag) for tag in payload.get("tags") or [])


def chunk_hit(payload: dict[str, Any], score: float) -> ChunkHit | None:
    post_id = to_post_id(payload)
    text = payload.get("text")
    if post_id is None or not text:
        return None
    try:
        chunk_index = int(payload.get("chunk_index") or 0)
    except (TypeError, ValueError):
        chunk_index = 0
    return ChunkHit(
        post_id=post_id,
        title=str(payload.get("title") or ""),
        heading=str(payload.get("heading") or ""),
        text=str(text),
        chunk_index=chunk_index,
        score=score,
    )
