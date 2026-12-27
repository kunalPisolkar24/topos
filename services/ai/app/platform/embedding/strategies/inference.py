from ..adapters.interfaces import EmbeddingAdapter
from ..interfaces import EmbeddedText
from ..utils.validate import (
    ensure_count,
    ensure_dense_document,
    ensure_sparse_matches,
)


class InferenceStrategy:
    def __init__(self, adapter: EmbeddingAdapter, *, sparse_enabled: bool) -> None:
        self._adapter = adapter
        self._sparse_enabled = sparse_enabled

    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]:
        embedded = self._adapter.embed_documents(texts)
        ensure_count(texts, embedded)
        for item in embedded:
            self._validate(item)
        return embedded

    def embed_query(self, text: str) -> EmbeddedText:
        embedded = self._adapter.embed_query(text)
        self._validate(embedded)
        return embedded

    def _validate(self, item: EmbeddedText) -> None:
        ensure_dense_document(item)
        ensure_sparse_matches(item, self._sparse_enabled)
