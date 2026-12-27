from fastapi import Request

from ...models.post_index_events.post_index_events import (
    CleanupPostIndexEventsRequest,
    CleanupPostIndexEventsResponse,
)
from ...platform.postgres.errors import PostgresError
from ..utils.provider import post_index_event_provider
from .errors import idempotency_store_unavailable, invalid_input


def cleanup_post_index_events(
    request: CleanupPostIndexEventsRequest, http_request: Request
) -> CleanupPostIndexEventsResponse:
    try:
        deleted = post_index_event_provider(http_request).cleanup(
            request.batch_limit, request.retention_days
        )
    except ValueError as exc:
        raise invalid_input(exc) from exc
    except PostgresError as exc:
        raise idempotency_store_unavailable() from exc
    return CleanupPostIndexEventsResponse(deleted=deleted)
