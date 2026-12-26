from .models import (
    PostGenerationRequest,
    PostGenerationResponse,
    SummaryRequest,
    SummaryResponse,
    TagsRequest,
    TagsResponse,
)


def create_summary(request: SummaryRequest) -> SummaryResponse:
    return SummaryResponse(summary="dummy summary")


def create_tags(request: TagsRequest) -> TagsResponse:
    return TagsResponse(tags=["dummy"])


def generate_post(request: PostGenerationRequest) -> PostGenerationResponse:
    return PostGenerationResponse(
        title="dummy title",
        body="dummy body",
        summary="dummy summary",
        tags=["dummy"],
    )
