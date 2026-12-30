from datetime import datetime
from typing import Annotated

from pydantic import BaseModel, Field


class IndexPostRequest(BaseModel):
    title: str = Field(min_length=1, max_length=500)
    body: str = Field(min_length=1, max_length=100_000)
    summary: str = Field(default="", max_length=2000)
    tags: list[Annotated[str, Field(max_length=100)]] = Field(
        default_factory=list, max_length=50
    )
    created_at: datetime | None = None


class SearchRequest(BaseModel):
    query: str = Field(min_length=1, max_length=2000)
    offset: int = Field(default=0, ge=0)
    limit: int = Field(default=10, ge=1, le=100)


class SearchResponse(BaseModel):
    post_ids: list[str]
    total: int


class RelatedResponse(BaseModel):
    post_ids: list[str]
    total: int
