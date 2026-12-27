from qdrant_client import models

from ..errors import EmbeddingError
from ..interfaces import EmbeddedText


def ensure_count(texts: list[str], embedded: list[EmbeddedText]) -> None:
    if len(embedded) != len(texts):
        raise EmbeddingError(f"expected {len(texts)} embeddings, got {len(embedded)}")


def ensure_sparse_matches(item: EmbeddedText, sparse_enabled: bool) -> None:
    if sparse_enabled != (item.sparse is not None):
        raise EmbeddingError("sparse embedding does not match configuration")


def ensure_dense_vector(item: EmbeddedText, vector_size: int) -> None:
    if not isinstance(item.dense, list):
        raise EmbeddingError("fastembed strategy requires dense vectors")
    if len(item.dense) != vector_size:
        raise EmbeddingError(
            f"expected dense vector of size {vector_size}, got {len(item.dense)}"
        )


def ensure_dense_document(item: EmbeddedText) -> None:
    if not isinstance(item.dense, models.Document):
        raise EmbeddingError("inference strategy requires Document dense inputs")
