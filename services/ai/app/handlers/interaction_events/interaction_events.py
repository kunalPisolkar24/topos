from fastapi import Request

from ...models.interaction_events.interaction_events import (
    CleanupInteractionEventsRequest,
    CleanupInteractionEventsResponse,
)
from ...platform.postgres.errors import PostgresError
from ..utils.provider import interaction_event_provider
from .errors import idempotency_store_unavailable, invalid_input


def cleanup_interaction_events(
    request: CleanupInteractionEventsRequest, http_request: Request
) -> CleanupInteractionEventsResponse:
    try:
        deleted = interaction_event_provider(http_request).cleanup(
            request.batch_limit, request.retention_days
        )
    except ValueError as exc:
        raise invalid_input(exc) from exc
    except PostgresError as exc:
        raise idempotency_store_unavailable() from exc
    return CleanupInteractionEventsResponse(deleted=deleted)
