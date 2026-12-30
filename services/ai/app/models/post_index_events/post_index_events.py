from dataclasses import dataclass
from datetime import datetime
from enum import StrEnum
from uuid import UUID

from pydantic import BaseModel, Field

from .constants import (
    DEFAULT_CLEANUP_BATCH,
    DEFAULT_RETENTION_DAYS,
    MAX_CLEANUP_BATCH,
    MAX_RETENTION_DAYS,
    MIN_CLEANUP_BATCH,
    MIN_RETENTION_DAYS,
)


class PostIndexEventOperation(StrEnum):
    INDEX = "index"
    DELETE = "delete"


class PostIndexEventStatus(StrEnum):
    PROCESSING = "PROCESSING"
    COMPLETED = "COMPLETED"
    FAILED = "FAILED"


@dataclass(frozen=True)
class PostIndexEvent:
    consumer: str
    event_id: str
    post_id: str
    operation: PostIndexEventOperation
    status: PostIndexEventStatus
    attempts: int
    claim_token: UUID
    claimed_at: datetime
    completed_at: datetime | None
    last_error: str
    created_at: datetime
    updated_at: datetime


class CleanupPostIndexEventsRequest(BaseModel):
    batch_limit: int = Field(
        default=DEFAULT_CLEANUP_BATCH, ge=MIN_CLEANUP_BATCH, le=MAX_CLEANUP_BATCH
    )
    retention_days: int = Field(
        default=DEFAULT_RETENTION_DAYS,
        ge=MIN_RETENTION_DAYS,
        le=MAX_RETENTION_DAYS,
    )


class CleanupPostIndexEventsResponse(BaseModel):
    deleted: int
