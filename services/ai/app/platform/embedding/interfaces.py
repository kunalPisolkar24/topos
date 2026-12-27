from dataclasses import dataclass
from typing import Protocol

from qdrant_client import models

DenseInput = list[float] | models.Document
SparseInput = models.SparseVector | models.Document | None


@dataclass(frozen=True)
class EmbeddedText:
    dense: DenseInput
    sparse: SparseInput = None


class EmbeddingProvider(Protocol):
    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]: ...

    def embed_query(self, text: str) -> EmbeddedText: ...
