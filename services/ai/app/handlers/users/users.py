from fastapi import Header, Query, Request

from ...models.users.users import RecommendMode
from ...platform.db.errors import DbError
from ...platform.vector.errors import PostNotIndexedError, VectorStoreError
from ...services.interaction_events.inputs import InteractionOutcome
from ..utils.errors import (
    idempotency_store_unavailable,
    invalid_input,
    vector_store_unavailable,
)
from ..utils.provider import feed_provider, interaction_event_provider
from ..utils.validations import require_idempotency_key
from .dto import FeedResponse, InteractionRequest
from .errors import (
    interaction_in_progress,
    post_not_indexed,
    profile_store_unavailable,
)
from .validations import require_id


def record_interaction(
    user_id: str,
    request: InteractionRequest,
    http_request: Request,
    idempotency_key: str | None = Header(default=None, alias="Idempotency-Key"),
) -> dict[str, str]:
    event_id = require_idempotency_key(idempotency_key)
    clean_user_id = require_id(user_id, "user_id")
    clean_post_id = require_id(request.post_id, "post_id")
    try:
        outcome = interaction_event_provider(http_request).record_interaction(
            event_id, clean_user_id, clean_post_id, request.kind
        )
    except PostNotIndexedError as exc:
        raise post_not_indexed() from exc
    except DbError as exc:
        raise idempotency_store_unavailable() from exc
    except VectorStoreError as exc:
        raise vector_store_unavailable() from exc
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
    clean_user_id = require_id(user_id, "user_id")
    try:
        page = feed_provider(http_request).recommend(clean_user_id, mode, cursor, limit)
    except DbError as exc:
        raise profile_store_unavailable() from exc
    except VectorStoreError as exc:
        raise vector_store_unavailable() from exc
    except ValueError as exc:
        raise invalid_input(exc) from exc
    return FeedResponse(
        post_ids=page.post_ids,
        reasons=page.reasons,
        next_cursor=page.next_cursor,
        total=page.total,
    )
