from collections.abc import Iterator
from contextlib import contextmanager


class NullObservability:
    @contextmanager
    def track_request(self) -> Iterator[None]:
        yield

    def shutdown(self) -> None:
        pass
