import time
from collections.abc import Iterator, Sequence

import structlog

from ..adapters.interfaces import LLMAdapter
from ..errors import LLMOutputError
from ..interfaces import ToolReply, ToolSpec, TurnMessage
from ..utils.validate import ensure_text

logger = structlog.get_logger(__name__)


class BedrockStrategy:
    def __init__(self, adapter: LLMAdapter, *, model_id: str) -> None:
        self._adapter = adapter
        self._model_id = model_id

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str:
        start = time.perf_counter()
        completion = self._adapter.complete(
            system, user, max_tokens=max_tokens, temperature=temperature
        )
        ensure_text(completion.text)
        logger.info(
            "llm completion",
            provider="bedrock",
            model=self._model_id,
            stop_reason=completion.stop_reason,
            input_tokens=completion.input_tokens,
            output_tokens=completion.output_tokens,
            latency_ms=round((time.perf_counter() - start) * 1000),
        )
        return completion.text

    def stream(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Iterator[str]:
        start = time.perf_counter()
        parts: list[str] = []
        stop_reason = ""
        input_tokens: int | None = None
        output_tokens: int | None = None
        finished = False
        try:
            for event in self._adapter.stream(
                system, user, max_tokens=max_tokens, temperature=temperature
            ):
                if event.finished:
                    finished = True
                    stop_reason = event.stop_reason
                    input_tokens = event.input_tokens
                    output_tokens = event.output_tokens
                    continue
                if event.delta:
                    parts.append(event.delta)
                    yield event.delta
            ensure_text("".join(parts))
        finally:
            logger.info(
                "llm stream",
                provider="bedrock",
                model=self._model_id,
                stop_reason=stop_reason,
                input_tokens=input_tokens,
                output_tokens=output_tokens,
                chars=len("".join(parts)),
                completed=finished,
                latency_ms=round((time.perf_counter() - start) * 1000),
            )

    def tool_turn(
        self,
        system: str,
        messages: Sequence[TurnMessage],
        tools: Sequence[ToolSpec],
        *,
        max_tokens: int,
        temperature: float,
    ) -> ToolReply:
        start = time.perf_counter()
        reply = self._adapter.tool_turn(
            system, messages, tools, max_tokens=max_tokens, temperature=temperature
        )
        if not reply.text.strip() and not reply.tool_requests:
            raise LLMOutputError("provider returned no text or tool requests")
        logger.info(
            "llm tool turn",
            provider="bedrock",
            model=self._model_id,
            stop_reason=reply.stop_reason,
            tool_calls=len(reply.tool_requests),
            input_tokens=reply.input_tokens,
            output_tokens=reply.output_tokens,
            latency_ms=round((time.perf_counter() - start) * 1000),
        )
        return reply
