import pytest
from qdrant_client import models

from app.platform.embedding.errors import EmbeddingError
from app.platform.embedding.interfaces import EmbeddedText
from app.platform.embedding.strategies.fastembed import FastEmbedStrategy
from app.platform.embedding.strategies.inference import InferenceStrategy

_SPARSE = models.SparseVector(indices=[1], values=[1.0])


class StubAdapter:
    def __init__(self, documents: list[EmbeddedText], query: EmbeddedText) -> None:
        self._documents = documents
        self._query = query

    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]:
        return self._documents

    def embed_query(self, text: str) -> EmbeddedText:
        return self._query


def _fastembed(item: EmbeddedText, *, sparse_enabled: bool = True) -> FastEmbedStrategy:
    return FastEmbedStrategy(
        StubAdapter([item], item), vector_size=3, sparse_enabled=sparse_enabled
    )


def _inference(item: EmbeddedText, *, sparse_enabled: bool = True) -> InferenceStrategy:
    return InferenceStrategy(StubAdapter([item], item), sparse_enabled=sparse_enabled)


def _document(text: str, model: str) -> models.Document:
    return models.Document(text=text, model=model)


def test_fastembed_strategy_accepts_valid_vectors() -> None:
    item = EmbeddedText(dense=[0.1, 0.2, 0.3], sparse=_SPARSE)
    strategy = _fastembed(item)

    assert strategy.embed_documents(["abc"]) == [item]
    assert strategy.embed_query("abc") == item


def test_fastembed_strategy_rejects_a_wrong_dimension() -> None:
    strategy = _fastembed(EmbeddedText(dense=[0.1], sparse=_SPARSE))

    with pytest.raises(EmbeddingError, match="size 3, got 1"):
        strategy.embed_documents(["abc"])


def test_fastembed_strategy_rejects_a_document_dense() -> None:
    strategy = _fastembed(
        EmbeddedText(dense=_document("abc", "BAAI/bge-small-en-v1.5"), sparse=_SPARSE)
    )

    with pytest.raises(EmbeddingError, match="requires dense vectors"):
        strategy.embed_query("abc")


def test_fastembed_strategy_rejects_a_count_mismatch() -> None:
    item = EmbeddedText(dense=[0.1, 0.2, 0.3], sparse=_SPARSE)
    strategy = FastEmbedStrategy(
        StubAdapter([], item), vector_size=3, sparse_enabled=True
    )

    with pytest.raises(EmbeddingError, match="expected 1 embeddings, got 0"):
        strategy.embed_documents(["abc"])


def test_fastembed_strategy_rejects_sparse_mismatch() -> None:
    missing = _fastembed(EmbeddedText(dense=[0.1, 0.2, 0.3], sparse=None))
    extra = _fastembed(
        EmbeddedText(dense=[0.1, 0.2, 0.3], sparse=_SPARSE), sparse_enabled=False
    )

    with pytest.raises(EmbeddingError, match="sparse embedding"):
        missing.embed_documents(["abc"])
    with pytest.raises(EmbeddingError, match="sparse embedding"):
        extra.embed_documents(["abc"])


def test_inference_strategy_accepts_documents() -> None:
    item = EmbeddedText(
        dense=_document("abc", "BAAI/bge-small-en-v1.5"),
        sparse=_document("abc", "Qdrant/bm25"),
    )
    strategy = _inference(item)

    assert strategy.embed_documents(["abc"]) == [item]
    assert strategy.embed_query("abc") == item


def test_inference_strategy_rejects_a_vector_dense() -> None:
    strategy = _inference(
        EmbeddedText(dense=[0.1, 0.2, 0.3], sparse=_document("abc", "Qdrant/bm25"))
    )

    with pytest.raises(EmbeddingError, match="requires Document"):
        strategy.embed_query("abc")


def test_inference_strategy_rejects_sparse_mismatch() -> None:
    item = EmbeddedText(dense=_document("abc", "BAAI/bge-small-en-v1.5"), sparse=None)
    strategy = _inference(item)

    with pytest.raises(EmbeddingError, match="sparse embedding"):
        strategy.embed_documents(["abc"])


def test_inference_strategy_rejects_a_count_mismatch() -> None:
    item = EmbeddedText(
        dense=_document("abc", "BAAI/bge-small-en-v1.5"),
        sparse=_document("abc", "Qdrant/bm25"),
    )
    strategy = InferenceStrategy(StubAdapter([], item), sparse_enabled=True)

    with pytest.raises(EmbeddingError, match="expected 1 embeddings, got 0"):
        strategy.embed_documents(["abc"])
