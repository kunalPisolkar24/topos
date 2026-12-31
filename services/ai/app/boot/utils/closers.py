from collections.abc import Callable, Iterable

import structlog

logger = structlog.get_logger(__name__)

Closer = tuple[str, Callable[[], None]]


def _run_closer(name: str, close: Callable[[], None]) -> None:
    try:
        close()
    except Exception as exc:
        logger.warning("shutdown step failed", step=name, error=str(exc), exc_info=True)


def drain_closers(closers: Iterable[Closer]) -> None:
    for name, close in closers:
        _run_closer(name, close)
