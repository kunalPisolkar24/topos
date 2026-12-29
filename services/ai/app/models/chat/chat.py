from pydantic import BaseModel, Field


class ChatMessage(BaseModel):
    role: str = Field(min_length=1)
    content: str


class ChatRequest(BaseModel):
    query: str = Field(min_length=1)
    history: list[ChatMessage] = Field(default_factory=list)
    top_k: int | None = Field(default=None, ge=1, le=10)
    thread_id: str = ""


class ChatResponse(BaseModel):
    content: str
    cited_post_ids: list[str] = Field(default_factory=list)


class ChatChunk(BaseModel):
    delta: str = ""
    done: bool = False
    cited_post_ids: list[str] = Field(default_factory=list)
    error: str = ""
