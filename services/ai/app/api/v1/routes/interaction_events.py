from fastapi import APIRouter

from ....handlers.interaction_events.interaction_events import (
    cleanup_interaction_events,
)
from ....models.interaction_events.interaction_events import (
    CleanupInteractionEventsResponse,
)

router = APIRouter(prefix="/ai")
router.add_api_route(
    "/interaction-events/cleanup",
    cleanup_interaction_events,
    methods=["POST"],
    response_model=CleanupInteractionEventsResponse,
)
