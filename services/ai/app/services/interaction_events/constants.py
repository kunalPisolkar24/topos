from ...models.interaction_events.constants import (
    MAX_CLEANUP_BATCH,
    MAX_RETENTION_DAYS,
    MIN_RETENTION_DAYS,
)

CONSUMER = "user-interactions"
MAX_LAST_ERROR_CHARS = 500

__all__ = [
    "CONSUMER",
    "MAX_CLEANUP_BATCH",
    "MAX_LAST_ERROR_CHARS",
    "MAX_RETENTION_DAYS",
    "MIN_RETENTION_DAYS",
]
