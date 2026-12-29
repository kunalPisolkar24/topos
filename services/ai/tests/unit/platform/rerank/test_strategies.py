from collections.abc import Sequence

import pytest

from app.platform.rerank.errors import RerankError
from app.platform.rerank.strategies.fastembed import FastEmbedRerankStrategy


class StubAdapter:
    def __init__(self, scores: list[float] | BaseException) -> None:
        self._scores = scores
        self.calls: list[tuple[str, tuple[str, ...]]] = []

    def rerank(self, query: str, documents: Sequence[str]) -> list[float]:
        self.calls.append((query, tuple(documents)))
        if isinstance(self._scores, BaseException):
            raise self._scores
        return list(self._scores)


def test_strategy_returns_scores_and_records_call() -> None:
    adapter = StubAdapter([2.0, 0.5])
    strategy = FastEmbedRerankStrategy(adapter)

    assert strategy.rerank("rust", ["a", "b"]) == [2.0, 0.5]
    assert adapter.calls == [("rust", ("a", "b"))]


def test_strategy_skips_adapter_for_empty_documents() -> None:
    adapter = StubAdapter([1.0])
    strategy = FastEmbedRerankStrategy(adapter)

    assert strategy.rerank("rust", []) == []
    assert adapter.calls == []


def test_strategy_rejects_mismatched_score_count() -> None:
    strategy = FastEmbedRerankStrategy(StubAdapter([1.0]))
    with pytest.raises(RerankError, match="returned 1 scores for 2 documents"):
        strategy.rerank("rust", ["a", "b"])


@pytest.mark.parametrize("bad", [float("nan"), float("inf"), float("-inf")])
def test_strategy_rejects_non_finite_scores(bad: float) -> None:
    strategy = FastEmbedRerankStrategy(StubAdapter([bad]))
    with pytest.raises(RerankError, match="non-finite"):
        strategy.rerank("rust", ["a"])


def test_strategy_propagates_adapter_errors() -> None:
    strategy = FastEmbedRerankStrategy(StubAdapter(RerankError("down")))
    with pytest.raises(RerankError, match="down"):
        strategy.rerank("rust", ["a"])
