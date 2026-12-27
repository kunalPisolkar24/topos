from collections.abc import Iterable
from typing import Any

import pytest
from qdrant_client import models

from app.platform.embedding.adapters import fastembed as fastembed_adapter_module
from app.platform.embedding.adapters.fastembed import FastEmbedAdapter
from app.platform.embedding.adapters.inference import InferenceAdapter
from app.platform.embedding.adapters.utils.convert import (
    to_dense_vector,
    to_sparse_vector,
)
from app.platform.embedding.errors import EmbeddingError


class StubArray:
    def __init__(self, values: list[Any]) -> None:
        self._values = values

    def tolist(self) -> list[Any]:
        return self._values


class StubSparse:
    indices = StubArray([3, 7])
    values = StubArray([0.5, 2.0])


class StubDenseModel:
    def __init__(self) -> None:
        self.embedded: list[str] = []
        self.queried: list[str] = []

    def embed(self, documents: Iterable[str]) -> list[StubArray]:
        texts = list(documents)
        self.embedded.extend(texts)
        return [StubArray([float(len(text)), 1.0]) for text in texts]

    def query_embed(self, query: str | Iterable[str]) -> list[StubArray]:
        texts = [query] if isinstance(query, str) else list(query)
        self.queried.extend(texts)
        return [StubArray([9.0, 9.0]) for _ in texts]


class StubSparseModel:
    def __init__(self) -> None:
        self.embedded: list[str] = []

    def embed(self, documents: Iterable[str]) -> list[StubSparse]:
        texts = list(documents)
        self.embedded.extend(texts)
        return [StubSparse() for _ in texts]


class ExplodingDenseModel:
    def embed(self, documents: Iterable[str]) -> list[StubArray]:
        raise RuntimeError("onnx exploded")

    def query_embed(self, query: str | Iterable[str]) -> list[StubArray]:
        raise RuntimeError("onnx exploded")


class ShortDenseModel:
    def embed(self, documents: Iterable[str]) -> list[StubArray]:
        return [StubArray([1.0])]

    def query_embed(self, query: str | Iterable[str]) -> list[StubArray]:
        return [StubArray([1.0])]


def _fastembed_adapter(
    dense_model: StubDenseModel | ExplodingDenseModel | ShortDenseModel | None = None,
    sparse_model: StubSparseModel | None = None,
) -> FastEmbedAdapter:
    return FastEmbedAdapter(
        "dense-model",
        "sparse-model",
        "/cache",
        dense_model=dense_model,
        sparse_model=sparse_model,
    )


def test_fastembed_adapter_converts_dense_and_sparse() -> None:
    adapter = _fastembed_adapter(StubDenseModel(), StubSparseModel())

    embedded = adapter.embed_documents(["abcd", "ef"])

    assert [item.dense for item in embedded] == [[4.0, 1.0], [2.0, 1.0]]
    assert all(isinstance(item.sparse, models.SparseVector) for item in embedded)
    first_sparse = embedded[0].sparse
    assert isinstance(first_sparse, models.SparseVector)
    assert first_sparse.indices == [3, 7]
    assert first_sparse.values == [0.5, 2.0]


def test_fastembed_adapter_query_uses_query_embed() -> None:
    dense = StubDenseModel()
    adapter = _fastembed_adapter(dense, StubSparseModel())

    embedded = adapter.embed_query("hello")

    assert embedded.dense == [9.0, 9.0]
    assert dense.queried == ["hello"]
    assert dense.embedded == []


def test_fastembed_adapter_without_a_sparse_model() -> None:
    adapter = FastEmbedAdapter(
        "dense-model", None, "/cache", dense_model=StubDenseModel()
    )

    embedded = adapter.embed_documents(["abcd"])

    assert embedded[0].sparse is None


def test_fastembed_adapter_returns_empty_for_no_texts() -> None:
    adapter = _fastembed_adapter(StubDenseModel(), StubSparseModel())

    assert adapter.embed_documents([]) == []


def test_fastembed_adapter_wraps_model_load_failures(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    class ExplodingModel:
        def __init__(self, **kwargs: object) -> None:
            raise RuntimeError("download failed")

    monkeypatch.setattr(fastembed_adapter_module, "TextEmbedding", ExplodingModel)

    with pytest.raises(EmbeddingError, match="failed to load embedding model"):
        FastEmbedAdapter("dense-model", None, "/cache")


def test_fastembed_adapter_wraps_embed_failures() -> None:
    adapter = _fastembed_adapter(ExplodingDenseModel(), StubSparseModel())

    with pytest.raises(EmbeddingError, match="embedding failed"):
        adapter.embed_documents(["abcd"])


def test_fastembed_adapter_rejects_a_count_mismatch() -> None:
    adapter = _fastembed_adapter(ShortDenseModel(), StubSparseModel())

    with pytest.raises(EmbeddingError, match="expected 2 embeddings"):
        adapter.embed_documents(["abcd", "ef"])


def test_inference_adapter_builds_dense_and_sparse_documents() -> None:
    adapter = InferenceAdapter("BAAI/bge-small-en-v1.5", "Qdrant/bm25")

    embedded = adapter.embed_documents(["hello world"])
    queried = adapter.embed_query("hello")

    assert isinstance(embedded[0].dense, models.Document)
    assert embedded[0].dense.text == "hello world"
    assert embedded[0].dense.model == "BAAI/bge-small-en-v1.5"
    assert isinstance(embedded[0].sparse, models.Document)
    assert embedded[0].sparse.model == "Qdrant/bm25"
    assert isinstance(queried.dense, models.Document)
    assert queried.dense.text == "hello"


def test_inference_adapter_without_a_sparse_model() -> None:
    adapter = InferenceAdapter("BAAI/bge-small-en-v1.5", None)

    embedded = adapter.embed_documents(["hello world"])

    assert embedded[0].sparse is None


def test_to_dense_vector_coerces_components_to_float() -> None:
    assert to_dense_vector(StubArray(["1", 2, 0.5])) == [1.0, 2.0, 0.5]


def test_to_sparse_vector_coerces_indices_and_values() -> None:
    class SparseStub:
        indices = StubArray(["3", "7"])
        values = StubArray(["0.5", "2"])

    sparse = to_sparse_vector(SparseStub())

    assert sparse.indices == [3, 7]
    assert sparse.values == [0.5, 2.0]
