from typing import Any, Protocol

from qdrant_client import models


class _ArrayLike(Protocol):
    def tolist(self) -> list[Any]: ...


class _SparseLike(Protocol):
    @property
    def indices(self) -> _ArrayLike: ...

    @property
    def values(self) -> _ArrayLike: ...


def to_dense_vector(vector: _ArrayLike) -> list[float]:
    return [float(component) for component in vector.tolist()]


def to_sparse_vector(item: _SparseLike) -> models.SparseVector:
    return models.SparseVector(
        indices=[int(index) for index in item.indices.tolist()],
        values=[float(value) for value in item.values.tolist()],
    )
