from datetime import datetime
from enum import StrEnum

from pydantic import BaseModel, Field


class WritingAudience(StrEnum):
    BEGINNER = "beginner"
    PRACTITIONER = "practitioner"
    EXPERT = "expert"


class WritingTone(StrEnum):
    PROFESSIONAL = "professional"
    CONVERSATIONAL = "conversational"
    TECHNICAL = "technical"
    STORYTELLING = "storytelling"
    WITTY = "witty"
    MINIMAL = "minimal"


class WritingLength(StrEnum):
    QUICK = "quick"
    STANDARD = "standard"
    DEEP_DIVE = "deep_dive"


class WritingStructure(StrEnum):
    HOW_TO = "how_to"
    LISTICLE = "listicle"
    TUTORIAL = "tutorial"
    COMPARISON = "comparison"
    OPINION = "opinion"
    CASE_STUDY = "case_study"


class InteractionKind(StrEnum):
    VIEW = "view"
    LIKE = "like"
    SAVE = "save"


class RecommendMode(StrEnum):
    DEFAULT = "default"
    FRESH = "fresh"
    EXPLORER = "explorer"


class SummaryRequest(BaseModel):
    text: str = Field(min_length=1, max_length=5000)


class SummaryResponse(BaseModel):
    summary: str


class TagsRequest(BaseModel):
    title: str = Field(min_length=1, max_length=200)
    body: str = Field(min_length=1, max_length=5000)


class TagsResponse(BaseModel):
    tags: list[str]


class PostGenerationRequest(BaseModel):
    prompt: str = Field(min_length=1, max_length=5000)
    audience: WritingAudience | None = None
    tone: WritingTone | None = None
    length: WritingLength | None = None
    structure: WritingStructure | None = None
    keywords: str = Field(default="", max_length=500)
    key_points: str = Field(default="", max_length=2000)


class PostGenerationResponse(BaseModel):
    title: str
    body: str
    summary: str
    tags: list[str]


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


class ChatMessage(BaseModel):
    role: str = Field(min_length=1)
    content: str


class ChatRequest(BaseModel):
    query: str = Field(min_length=1)
    history: list[ChatMessage] = Field(default_factory=list)
    top_k: int | None = Field(default=None, ge=1, le=10)
    thread_id: str = ""


class ChatChunk(BaseModel):
    delta: str = ""
    done: bool = False
    cited_post_ids: list[str] = Field(default_factory=list)
    error: str = ""


class InteractionRequest(BaseModel):
    post_id: str = Field(min_length=1)
    kind: InteractionKind


class FeedResponse(BaseModel):
    post_ids: list[str]
    reasons: dict[str, str]
    next_cursor: str | None
    total: int
