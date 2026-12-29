from collections.abc import Iterator, Sequence
from typing import Protocol

from ..interfaces import Completion, StreamEvent, ToolReply, ToolSpec, TurnMessage


class LLMAdapter(Protocol):
    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Completion: ...

    def stream(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Iterator[StreamEvent]: ...

    def tool_turn(
        self,
        system: str,
        messages: Sequence[TurnMessage],
        tools: Sequence[ToolSpec],
        *,
        max_tokens: int,
        temperature: float,
    ) -> ToolReply: ...
