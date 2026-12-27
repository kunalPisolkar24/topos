from typing import Protocol

from ..interfaces import Completion


class LLMAdapter(Protocol):
    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Completion: ...
