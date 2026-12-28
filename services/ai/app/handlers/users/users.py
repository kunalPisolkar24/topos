from fastapi import Header, Query, Request

from ...models.users.users import FeedResponse, InteractionRequest, RecommendMode
from ...platform.postgres.errors import PostgresError
from ...platform.vector.errors import PostNotIndexedError, VectorStoreError
from ...services.interaction_events.inputs import InteractionOutcome
from ..utils.provider import interaction_event_provider
from .errors import (
    idempotency_store_unavailable,
    interaction_in_progress,
    invalid_input,
    post_not_indexed,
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


def _required_id(value: str, field: str) -> str:
    trimmed = value.strip()
    if not trimmed:
        raise invalid_input(ValueError(f"{field} must not be empty"))
    return trimmed


def record_interaction(
    user_id: str,
    request: InteractionRequest,
    http_request: Request,
    idempotency_key: str | None = Header(default=None, alias="Idempotency-Key"),
) -> dict[str, str]:
    event_id = _event_id(idempotency_key)
    clean_user_id = _required_id(user_id, "user_id")
    clean_post_id = _required_id(request.post_id, "post_id")
    try:
        outcome = interaction_event_provider(http_request).record_interaction(
            event_id, clean_user_id, clean_post_id, request.kind
        )
    except PostNotIndexedError as exc:
        raise post_not_indexed() from exc
    except PostgresError as exc:
        raise idempotency_store_unavailable() from exc
    except VectorStoreError as exc:
        raise store_unavailable() from exc
    except ValueError as exc:
        raise invalid_input(exc) from exc
    if outcome is InteractionOutcome.IN_PROGRESS:
        raise interaction_in_progress()
    return {}


def recommend_feed(
    user_id: str,
    mode: RecommendMode = RecommendMode.DEFAULT,
    cursor: str | None = None,
    limit: int = Query(default=10, ge=1, le=100),
) -> FeedResponse:
    page = int(cursor) if cursor is not None and cursor.isdigit() else 0
    start = page * limit
    post_ids = [f"dummy-post-{start + index + 1}" for index in range(limit)]
    next_cursor = str(page + 1) if page == 0 else None
    total = len(post_ids) * (2 if next_cursor is not None else 1)
    reasons = {post_ids[0]: "dummy"} if post_ids else {}
    return FeedResponse(
        post_ids=post_ids,
        reasons=reasons,
        next_cursor=next_cursor,
        total=total,
    )
