import uuid
from typing import Any

from ....embedding.interfaces import EmbeddedText
from ...inputs import PostIndexInput

DENSE_VECTOR = "dense"
SPARSE_VECTOR = "sparse"


def to_point_id(post_id: str) -> uuid.UUID:
    return uuid.uuid5(uuid.NAMESPACE_URL, post_id)


def to_vectors(embedded: EmbeddedText) -> dict[str, Any]:
    vectors: dict[str, Any] = {DENSE_VECTOR: embedded.dense}
    if embedded.sparse is not None:
        vectors[SPARSE_VECTOR] = embedded.sparse
    return vectors


def to_payload(post: PostIndexInput) -> dict[str, Any]:
    payload: dict[str, Any] = {
        "post_id": post.post_id,
        "tags": list(post.tags),
    }
    if post.created_at is not None:
        payload["created_at"] = post.created_at.isoformat()
    return payload
