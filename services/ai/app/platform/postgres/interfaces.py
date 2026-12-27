from typing import Protocol


class Postgres(Protocol):
    def ping(self) -> None: ...

    def close(self) -> None: ...
