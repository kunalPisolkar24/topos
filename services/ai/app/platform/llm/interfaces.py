from collections.abc import Iterator, Sequence
from dataclasses import dataclass
from typing import Any, Protocol


@dataclass(frozen=True)
class Completion:
    text: str
    stop_reason: str
    input_tokens: int | None
    output_tokens: int | None


@dataclass(frozen=True)
class ToolRequest:
    id: str
    name: str
    arguments: dict[str, Any]


@dataclass(frozen=True)
class ToolSpec:
    name: str
    description: str
    input_schema: dict[str, Any]


@dataclass(frozen=True)
class ToolReply:
    text: str
    tool_requests: tuple[ToolRequest, ...] = ()
    stop_reason: str = ""
    input_tokens: int | None = None
    output_tokens: int | None = None


@dataclass(frozen=True)
class TurnMessage:
    role: str
    text: str = ""
    tool_calls: tuple[ToolRequest, ...] = ()
    tool_result_id: str | None = None


@dataclass(frozen=True)
class StreamEvent:
    delta: str = ""
    stop_reason: str = ""
    input_tokens: int | None = None
    output_tokens: int | None = None
    finished: bool = False


class LLMProvider(Protocol):
    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str: ...

    def stream(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Iterator[str]: ...

    def tool_turn(
        self,
        system: str,
        messages: Sequence[TurnMessage],
        tools: Sequence[ToolSpec],
        *,
        max_tokens: int,
        temperature: float,
    ) -> ToolReply: ...
