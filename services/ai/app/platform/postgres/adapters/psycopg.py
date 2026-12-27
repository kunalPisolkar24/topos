from collections.abc import Iterator
from contextlib import contextmanager

from sqlalchemy.engine import Engine

from ..errors import PostgresError
from .sqlc.ping import Querier


@contextmanager
def _adapter_errors(message: str) -> Iterator[None]:
    try:
        yield
    except PostgresError:
        raise
    except Exception as exc:
        raise PostgresError(f"{message}: {exc}") from exc


class PsycopgPostgres:
    def __init__(self, engine: Engine) -> None:
        self._engine = engine

    def ping(self) -> None:
        with _adapter_errors("failed to ping postgres"):
            with self._engine.connect() as conn:
                ok = Querier(conn).ping()
            if not ok:
                raise PostgresError("failed to ping postgres: db_ping returned no row")

    def close(self) -> None:
        with _adapter_errors("failed to close postgres"):
            self._engine.dispose()
