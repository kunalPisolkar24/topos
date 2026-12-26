from datetime import datetime

from pydantic import BaseModel, Field


class IndexPostRequest(BaseModel):
    title: str = Field(min_length=1)
    body: str = Field(min_length=1)
    summary: str = ""
    tags: list[str] = Field(default_factory=list)
    created_at: datetime | None = None


class SearchRequest(BaseModel):
    query: str = Field(min_length=1)
    offset: int = Field(default=0, ge=0)
    limit: int = Field(default=10, ge=1, le=100)


class SearchResponse(BaseModel):
    post_ids: list[str]
    total: int


class RelatedResponse(BaseModel):
    post_ids: list[str]
    total: int
