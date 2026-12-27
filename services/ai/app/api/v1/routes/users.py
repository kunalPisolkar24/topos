from fastapi import APIRouter

from ....handlers.users.users import recommend_feed, record_interaction
from ....models.users.users import FeedResponse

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
