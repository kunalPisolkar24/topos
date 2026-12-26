from fastapi import Response

from ...models.posts import (
    IndexPostRequest,
    RelatedResponse,
    SearchRequest,
    SearchResponse,
)


def index_post(post_id: str, request: IndexPostRequest) -> dict[str, str]:
    return {}


def delete_post(post_id: str) -> Response:
    return Response(status_code=204)


def search_posts(request: SearchRequest) -> SearchResponse:
    post_ids = ["dummy-post-1", "dummy-post-2"]
    return SearchResponse(post_ids=post_ids, total=len(post_ids))


def related_posts(post_id: str) -> RelatedResponse:
    post_ids = ["dummy-related-1", "dummy-related-2", "dummy-related-3"]
    return RelatedResponse(post_ids=post_ids, total=len(post_ids))
