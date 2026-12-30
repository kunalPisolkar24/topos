from ..adapters.interfaces import EmbeddingAdapter
from ..interfaces import EmbeddedText
from ..utils.validate import ensure_dense_document, ensure_sparse_matches
from .utils.embed import embed_documents, embed_query


class InferenceStrategy:
    def __init__(self, adapter: EmbeddingAdapter, *, sparse_enabled: bool) -> None:
        self._adapter = adapter
        self._sparse_enabled = sparse_enabled

    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]:
        return embed_documents(self._adapter, texts, self._validate)

    def embed_query(self, text: str) -> EmbeddedText:
        return embed_query(self._adapter, text, self._validate)

    def _validate(self, item: EmbeddedText) -> None:
        ensure_dense_document(item)
        ensure_sparse_matches(item, self._sparse_enabled)
