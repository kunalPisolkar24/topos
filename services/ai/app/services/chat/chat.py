import time
from collections.abc import Iterator

import structlog

from ...platform.embedding.errors import EmbeddingError
from ...platform.llm.errors import LLMError, LLMUnavailableError
from ...platform.vector.errors import VectorStoreError
from .graph import build_chat_graph
from .inputs import ChatDependencies, ChatEvent, ChatInput, ChatResult, ChatState
from .utils.tracing import chat_trace_config
from .validations import normalize_history, require_query

logger = structlog.get_logger(__name__)


class ChatServiceImpl:
    def __init__(self, dependencies: ChatDependencies) -> None:
        self._dependencies = dependencies
        self._graph = build_chat_graph(dependencies)

    def answer(self, request: ChatInput) -> ChatResult:
        parts: list[str] = []
        cited: list[str] = []
        for event in self.stream_answer(request):
            if event.error:
                if event.error_exc is not None:
                    raise event.error_exc
                raise LLMUnavailableError("chat generation failed")
            if event.delta:
                parts.append(event.delta)
            if event.done:
                cited = event.cited_post_ids
        return ChatResult(content="".join(parts), cited_post_ids=cited)

    def stream_answer(self, request: ChatInput) -> Iterator[ChatEvent]:
        state = self._initial_state(request)
        return self._stream(state)

    def _stream(self, state: ChatState) -> Iterator[ChatEvent]:
        cited: list[str] = []
        try:
            for payload in self._graph.stream(
                state,
                stream_mode="custom",
                config=chat_trace_config(
                    self._dependencies.langsmith_client,
                    self._dependencies.langsmith_project,
                    state["thread_id"],
                ),
            ):
                if isinstance(payload, str):
                    yield ChatEvent(delta=payload)
                elif isinstance(payload, dict):
                    raw = payload.get("cited_post_ids")
                    if isinstance(raw, list):
                        cited = [str(post_id) for post_id in raw]
        except (LLMError, EmbeddingError, VectorStoreError) as exc:
            logger.warning(
                "chat generation failed",
                thread_id=state["thread_id"],
                error=str(exc),
            )
            yield ChatEvent(error="chat generation failed", error_exc=exc)
        yield ChatEvent(done=True, cited_post_ids=cited)

    def _initial_state(self, request: ChatInput) -> ChatState:
        query = require_query(request)
        summary, turns = normalize_history(
            request.history,
            max_chars=self._dependencies.max_history_chars,
            max_turns=self._dependencies.max_history_turns,
        )
        top_k = (
            request.top_k
            if request.top_k is not None
            else self._dependencies.top_k_default
        )
        return {
            "query": query,
            "thread_id": request.thread_id,
            "top_k": min(max(top_k, 1), 10),
            "summary": summary,
            "history": turns,
            "rewritten_query": "",
            "posts": [],
            "retrieval_rounds": 0,
            "judge_relevant": None,
            "judge_post_count": 0,
            "tool_calls_made": 0,
            "answer": "",
            "cited_post_ids": [],
            "deadline_at": time.monotonic() + self._dependencies.deadline_seconds,
        }
