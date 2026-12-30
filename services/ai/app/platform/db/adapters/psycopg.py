from contextlib import AbstractContextManager

from psycopg import Connection
from psycopg_pool import ConnectionPool

from ..errors import db_errors


class PsycopgDb:
    def __init__(self, pool: ConnectionPool[Connection]) -> None:
        self._pool = pool

    def ping(self) -> None:
        with (
            db_errors("failed to ping db"),
            self._pool.connection() as conn,
        ):
            conn.execute("SELECT 1")

    def connection(self) -> AbstractContextManager[Connection]:
        return self._pool.connection()

    def close(self) -> None:
        with db_errors("failed to close db"):
            self._pool.close()
