from collections.abc import Iterable, Sequence
from typing import Protocol

from fastembed.rerank.cross_encoder import TextCrossEncoder

from ..errors import RerankError


class _RerankerModel(Protocol):
    def rerank(
        self, query: str, documents: Iterable[str], batch_size: int = 64
    ) -> Iterable[float]: ...


class FastEmbedRerankAdapter:
    def __init__(
        self,
        model_name: str,
        cache_dir: str,
        *,
        model: _RerankerModel | None = None,
    ) -> None:
        try:
            self._model: _RerankerModel = (
                model
                if model is not None
                else TextCrossEncoder(model_name=model_name, cache_dir=cache_dir)
            )
        except RerankError:
            raise
        except Exception as exc:
            raise RerankError(
                f"failed to load rerank model {model_name!r}: {exc}"
            ) from exc

    def rerank(self, query: str, documents: Sequence[str]) -> list[float]:
        if not documents:
            return []
        try:
            return [float(score) for score in self._model.rerank(query, documents)]
        except RerankError:
            raise
        except Exception as exc:
            raise RerankError(f"rerank failed: {exc}") from exc
