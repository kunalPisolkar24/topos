from contextlib import AbstractContextManager
from typing import Protocol

from psycopg import Connection


class Postgres(Protocol):
    def ping(self) -> None: ...

    def connection(self) -> AbstractContextManager[Connection]: ...

    def close(self) -> None: ...
