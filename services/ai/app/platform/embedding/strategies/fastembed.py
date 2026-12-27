from ..adapters.interfaces import EmbeddingAdapter
from ..errors import EmbeddingError
from ..interfaces import EmbeddedText


class FastEmbedStrategy:
    def __init__(
        self, adapter: EmbeddingAdapter, *, vector_size: int, sparse_enabled: bool
    ) -> None:
        self._adapter = adapter
        self._vector_size = vector_size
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
        if not isinstance(item.dense, list):
            raise EmbeddingError("fastembed strategy requires dense vectors")
        if len(item.dense) != self._vector_size:
            raise EmbeddingError(
                f"expected dense vector of size {self._vector_size}, got {len(item.dense)}"
            )
        if self._sparse_enabled != (item.sparse is not None):
            raise EmbeddingError("sparse embedding does not match configuration")
