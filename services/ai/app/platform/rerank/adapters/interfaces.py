from collections.abc import Sequence
from typing import Protocol


class RerankerAdapter(Protocol):
    def rerank(self, query: str, documents: Sequence[str]) -> list[float]: ...
