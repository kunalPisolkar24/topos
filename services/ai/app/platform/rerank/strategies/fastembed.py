import math
import time
from collections.abc import Sequence

import structlog

from ..adapters.interfaces import RerankerAdapter
from ..errors import RerankError

logger = structlog.get_logger(__name__)


class FastEmbedRerankStrategy:
    def __init__(self, adapter: RerankerAdapter) -> None:
        self._adapter = adapter

    def rerank(self, query: str, documents: Sequence[str]) -> list[float]:
        if not documents:
            return []
        start = time.perf_counter()
        scores = self._adapter.rerank(query, documents)
        if len(scores) != len(documents):
            raise RerankError(
                f"rerank returned {len(scores)} scores for {len(documents)} documents"
            )
        if any(not math.isfinite(score) for score in scores):
            raise RerankError("rerank returned a non-finite score")
        logger.info(
            "rerank",
            provider="fastembed",
            documents=len(documents),
            latency_ms=round((time.perf_counter() - start) * 1000),
        )
        return scores
