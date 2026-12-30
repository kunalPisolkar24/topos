from collections.abc import Iterator, Sequence
from contextlib import contextmanager
from typing import Any

import structlog
from botocore.exceptions import BotoCoreError, ClientError, ReadTimeoutError

from ..errors import LLMOutputError, LLMTimeoutError, LLMUnavailableError
from ..interfaces import (
    Completion,
    StreamEvent,
    ToolReply,
    ToolRequest,
    ToolSpec,
    TurnMessage,
)
from .utils.errors import client_error, stop_reason_error

logger = structlog.get_logger(__name__)


@contextmanager
def _provider_errors() -> Iterator[None]:
    try:
        yield
    except ClientError as exc:
        code = str(exc.response.get("Error", {}).get("Code", ""))
        logger.warning("llm call failed", provider="bedrock", error_code=code)
        raise client_error(code) from exc
    except ReadTimeoutError as exc:
        logger.warning("llm call timed out", provider="bedrock")
        raise LLMTimeoutError("bedrock read timed out") from exc
    except (BotoCoreError, OSError) as exc:
        logger.warning("llm call unreachable", provider="bedrock", error=str(exc))
        raise LLMUnavailableError("bedrock unreachable") from exc


def _content_blocks(response: Any) -> list[Any]:
    if not isinstance(response, dict):
        return []
    message = response.get("output", {}).get("message", {})
    if not isinstance(message, dict):
        return []
    blocks = message.get("content", [])
    return blocks if isinstance(blocks, list) else []


def _usage(response: Any) -> dict[str, Any]:
    if not isinstance(response, dict):
        return {}
    usage = response.get("usage", {})
    return usage if isinstance(usage, dict) else {}


def _to_bedrock_messages(messages: Sequence[TurnMessage]) -> list[dict[str, Any]]:
    converted: list[dict[str, Any]] = []
    for message in messages:
        if message.role == "user":
            converted.append({"role": "user", "content": [{"text": message.text}]})
        elif message.role == "assistant":
            blocks: list[dict[str, Any]] = []
            if message.text.strip():
                blocks.append({"text": message.text})
            for call in message.tool_calls:
                blocks.append(
                    {
                        "toolUse": {
                            "toolUseId": call.id,
                            "name": call.name,
                            "input": call.arguments,
                        }
                    }
                )
            if not blocks:
                raise ValueError("assistant turn needs text or tool calls")
            converted.append({"role": "assistant", "content": blocks})
        elif message.role == "tool":
            if not message.tool_result_id:
                raise ValueError("tool turn needs tool_result_id")
            converted.append(
                {
                    "role": "user",
                    "content": [
                        {
                            "toolResult": {
                                "toolUseId": message.tool_result_id,
                                "content": [{"text": message.text}],
                            }
                        }
                    ],
                }
            )
        else:
            raise ValueError(f"unsupported turn role {message.role!r}")
    return converted


def _to_bedrock_tools(tools: Sequence[ToolSpec]) -> list[dict[str, Any]]:
    return [
        {
            "toolSpec": {
                "name": tool.name,
                "description": tool.description,
                "inputSchema": {"json": tool.input_schema},
            }
        }
        for tool in tools
    ]


class BedrockAdapter:
    def __init__(self, client: Any, model_id: str) -> None:
        self._client = client
        self._model_id = model_id

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Completion:
        with _provider_errors():
            response = self._client.converse(
                modelId=self._model_id,
                system=[{"text": system}],
                messages=[{"role": "user", "content": [{"text": user}]}],
                inferenceConfig={
                    "maxTokens": max_tokens,
                    "temperature": temperature,
                },
            )

        stop_reason = str(response.get("stopReason", ""))
        error = stop_reason_error(stop_reason)
        if error is not None:
            raise error

        text = "".join(
            str(block.get("text", ""))
            for block in _content_blocks(response)
            if isinstance(block, dict)
        )
        usage = _usage(response)
        return Completion(
            text=text,
            stop_reason=stop_reason,
            input_tokens=usage.get("inputTokens"),
            output_tokens=usage.get("outputTokens"),
        )

    def stream(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Iterator[StreamEvent]:
        stop_reason = ""
        usage: dict[str, Any] = {}
        with _provider_errors():
            response = self._client.converse_stream(
                modelId=self._model_id,
                system=[{"text": system}],
                messages=[{"role": "user", "content": [{"text": user}]}],
                inferenceConfig={
                    "maxTokens": max_tokens,
                    "temperature": temperature,
                },
            )
            event_stream = (
                response.get("stream", []) if isinstance(response, dict) else []
            )
            try:
                for event in event_stream:
                    if not isinstance(event, dict):
                        continue
                    delta_block = event.get("contentBlockDelta")
                    if isinstance(delta_block, dict):
                        delta = delta_block.get("delta")
                        text = delta.get("text", "") if isinstance(delta, dict) else ""
                        if text:
                            yield StreamEvent(delta=str(text))
                    message_stop = event.get("messageStop")
                    if isinstance(message_stop, dict):
                        stop_reason = str(message_stop.get("stopReason", ""))
                    metadata = event.get("metadata")
                    if isinstance(metadata, dict) and isinstance(
                        metadata.get("usage"), dict
                    ):
                        usage = metadata["usage"]
            finally:
                close = getattr(event_stream, "close", None)
                if callable(close):
                    close()

        error = stop_reason_error(stop_reason)
        if error is not None:
            raise error
        yield StreamEvent(
            stop_reason=stop_reason,
            input_tokens=usage.get("inputTokens"),
            output_tokens=usage.get("outputTokens"),
            finished=True,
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
        bedrock_messages = _to_bedrock_messages(messages)
        with _provider_errors():
            response = self._client.converse(
                modelId=self._model_id,
                system=[{"text": system}],
                messages=bedrock_messages,
                toolConfig={"tools": _to_bedrock_tools(tools)},
                inferenceConfig={
                    "maxTokens": max_tokens,
                    "temperature": temperature,
                },
            )

        stop_reason = (
            str(response.get("stopReason", "")) if isinstance(response, dict) else ""
        )
        if stop_reason != "tool_use":
            error = stop_reason_error(stop_reason)
            if error is not None:
                raise error

        text_parts: list[str] = []
        requests: list[ToolRequest] = []
        for block in _content_blocks(response):
            if not isinstance(block, dict):
                continue
            if "toolUse" in block:
                use = block["toolUse"]
                arguments = use.get("input") if isinstance(use, dict) else None
                if arguments is None:
                    arguments = {}
                request_id = (
                    str(use.get("toolUseId", "")) if isinstance(use, dict) else ""
                )
                name = str(use.get("name", "")) if isinstance(use, dict) else ""
                if not request_id or not name or not isinstance(arguments, dict):
                    raise LLMOutputError("bedrock returned malformed tool use")
                requests.append(
                    ToolRequest(id=request_id, name=name, arguments=arguments)
                )
            elif "text" in block:
                text_parts.append(str(block.get("text", "")))

        usage = _usage(response)
        return ToolReply(
            text="".join(text_parts),
            tool_requests=tuple(requests),
            stop_reason=stop_reason,
            input_tokens=usage.get("inputTokens"),
            output_tokens=usage.get("outputTokens"),
        )
