from collections.abc import Iterator
from contextlib import contextmanager


class PostgresError(Exception):
    pass


@contextmanager
def postgres_errors(message: str) -> Iterator[None]:
    try:
        yield
    except PostgresError:
        raise
    except Exception as exc:
        raise PostgresError(f"{message}: {exc}") from exc
