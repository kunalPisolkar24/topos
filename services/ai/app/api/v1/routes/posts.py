from fastapi import APIRouter

from ....handlers.posts.dto import RelatedResponse, SearchResponse
from ....handlers.posts.posts import (
    delete_post,
    index_post,
    related_posts,
    search_posts,
)

router = APIRouter(prefix="/ai")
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
