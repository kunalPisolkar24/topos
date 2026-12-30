from ..adapters.interfaces import EmbeddingAdapter
from ..interfaces import EmbeddedText
from ..utils.validate import ensure_dense_vector, ensure_sparse_matches
from .utils.embed import embed_documents, embed_query


class FastEmbedStrategy:
    def __init__(
        self, adapter: EmbeddingAdapter, *, vector_size: int, sparse_enabled: bool
    ) -> None:
        self._adapter = adapter
        self._vector_size = vector_size
        self._sparse_enabled = sparse_enabled

    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]:
        return embed_documents(self._adapter, texts, self._validate)

    def embed_query(self, text: str) -> EmbeddedText:
        return embed_query(self._adapter, text, self._validate)

    def _validate(self, item: EmbeddedText) -> None:
        ensure_dense_vector(item, self._vector_size)
        ensure_sparse_matches(item, self._sparse_enabled)
