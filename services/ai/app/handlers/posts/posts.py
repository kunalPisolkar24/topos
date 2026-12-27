from fastapi import Header, Request, Response

from ...models.posts.posts import (
    IndexPostRequest,
    RelatedResponse,
    SearchRequest,
    SearchResponse,
)
from ...platform.embedding.errors import EmbeddingError
from ...platform.postgres.errors import PostgresError
from ...platform.vector.errors import VectorStoreError
from ...platform.vector.inputs import PostIndexInput
from ...services.post_index_events.inputs import PostIndexOutcome
from ..utils.provider import post_index_event_provider, post_index_provider
from .errors import (
    embedding_failed,
    idempotency_store_unavailable,
    indexing_in_progress,
    invalid_input,
    store_unavailable,
)

_MAX_IDEMPOTENCY_KEY_LENGTH = 255


def _event_id(idempotency_key: str | None) -> str:
    event_id = (idempotency_key or "").strip()
    if not event_id:
        raise invalid_input(ValueError("Idempotency-Key header is required"))
    if len(event_id) > _MAX_IDEMPOTENCY_KEY_LENGTH:
        raise invalid_input(ValueError("Idempotency-Key header is too long"))
    return event_id


def index_post(
    post_id: str,
    request: IndexPostRequest,
    http_request: Request,
    idempotency_key: str | None = Header(default=None, alias="Idempotency-Key"),
) -> dict[str, str]:
    event_id = _event_id(idempotency_key)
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
        outcome = post_index_event_provider(http_request).index_post(event_id, post)
    except EmbeddingError as exc:
        raise embedding_failed() from exc
    except VectorStoreError as exc:
        raise store_unavailable() from exc
    except PostgresError as exc:
        raise idempotency_store_unavailable() from exc
    except ValueError as exc:
        raise invalid_input(exc) from exc
    if outcome is PostIndexOutcome.IN_PROGRESS:
        raise indexing_in_progress()
    return {}


def delete_post(
    post_id: str,
    http_request: Request,
    idempotency_key: str | None = Header(default=None, alias="Idempotency-Key"),
) -> Response:
    event_id = _event_id(idempotency_key)
    try:
        outcome = post_index_event_provider(http_request).delete_post(event_id, post_id)
    except VectorStoreError as exc:
        raise store_unavailable() from exc
    except PostgresError as exc:
        raise idempotency_store_unavailable() from exc
    except ValueError as exc:
        raise invalid_input(exc) from exc
    if outcome is PostIndexOutcome.IN_PROGRESS:
        raise indexing_in_progress()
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
