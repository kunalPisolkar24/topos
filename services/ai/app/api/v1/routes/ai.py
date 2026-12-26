from fastapi import APIRouter

from ....handlers.ai import (
    chat_answer,
    create_summary,
    create_tags,
    delete_post,
    generate_post,
    index_post,
    recommend_feed,
    record_interaction,
    related_posts,
    search_posts,
)
from ....handlers.ai.models import (
    FeedResponse,
    PostGenerationResponse,
    RelatedResponse,
    SearchResponse,
    SummaryResponse,
    TagsResponse,
)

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
