from collections.abc import Iterator
from contextlib import contextmanager

from ..errors import wrap_errors


class RerankError(Exception):
    pass


@contextmanager
def rerank_errors(message: str) -> Iterator[None]:
    with wrap_errors(message, RerankError):
        yield
