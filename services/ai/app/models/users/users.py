from enum import StrEnum

from pydantic import BaseModel, Field


class InteractionKind(StrEnum):
    VIEW = "view"
    LIKE = "like"
    SAVE = "save"


class RecommendMode(StrEnum):
    DEFAULT = "default"
    FRESH = "fresh"
    EXPLORER = "explorer"


class InteractionRequest(BaseModel):
    post_id: str = Field(min_length=1)
    kind: InteractionKind


class FeedResponse(BaseModel):
    post_ids: list[str]
    reasons: dict[str, str]
    next_cursor: str | None
    total: int
