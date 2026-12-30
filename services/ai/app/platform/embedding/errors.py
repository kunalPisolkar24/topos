from collections.abc import Iterator
from contextlib import contextmanager

from ..errors import wrap_errors


class EmbeddingError(Exception):
    pass


@contextmanager
def embedding_errors(message: str) -> Iterator[None]:
    with wrap_errors(message, EmbeddingError):
        yield
