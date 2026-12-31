import time
from collections.abc import Iterator, Sequence
from dataclasses import asdict

import structlog
from langsmith.client import Client

from ..adapters.interfaces import LLMAdapter
from ..interfaces import ToolReply, ToolSpec, TurnMessage
from ..utils.tracing import finish_llm_run, llm_metadata, llm_run
from ..utils.validate import ensure_reply_text_or_tool_calls, ensure_text

logger = structlog.get_logger(__name__)


class BedrockStrategy:
    def __init__(
        self,
        adapter: LLMAdapter,
        *,
        model_id: str,
        langsmith_client: Client | None = None,
        langsmith_project: str | None = None,
    ) -> None:
        self._adapter = adapter
        self._model_id = model_id
        self._langsmith_client = langsmith_client
        self._langsmith_project = langsmith_project

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str:
        start = time.perf_counter()
        with llm_run(
            self._langsmith_client,
            self._langsmith_project,
            "bedrock.complete",
            {"system": system, "user": user},
            llm_metadata(
                "bedrock",
                self._model_id,
                max_tokens=max_tokens,
                temperature=temperature,
            ),
        ) as run:
            completion = self._adapter.complete(
                system, user, max_tokens=max_tokens, temperature=temperature
            )
            ensure_text(completion.text)
            finish_llm_run(
                run,
                {"text": completion.text, "stop_reason": completion.stop_reason},
                completion.input_tokens,
                completion.output_tokens,
            )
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
        with llm_run(
            self._langsmith_client,
            self._langsmith_project,
            "bedrock.stream",
            {"system": system, "user": user},
            llm_metadata(
                "bedrock",
                self._model_id,
                max_tokens=max_tokens,
                temperature=temperature,
            ),
        ) as run:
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
                finish_llm_run(
                    run,
                    {"text": "".join(parts), "stop_reason": stop_reason},
                    input_tokens,
                    output_tokens,
                )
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
        with llm_run(
            self._langsmith_client,
            self._langsmith_project,
            "bedrock.tool_turn",
            {
                "system": system,
                "messages": [asdict(message) for message in messages],
                "tools": [asdict(tool) for tool in tools],
            },
            llm_metadata(
                "bedrock",
                self._model_id,
                max_tokens=max_tokens,
                temperature=temperature,
            ),
        ) as run:
            reply = self._adapter.tool_turn(
                system, messages, tools, max_tokens=max_tokens, temperature=temperature
            )
            ensure_reply_text_or_tool_calls(reply)
            finish_llm_run(
                run,
                {
                    "text": reply.text,
                    "stop_reason": reply.stop_reason,
                    "tool_requests": [
                        asdict(request) for request in reply.tool_requests
                    ],
                },
                reply.input_tokens,
                reply.output_tokens,
            )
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
