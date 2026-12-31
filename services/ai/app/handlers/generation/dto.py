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
