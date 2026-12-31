from pydantic import BaseModel, Field

from ...services.chat.inputs import ChatInput, HistoryTurn


class ChatMessage(BaseModel):
    role: str = Field(min_length=1, max_length=32)
    content: str = Field(max_length=12000)


class ChatRequest(BaseModel):
    query: str = Field(min_length=1, max_length=4000)
    history: list[ChatMessage] = Field(default_factory=list, max_length=50)
    top_k: int | None = Field(default=None, ge=1, le=10)
    thread_id: str = Field(default="", max_length=200)


class ChatResponse(BaseModel):
    content: str
    cited_post_ids: list[str] = Field(default_factory=list)


class ChatChunk(BaseModel):
    delta: str = ""
    done: bool = False
    cited_post_ids: list[str] = Field(default_factory=list)
    error: str = ""


def to_input(request: ChatRequest) -> ChatInput:
    return ChatInput(
        query=request.query,
        history=[
            HistoryTurn(role=message.role, content=message.content)
            for message in request.history
        ],
        top_k=request.top_k,
        thread_id=request.thread_id,
    )
