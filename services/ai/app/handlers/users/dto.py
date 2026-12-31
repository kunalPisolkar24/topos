from pydantic import BaseModel, Field

from ...models.users.users import InteractionKind


class InteractionRequest(BaseModel):
    post_id: str = Field(min_length=1)
    kind: InteractionKind


class FeedResponse(BaseModel):
    post_ids: list[str]
    reasons: dict[str, str]
    next_cursor: str | None
    total: int
