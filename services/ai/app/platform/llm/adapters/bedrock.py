from collections.abc import Iterator, Sequence
from typing import Any

from ..errors import LLMOutputError
from ..interfaces import (
    Completion,
    StreamEvent,
    ToolReply,
    ToolRequest,
    ToolSpec,
    TurnMessage,
)
from .errors import ensure_stop_reason, provider_errors
from .utils.convert import (
    content_blocks,
    extract_usage,
    inference_config,
    to_bedrock_messages,
    to_bedrock_tools,
    user_message,
)


class BedrockAdapter:
    def __init__(self, client: Any, model_id: str) -> None:
        self._client = client
        self._model_id = model_id

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Completion:
        with provider_errors():
            response = self._client.converse(
                modelId=self._model_id,
                system=[{"text": system}],
                messages=[user_message(user)],
                inferenceConfig=inference_config(max_tokens, temperature),
            )

        stop_reason = str(response.get("stopReason", ""))
        ensure_stop_reason(stop_reason)

        text = "".join(
            str(block.get("text", ""))
            for block in content_blocks(response)
            if isinstance(block, dict)
        )
        usage = extract_usage(response)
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
        with provider_errors():
            response = self._client.converse_stream(
                modelId=self._model_id,
                system=[{"text": system}],
                messages=[user_message(user)],
                inferenceConfig=inference_config(max_tokens, temperature),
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

        ensure_stop_reason(stop_reason)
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
        bedrock_messages = to_bedrock_messages(messages)
        with provider_errors():
            response = self._client.converse(
                modelId=self._model_id,
                system=[{"text": system}],
                messages=bedrock_messages,
                toolConfig={"tools": to_bedrock_tools(tools)},
                inferenceConfig=inference_config(max_tokens, temperature),
            )

        stop_reason = (
            str(response.get("stopReason", "")) if isinstance(response, dict) else ""
        )
        if stop_reason != "tool_use":
            ensure_stop_reason(stop_reason)

        text_parts: list[str] = []
        requests: list[ToolRequest] = []
        for block in content_blocks(response):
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

        usage = extract_usage(response)
        return ToolReply(
            text="".join(text_parts),
            tool_requests=tuple(requests),
            stop_reason=stop_reason,
            input_tokens=usage.get("inputTokens"),
            output_tokens=usage.get("outputTokens"),
        )
