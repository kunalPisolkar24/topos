from collections.abc import Iterator

from fastapi import Request
from fastapi.responses import StreamingResponse

from ...platform.embedding.errors import EmbeddingError
from ...platform.llm.errors import LLMError
from ...platform.vector.errors import VectorStoreError
from ...services.chat.inputs import ChatEvent
from ..utils.errors import invalid_input, llm_to_http_error
from ..utils.provider import chat_provider
from .dto import ChatChunk, ChatRequest, ChatResponse, to_input
from .errors import store_unavailable


def _frames(events: Iterator[ChatEvent]) -> Iterator[str]:
    for event in events:
        chunk = ChatChunk(
            delta=event.delta,
            done=event.done,
            cited_post_ids=event.cited_post_ids,
            error=event.error,
        )
        yield f"data: {chunk.model_dump_json()}\n\n"


def chat_answer(request: ChatRequest, http_request: Request) -> ChatResponse:
    try:
        result = chat_provider(http_request).answer(to_input(request))
    except ValueError as exc:
        raise invalid_input(exc) from exc
    except LLMError as exc:
        raise llm_to_http_error(exc) from exc
    except (EmbeddingError, VectorStoreError) as exc:
        raise store_unavailable() from exc
    return ChatResponse(content=result.content, cited_post_ids=result.cited_post_ids)


def chat_stream(request: ChatRequest, http_request: Request) -> StreamingResponse:
    try:
        events = chat_provider(http_request).stream_answer(to_input(request))
    except ValueError as exc:
        raise invalid_input(exc) from exc
    return StreamingResponse(_frames(events), media_type="text/event-stream")
