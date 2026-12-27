from fastapi import Request, Response

from ...models.posts.posts import (
    IndexPostRequest,
    RelatedResponse,
    SearchRequest,
    SearchResponse,
)
from ...platform.embedding.errors import EmbeddingError
from ...platform.vector.errors import VectorStoreError
from ...platform.vector.inputs import PostIndexInput
from ..utils.provider import post_index_provider
from .errors import embedding_failed, invalid_input, store_unavailable


def index_post(
    post_id: str, request: IndexPostRequest, http_request: Request
) -> dict[str, str]:
    try:
        post = PostIndexInput(
            post_id=post_id,
            title=request.title,
            body=request.body,
            summary=request.summary,
            tags=tuple(request.tags),
            created_at=request.created_at,
        )
    except ValueError as exc:
        raise invalid_input(exc) from exc
    try:
        post_index_provider(http_request).index_post(post)
    except EmbeddingError as exc:
        raise embedding_failed() from exc
    except VectorStoreError as exc:
        raise store_unavailable() from exc
    return {}


def delete_post(post_id: str, http_request: Request) -> Response:
    try:
        post_index_provider(http_request).delete_post(post_id)
    except VectorStoreError as exc:
        raise store_unavailable() from exc
    return Response(status_code=204)


def search_posts(request: SearchRequest, http_request: Request) -> SearchResponse:
    try:
        post_ids = post_index_provider(http_request).search(
            request.query, offset=request.offset, limit=request.limit
        )
    except EmbeddingError as exc:
        raise embedding_failed() from exc
    except VectorStoreError as exc:
        raise store_unavailable() from exc
    return SearchResponse(post_ids=post_ids, total=len(post_ids))


def related_posts(post_id: str, http_request: Request) -> RelatedResponse:
    try:
        post_ids = post_index_provider(http_request).related(post_id)
    except VectorStoreError as exc:
        raise store_unavailable() from exc
    return RelatedResponse(post_ids=post_ids, total=len(post_ids))
