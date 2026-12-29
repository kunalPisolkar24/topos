import threading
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
        self._model_name = model_name
        self._cache_dir = cache_dir
        self._model: _RerankerModel | None = model
        self._lock = threading.Lock()

    def rerank(self, query: str, documents: Sequence[str]) -> list[float]:
        if not documents:
            return []
        model = self._load_model()
        try:
            return [float(score) for score in model.rerank(query, documents)]
        except RerankError:
            raise
        except Exception as exc:
            raise RerankError(f"rerank failed: {exc}") from exc

    def _load_model(self) -> _RerankerModel:
        if self._model is None:
            with self._lock:
                if self._model is None:
                    try:
                        self._model = TextCrossEncoder(
                            model_name=self._model_name, cache_dir=self._cache_dir
                        )
                    except Exception as exc:
                        raise RerankError(
                            f"failed to load rerank model {self._model_name!r}: {exc}"
                        ) from exc
        return self._model
