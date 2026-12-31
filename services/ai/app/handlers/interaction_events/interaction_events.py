from fastapi import Request

from ...platform.db.errors import DbError
from ..utils.errors import idempotency_store_unavailable, invalid_input
from ..utils.provider import interaction_event_provider
from .dto import CleanupInteractionEventsRequest, CleanupInteractionEventsResponse


def cleanup_interaction_events(
    request: CleanupInteractionEventsRequest, http_request: Request
) -> CleanupInteractionEventsResponse:
    try:
        deleted = interaction_event_provider(http_request).cleanup(
            request.batch_limit, request.retention_days
        )
    except ValueError as exc:
        raise invalid_input(exc) from exc
    except DbError as exc:
        raise idempotency_store_unavailable() from exc
    return CleanupInteractionEventsResponse(deleted=deleted)
