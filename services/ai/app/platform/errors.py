from collections.abc import Iterator
from contextlib import contextmanager
from typing import TypeVar

ErrorT = TypeVar("ErrorT", bound=Exception)


@contextmanager
def wrap_errors(message: str, error_type: type[ErrorT]) -> Iterator[None]:
    try:
        yield
    except error_type:
        raise
    except Exception as exc:
        raise error_type(f"{message}: {exc}") from exc
