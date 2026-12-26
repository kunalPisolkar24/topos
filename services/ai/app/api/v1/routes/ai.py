from fastapi import APIRouter

from ....handlers.chat import chat_answer
from ....handlers.generation import create_summary, create_tags, generate_post
from ....handlers.posts import delete_post, index_post, related_posts, search_posts
from ....handlers.users import recommend_feed, record_interaction
from ....models.generation import PostGenerationResponse, SummaryResponse, TagsResponse
from ....models.posts import RelatedResponse, SearchResponse
from ....models.users import FeedResponse

router = APIRouter(prefix="/ai")
router.add_api_route(
    "/summary", create_summary, methods=["POST"], response_model=SummaryResponse
)
router.add_api_route(
    "/tags", create_tags, methods=["POST"], response_model=TagsResponse
)
router.add_api_route(
    "/posts/generate",
    generate_post,
    methods=["POST"],
    response_model=PostGenerationResponse,
)
router.add_api_route("/posts/{post_id}", index_post, methods=["PUT"])
router.add_api_route(
    "/posts/{post_id}", delete_post, methods=["DELETE"], status_code=204
)
router.add_api_route(
    "/search", search_posts, methods=["POST"], response_model=SearchResponse
)
router.add_api_route(
    "/posts/{post_id}/related",
    related_posts,
    methods=["GET"],
    response_model=RelatedResponse,
)
router.add_api_route("/chat", chat_answer, methods=["POST"])
router.add_api_route(
    "/users/{user_id}/interactions", record_interaction, methods=["POST"]
)
router.add_api_route(
    "/users/{user_id}/feed",
    recommend_feed,
    methods=["GET"],
    response_model=FeedResponse,
)
