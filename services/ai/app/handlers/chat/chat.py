from collections.abc import Iterator

from fastapi.responses import StreamingResponse

from ...models.chat.chat import ChatChunk, ChatRequest


def _frames() -> Iterator[str]:
    chunks = [
        ChatChunk(delta="dummy "),
        ChatChunk(delta="answer"),
        ChatChunk(done=True),
    ]
    for chunk in chunks:
        yield f"data: {chunk.model_dump_json()}\n\n"


def chat_answer(request: ChatRequest) -> StreamingResponse:
    return StreamingResponse(_frames(), media_type="text/event-stream")
