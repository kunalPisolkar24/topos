from collections.abc import Iterable

import pytest

from app.platform.rerank.adapters.fastembed import FastEmbedRerankAdapter
from app.platform.rerank.errors import RerankError


class FakeModel:
    def __init__(self, scores: list[float] | BaseException) -> None:
        self._scores = scores
        self.calls: list[tuple[str, list[str]]] = []

    def rerank(
        self, query: str, documents: Iterable[str], batch_size: int = 64
    ) -> Iterable[float]:
        self.calls.append((query, list(documents)))
        if isinstance(self._scores, BaseException):
            raise self._scores
        return iter(self._scores)


def test_adapter_returns_scores_in_document_order() -> None:
    model = FakeModel([0.9, -1.5])
    adapter = FastEmbedRerankAdapter("test-model", "/cache", model=model)

    scores = adapter.rerank("rust", ["doc one", "doc two"])

    assert scores == [0.9, -1.5]
    assert model.calls == [("rust", ["doc one", "doc two"])]


def test_adapter_skips_model_for_empty_documents() -> None:
    model = FakeModel([1.0])
    adapter = FastEmbedRerankAdapter("test-model", "/cache", model=model)

    assert adapter.rerank("rust", []) == []
    assert model.calls == []


def test_adapter_wraps_model_failures() -> None:
    model = FakeModel(RuntimeError("onnx exploded"))
    adapter = FastEmbedRerankAdapter("test-model", "/cache", model=model)

    with pytest.raises(RerankError, match="rerank failed"):
        adapter.rerank("rust", ["doc"])


def test_adapter_wraps_model_load_failures() -> None:
    adapter = FastEmbedRerankAdapter("no-such-rerank-model-xyz", "/cache")
    with pytest.raises(RerankError, match="failed to load rerank model"):
        adapter.rerank("rust", ["doc"])
