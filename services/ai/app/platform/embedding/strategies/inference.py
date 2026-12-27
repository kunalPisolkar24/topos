from qdrant_client import models

from ..adapters.interfaces import EmbeddingAdapter
from ..errors import EmbeddingError
from ..interfaces import EmbeddedText


class InferenceStrategy:
    def __init__(self, adapter: EmbeddingAdapter, *, sparse_enabled: bool) -> None:
        self._adapter = adapter
        self._sparse_enabled = sparse_enabled

    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]:
        embedded = self._adapter.embed_documents(texts)
        if len(embedded) != len(texts):
            raise EmbeddingError(
                f"expected {len(texts)} embeddings, got {len(embedded)}"
            )
        for item in embedded:
            self._validate(item)
        return embedded

    def embed_query(self, text: str) -> EmbeddedText:
        embedded = self._adapter.embed_query(text)
        self._validate(embedded)
        return embedded

    def _validate(self, item: EmbeddedText) -> None:
        if not isinstance(item.dense, models.Document):
            raise EmbeddingError("inference strategy requires Document dense inputs")
        if self._sparse_enabled != (item.sparse is not None):
            raise EmbeddingError("sparse embedding does not match configuration")
