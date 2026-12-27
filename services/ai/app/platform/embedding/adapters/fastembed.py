from collections.abc import Iterable
from typing import Any, Protocol

from fastembed import SparseTextEmbedding, TextEmbedding
from qdrant_client import models

from ..errors import EmbeddingError
from ..interfaces import EmbeddedText


class _DenseModel(Protocol):
    def embed(self, documents: Iterable[str]) -> Iterable[Any]: ...

    def query_embed(self, query: str | Iterable[str]) -> Iterable[Any]: ...


class _SparseModel(Protocol):
    def embed(self, documents: Iterable[str]) -> Iterable[Any]: ...


class FastEmbedAdapter:
    def __init__(
        self,
        dense_model_name: str,
        sparse_model_name: str | None,
        cache_dir: str,
        *,
        dense_model: _DenseModel | None = None,
        sparse_model: _SparseModel | None = None,
    ) -> None:
        try:
            self._dense: _DenseModel = (
                dense_model
                if dense_model is not None
                else TextEmbedding(model_name=dense_model_name, cache_dir=cache_dir)
            )
            self._sparse: _SparseModel | None = sparse_model
            if self._sparse is None and sparse_model_name is not None:
                self._sparse = SparseTextEmbedding(
                    model_name=sparse_model_name, cache_dir=cache_dir
                )
        except EmbeddingError:
            raise
        except Exception as exc:
            raise EmbeddingError(
                f"failed to load embedding model {dense_model_name!r}: {exc}"
            ) from exc

    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]:
        return self._embed(texts, query=False)

    def embed_query(self, text: str) -> EmbeddedText:
        return self._embed([text], query=True)[0]

    def _embed(self, texts: list[str], *, query: bool) -> list[EmbeddedText]:
        if not texts:
            return []
        try:
            dense_vectors = (
                self._dense.query_embed(texts) if query else self._dense.embed(texts)
            )
            dense = [
                [float(component) for component in vector.tolist()]
                for vector in dense_vectors
            ]
            sparse: list[models.SparseVector | None]
            if self._sparse is None:
                sparse = [None] * len(texts)
            else:
                sparse = [
                    models.SparseVector(
                        indices=[int(index) for index in item.indices.tolist()],
                        values=[float(value) for value in item.values.tolist()],
                    )
                    for item in self._sparse.embed(texts)
                ]
        except EmbeddingError:
            raise
        except Exception as exc:
            raise EmbeddingError(f"embedding failed: {exc}") from exc
        if len(dense) != len(texts) or len(sparse) != len(texts):
            raise EmbeddingError(
                f"expected {len(texts)} embeddings, got dense={len(dense)} sparse={len(sparse)}"
            )
        return [
            EmbeddedText(dense=dense_vector, sparse=sparse_vector)
            for dense_vector, sparse_vector in zip(dense, sparse, strict=True)
        ]
