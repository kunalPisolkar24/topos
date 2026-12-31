from pydantic import BaseModel, Field

from ...models.interaction_events.constants import (
    DEFAULT_CLEANUP_BATCH,
    DEFAULT_RETENTION_DAYS,
    MAX_CLEANUP_BATCH,
    MAX_RETENTION_DAYS,
    MIN_CLEANUP_BATCH,
    MIN_RETENTION_DAYS,
)


class CleanupInteractionEventsRequest(BaseModel):
    batch_limit: int = Field(
        default=DEFAULT_CLEANUP_BATCH, ge=MIN_CLEANUP_BATCH, le=MAX_CLEANUP_BATCH
    )
    retention_days: int = Field(
        default=DEFAULT_RETENTION_DAYS,
        ge=MIN_RETENTION_DAYS,
        le=MAX_RETENTION_DAYS,
    )


class CleanupInteractionEventsResponse(BaseModel):
    deleted: int
