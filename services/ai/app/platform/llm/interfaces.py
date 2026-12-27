from dataclasses import dataclass
from typing import Protocol


@dataclass(frozen=True)
class Completion:
    text: str
    stop_reason: str
    input_tokens: int | None
    output_tokens: int | None


class LLMProvider(Protocol):
    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str: ...
