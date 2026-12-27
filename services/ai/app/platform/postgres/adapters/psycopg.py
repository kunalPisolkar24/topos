from collections.abc import Iterator
from contextlib import contextmanager

from psycopg import Connection
from psycopg_pool import ConnectionPool

from ..errors import PostgresError


@contextmanager
def _adapter_errors(message: str) -> Iterator[None]:
    try:
        yield
    except PostgresError:
        raise
    except Exception as exc:
        raise PostgresError(f"{message}: {exc}") from exc


class PsycopgPostgres:
    def __init__(self, pool: ConnectionPool[Connection]) -> None:
        self._pool = pool

    def ping(self) -> None:
        with (
            _adapter_errors("failed to ping postgres"),
            self._pool.connection() as conn,
        ):
            conn.execute("SELECT 1")

    def close(self) -> None:
        with _adapter_errors("failed to close postgres"):
            self._pool.close()
