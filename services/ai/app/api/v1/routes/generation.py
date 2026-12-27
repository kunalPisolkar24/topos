from fastapi import APIRouter

from ....handlers.generation.generation import (
    create_summary,
    create_tags,
    generate_post,
)
from ....models.generation.generation import (
    PostGenerationResponse,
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
