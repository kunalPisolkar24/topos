from collections.abc import Iterator
from contextlib import contextmanager

from ...errors import VectorStoreError


@contextmanager
def store_errors(message: str) -> Iterator[None]:
    try:
        yield
    except VectorStoreError:
        raise
    except Exception as exc:
        raise VectorStoreError(f"{message}: {exc}") from exc
