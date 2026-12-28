from fastapi import Header, Query, Request

from ...models.users.users import FeedResponse, InteractionRequest, RecommendMode
from ...platform.postgres.errors import PostgresError
from ...platform.vector.errors import PostNotIndexedError, VectorStoreError
from ...services.interaction_events.inputs import InteractionOutcome
from ..utils.provider import feed_provider, interaction_event_provider
from .errors import (
    idempotency_store_unavailable,
    interaction_in_progress,
    invalid_input,
    post_not_indexed,
    profile_store_unavailable,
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
    http_request: Request,
    mode: RecommendMode = RecommendMode.DEFAULT,
    cursor: str | None = None,
    limit: int = Query(default=10, ge=1, le=100),
) -> FeedResponse:
    clean_user_id = _required_id(user_id, "user_id")
    try:
        page = feed_provider(http_request).recommend(clean_user_id, mode, cursor, limit)
    except PostgresError as exc:
        raise profile_store_unavailable() from exc
    except VectorStoreError as exc:
        raise store_unavailable() from exc
    except ValueError as exc:
        raise invalid_input(exc) from exc
    return FeedResponse(
        post_ids=page.post_ids,
        reasons=page.reasons,
        next_cursor=page.next_cursor,
        total=page.total,
    )
