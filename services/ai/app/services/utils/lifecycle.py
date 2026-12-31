from collections.abc import Callable
from datetime import UTC, datetime, timedelta

import structlog

from ...platform.db.errors import DbError

logger = structlog.get_logger(__name__)


def cleanup_cutoff(
    batch_limit: int,
    retention_days: int,
    *,
    max_batch_limit: int,
    min_retention_days: int,
    max_retention_days: int,
) -> datetime:
    if batch_limit < 1 or batch_limit > max_batch_limit:
        raise ValueError(f"batch_limit must be between 1 and {max_batch_limit}")
    if retention_days < min_retention_days or retention_days > max_retention_days:
        raise ValueError(
            f"retention_days must be between {min_retention_days} "
            f"and {max_retention_days}"
        )
    return datetime.now(UTC) - timedelta(days=retention_days)


def should_reclaim(status: str, claimed_at: datetime, lease: timedelta) -> bool:
    if status == "FAILED":
        return True
    return status == "PROCESSING" and datetime.now(UTC) - claimed_at >= lease


def mark_failed_safely(
    fail: Callable[[], object], *, event_id: str, label: str
) -> None:
    try:
        fail()
    except DbError as exc:
        logger.warning(
            f"{label} fail bookkeeping failed",
            event_id=event_id,
            error=str(exc),
        )


def complete_safely(
    complete: Callable[[], bool], *, event_id: str, label: str
) -> bool | None:
    try:
        return complete()
    except DbError as exc:
        logger.warning(
            f"{label} completion bookkeeping failed",
            event_id=event_id,
            error=str(exc),
        )
        return None
