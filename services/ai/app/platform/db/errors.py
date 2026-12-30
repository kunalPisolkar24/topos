from collections.abc import Iterator
from contextlib import contextmanager

from ..errors import wrap_errors


class DbError(Exception):
    pass


@contextmanager
def db_errors(message: str) -> Iterator[None]:
    with wrap_errors(message, DbError):
        yield
