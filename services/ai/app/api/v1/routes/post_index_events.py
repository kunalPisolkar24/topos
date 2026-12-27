from fastapi import APIRouter

from ....handlers.post_index_events.post_index_events import (
    cleanup_post_index_events,
)
from ....models.post_index_events.post_index_events import (
    CleanupPostIndexEventsResponse,
)

router = APIRouter(prefix="/ai")
router.add_api_route(
    "/post-index-events/cleanup",
    cleanup_post_index_events,
    methods=["POST"],
    response_model=CleanupPostIndexEventsResponse,
)
