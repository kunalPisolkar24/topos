from typing import Protocol

from ..interfaces import EmbeddedText


class EmbeddingAdapter(Protocol):
    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]: ...

    def embed_query(self, text: str) -> EmbeddedText: ...
