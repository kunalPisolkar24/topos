from dataclasses import dataclass
from datetime import datetime
from enum import StrEnum
from uuid import UUID

from pydantic import BaseModel, Field

from ..users.users import InteractionKind


class InteractionEventStatus(StrEnum):
    PROCESSING = "PROCESSING"
    COMPLETED = "COMPLETED"
    FAILED = "FAILED"


@dataclass(frozen=True)
class InteractionEvent:
    consumer: str
    event_id: str
    user_id: str
    post_id: str
    kind: InteractionKind
    status: InteractionEventStatus
    attempts: int
    claim_token: UUID
    claimed_at: datetime
    completed_at: datetime | None
    last_error: str
    created_at: datetime
    updated_at: datetime


class CleanupInteractionEventsRequest(BaseModel):
    batch_limit: int = Field(default=1000, ge=1, le=10000)
    retention_days: int = Field(default=30, ge=1, le=365)


class CleanupInteractionEventsResponse(BaseModel):
    deleted: int
