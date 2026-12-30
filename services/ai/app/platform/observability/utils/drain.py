from typing import Protocol

from .constants import FLUSH_TIMEOUT_MILLIS


class _Flushable(Protocol):
    def force_flush(self, timeout_millis: int = ...) -> bool: ...


class _ShutDownable(Protocol):
    def shutdown(self) -> None: ...


def drain(provider: _Flushable, processor: _ShutDownable | None = None) -> None:
    try:
        provider.force_flush(timeout_millis=FLUSH_TIMEOUT_MILLIS)
    finally:
        if processor is not None:
            processor.shutdown()
