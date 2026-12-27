from fastapi import Query

from ...models.users.users import FeedResponse, InteractionRequest, RecommendMode


def record_interaction(user_id: str, request: InteractionRequest) -> dict[str, str]:
    return {}


def recommend_feed(
    user_id: str,
    mode: RecommendMode = RecommendMode.DEFAULT,
    cursor: str | None = None,
    limit: int = Query(default=10, ge=1, le=100),
) -> FeedResponse:
    page = int(cursor) if cursor is not None and cursor.isdigit() else 0
    start = page * limit
    post_ids = [f"dummy-post-{start + index + 1}" for index in range(limit)]
    next_cursor = str(page + 1) if page == 0 else None
    total = len(post_ids) * (2 if next_cursor is not None else 1)
    reasons = {post_ids[0]: "dummy"} if post_ids else {}
    return FeedResponse(
        post_ids=post_ids,
        reasons=reasons,
        next_cursor=next_cursor,
        total=total,
    )
