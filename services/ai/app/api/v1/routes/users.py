from fastapi import APIRouter

from ....handlers.users.dto import FeedResponse
from ....handlers.users.users import recommend_feed, record_interaction

router = APIRouter(prefix="/ai")
router.add_api_route(
    "/users/{user_id}/interactions", record_interaction, methods=["POST"]
)
router.add_api_route(
    "/users/{user_id}/feed",
    recommend_feed,
    methods=["GET"],
    response_model=FeedResponse,
)
