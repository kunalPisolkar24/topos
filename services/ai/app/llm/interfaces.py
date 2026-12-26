from typing import Protocol


class LLMProvider(Protocol):
    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str: ...
