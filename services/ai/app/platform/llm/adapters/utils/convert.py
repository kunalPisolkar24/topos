from collections.abc import Sequence
from typing import Any

from ...interfaces import ToolSpec, TurnMessage


def content_blocks(response: Any) -> list[Any]:
    if not isinstance(response, dict):
        return []
    message = response.get("output", {}).get("message", {})
    if not isinstance(message, dict):
        return []
    blocks = message.get("content", [])
    return blocks if isinstance(blocks, list) else []


def extract_usage(response: Any) -> dict[str, Any]:
    if not isinstance(response, dict):
        return {}
    usage = response.get("usage", {})
    return usage if isinstance(usage, dict) else {}


def inference_config(max_tokens: int, temperature: float) -> dict[str, Any]:
    return {"maxTokens": max_tokens, "temperature": temperature}


def user_message(text: str) -> dict[str, Any]:
    return {"role": "user", "content": [{"text": text}]}


def to_bedrock_messages(messages: Sequence[TurnMessage]) -> list[dict[str, Any]]:
    converted: list[dict[str, Any]] = []
    for message in messages:
        if message.role == "user":
            converted.append(user_message(message.text))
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


def to_bedrock_tools(tools: Sequence[ToolSpec]) -> list[dict[str, Any]]:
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
