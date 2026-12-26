from contextlib import AbstractContextManager
from typing import Protocol


class Observability(Protocol):
    def track_request(self) -> AbstractContextManager[None]:
        ...

    def shutdown(self) -> None:
        ...
