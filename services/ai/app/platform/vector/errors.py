from collections.abc import Iterator
from contextlib import contextmanager

from ..errors import wrap_errors


class VectorStoreError(Exception):
    pass


class PostNotIndexedError(VectorStoreError):
    pass


@contextmanager
def store_errors(message: str) -> Iterator[None]:
    with wrap_errors(message, VectorStoreError):
        yield
