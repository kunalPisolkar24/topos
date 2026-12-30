from dataclasses import dataclass
from datetime import UTC, datetime, timedelta
from typing import Any, cast
from uuid import UUID, uuid4

import pytest

from app.models.interaction_events.interaction_events import (
    InteractionEvent,
    InteractionEventStatus,
)
from app.models.users.users import InteractionKind
from app.platform.postgres.errors import PostgresError
from app.platform.vector.errors import PostNotIndexedError, VectorStoreError
from app.services.interaction_events.inputs import (
    InteractionEventDependencies,
    InteractionOutcome,
)
from app.services.interaction_events.service import InteractionEventServiceImpl

_LEASE = timedelta(seconds=120)


@dataclass
class _Record:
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

    def snapshot(self) -> InteractionEvent:
        return InteractionEvent(
            consumer=self.consumer,
            event_id=self.event_id,
            user_id=self.user_id,
            post_id=self.post_id,
            kind=self.kind,
            status=self.status,
            attempts=self.attempts,
            claim_token=self.claim_token,
            claimed_at=self.claimed_at,
            completed_at=self.completed_at,
            last_error=self.last_error,
            created_at=self.created_at,
            updated_at=self.updated_at,
        )


class _FakeRepository:
    def __init__(self) -> None:
        self.records: dict[tuple[str, str], _Record] = {}
        self.cleanup_calls: list[tuple[int, datetime]] = []
        self.fail_next_reclaim = False
        self.complete_override: bool | None = None
        self.fail_error: Exception | None = None
        self.complete_error: Exception | None = None

    def create(
        self,
        consumer: str,
        event_id: str,
        user_id: str,
        post_id: str,
        kind: InteractionKind,
        claim_token: UUID,
    ) -> bool:
        key = (consumer, event_id)
        if key in self.records:
            return False
        now = datetime.now(UTC)
        self.records[key] = _Record(
            consumer=consumer,
            event_id=event_id,
            user_id=user_id,
            post_id=post_id,
            kind=kind,
            status=InteractionEventStatus.PROCESSING,
            attempts=1,
            claim_token=claim_token,
            claimed_at=now,
            completed_at=None,
            last_error="",
            created_at=now,
            updated_at=now,
        )
        return True

    def get(self, consumer: str, event_id: str) -> InteractionEvent | None:
        record = self.records.get((consumer, event_id))
        return record.snapshot() if record is not None else None

    def reclaim(
        self,
        consumer: str,
        event_id: str,
        expected_token: UUID,
        new_token: UUID,
    ) -> bool:
        if self.fail_next_reclaim:
            self.fail_next_reclaim = False
            return False
        record = self.records[(consumer, event_id)]
        if record.claim_token != expected_token:
            return False
        if record.status not in (
            InteractionEventStatus.PROCESSING,
            InteractionEventStatus.FAILED,
        ):
            return False
        now = datetime.now(UTC)
        record.status = InteractionEventStatus.PROCESSING
        record.claim_token = new_token
        record.claimed_at = now
        record.attempts += 1
        record.completed_at = None
        record.last_error = ""
        record.updated_at = now
        return True

    def complete(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
    ) -> bool:
        if self.complete_error is not None:
            raise self.complete_error
        if self.complete_override is not None:
            return self.complete_override
        record = self.records[(consumer, event_id)]
        if record.claim_token != claim_token:
            return False
        if record.status is not InteractionEventStatus.PROCESSING:
            return False
        now = datetime.now(UTC)
        record.status = InteractionEventStatus.COMPLETED
        record.completed_at = now
        record.updated_at = now
        return True

    def fail(
        self,
        consumer: str,
        event_id: str,
        claim_token: UUID,
        error: str,
    ) -> bool:
        if self.fail_error is not None:
            raise self.fail_error
        record = self.records[(consumer, event_id)]
        if record.claim_token != claim_token:
            return False
        if record.status is not InteractionEventStatus.PROCESSING:
            return False
        record.status = InteractionEventStatus.FAILED
        record.last_error = error
        record.updated_at = datetime.now(UTC)
        return True

    def cleanup(self, batch_limit: int, cutoff: datetime) -> int:
        self.cleanup_calls.append((batch_limit, cutoff))
        stale = [
            key
            for key, record in self.records.items()
            if (
                record.status is InteractionEventStatus.COMPLETED
                and record.completed_at is not None
                and record.completed_at < cutoff
            )
            or (
                record.status is InteractionEventStatus.FAILED
                and record.updated_at < cutoff
            )
            or (
                record.status is InteractionEventStatus.PROCESSING
                and record.claimed_at < cutoff
            )
        ]
        for key in stale[:batch_limit]:
            del self.records[key]
        return min(len(stale), batch_limit)

    def age_claimed_at(self, event_id: str, age: timedelta) -> None:
        record = self.records[("user-interactions", event_id)]
        record.claimed_at = datetime.now(UTC) - age

    def backdate_completed_at(self, event_id: str, when: datetime) -> None:
        self.records[("user-interactions", event_id)].completed_at = when


class _FakeRecorder:
    def __init__(self) -> None:
        self.recorded: list[tuple[str, str, InteractionKind]] = []
        self.error: Exception | None = None

    def record(self, user_id: str, post_id: str, kind: InteractionKind) -> None:
        if self.error is not None:
            raise self.error
        self.recorded.append((user_id, post_id, kind))


def _service(
    repository: _FakeRepository, recorder: _FakeRecorder
) -> InteractionEventServiceImpl:
    return InteractionEventServiceImpl(
        InteractionEventDependencies(
            events=cast(Any, repository),
            recorder=cast(Any, recorder),
            lease=_LEASE,
        )
    )


def _record(service: InteractionEventServiceImpl) -> InteractionOutcome:
    return service.record_interaction("evt-1", "user-1", "post-1", InteractionKind.LIKE)


def test_record_interaction_records_and_completes_the_event() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    service = _service(repository, recorder)

    outcome = _record(service)

    assert outcome is InteractionOutcome.RECORDED
    assert recorder.recorded == [("user-1", "post-1", InteractionKind.LIKE)]
    event = repository.get("user-interactions", "evt-1")
    assert event is not None
    assert event.status is InteractionEventStatus.COMPLETED


def test_record_interaction_skips_recording_a_completed_duplicate() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    service = _service(repository, recorder)

    _record(service)
    outcome = _record(service)

    assert outcome is InteractionOutcome.DUPLICATE
    assert len(recorder.recorded) == 1


def test_record_interaction_reports_a_fresh_claim_as_in_progress() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    service = _service(repository, recorder)
    repository.create(
        "user-interactions",
        "evt-1",
        "user-1",
        "post-1",
        InteractionKind.LIKE,
        uuid4(),
    )

    outcome = _record(service)

    assert outcome is InteractionOutcome.IN_PROGRESS
    assert recorder.recorded == []


def test_record_interaction_reclaims_a_stale_claim() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    service = _service(repository, recorder)
    repository.create(
        "user-interactions",
        "evt-1",
        "user-1",
        "post-1",
        InteractionKind.LIKE,
        uuid4(),
    )
    repository.age_claimed_at("evt-1", _LEASE + timedelta(seconds=1))

    outcome = _record(service)

    assert outcome is InteractionOutcome.RECORDED
    event = repository.get("user-interactions", "evt-1")
    assert event is not None
    assert event.attempts == 2


def test_record_interaction_reports_in_progress_when_the_reclaim_races() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    service = _service(repository, recorder)
    repository.create(
        "user-interactions",
        "evt-1",
        "user-1",
        "post-1",
        InteractionKind.LIKE,
        uuid4(),
    )
    repository.age_claimed_at("evt-1", _LEASE + timedelta(seconds=1))
    repository.fail_next_reclaim = True

    outcome = _record(service)

    assert outcome is InteractionOutcome.IN_PROGRESS
    assert recorder.recorded == []


def test_record_interaction_marks_a_failed_attempt_and_reclaims_it_on_retry() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    recorder.error = VectorStoreError("x" * 600)
    service = _service(repository, recorder)

    with pytest.raises(VectorStoreError):
        _record(service)

    event = repository.get("user-interactions", "evt-1")
    assert event is not None
    assert event.status is InteractionEventStatus.FAILED
    assert len(event.last_error) == 500

    recorder.error = None
    outcome = _record(service)

    assert outcome is InteractionOutcome.RECORDED
    retried = repository.get("user-interactions", "evt-1")
    assert retried is not None
    assert retried.attempts == 2


def test_record_failure_surfaces_when_fail_bookkeeping_also_fails() -> None:
    repository = _FakeRepository()
    repository.fail_error = PostgresError("db down")
    recorder = _FakeRecorder()
    recorder.error = VectorStoreError("qdrant boom")
    service = _service(repository, recorder)

    with pytest.raises(VectorStoreError, match="qdrant boom"):
        _record(service)


def test_record_succeeds_when_completion_bookkeeping_fails() -> None:
    repository = _FakeRepository()
    repository.complete_error = PostgresError("db down")
    recorder = _FakeRecorder()
    service = _service(repository, recorder)

    outcome = _record(service)

    assert outcome is InteractionOutcome.RECORDED
    assert len(recorder.recorded) == 1


def test_record_interaction_reports_in_progress_when_completion_is_superseded() -> None:
    repository = _FakeRepository()
    repository.complete_override = False
    recorder = _FakeRecorder()
    service = _service(repository, recorder)

    outcome = _record(service)

    assert outcome is InteractionOutcome.IN_PROGRESS
    assert len(recorder.recorded) == 1


def test_record_interaction_rejects_an_event_id_reused_for_a_different_payload() -> (
    None
):
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    service = _service(repository, recorder)
    _record(service)

    with pytest.raises(ValueError, match="different user, post or kind"):
        service.record_interaction("evt-1", "user-2", "post-1", InteractionKind.LIKE)

    with pytest.raises(ValueError, match="different user, post or kind"):
        service.record_interaction("evt-1", "user-1", "post-2", InteractionKind.LIKE)

    with pytest.raises(ValueError, match="different user, post or kind"):
        service.record_interaction("evt-1", "user-1", "post-1", InteractionKind.VIEW)


def test_cleanup_validates_its_inputs() -> None:
    service = _service(_FakeRepository(), _FakeRecorder())

    with pytest.raises(ValueError, match="batch_limit"):
        service.cleanup(0, 30)
    with pytest.raises(ValueError, match="batch_limit"):
        service.cleanup(10001, 30)
    with pytest.raises(ValueError, match="retention_days"):
        service.cleanup(10, 0)
    with pytest.raises(ValueError, match="retention_days"):
        service.cleanup(10, 366)


def test_cleanup_deletes_rows_older_than_the_retention() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    service = _service(repository, recorder)
    service.record_interaction("evt-old", "user-1", "post-1", InteractionKind.LIKE)
    service.record_interaction("evt-fresh", "user-1", "post-1", InteractionKind.LIKE)
    repository.backdate_completed_at("evt-old", datetime.now(UTC) - timedelta(days=31))

    before = datetime.now(UTC) - timedelta(days=30)
    deleted = service.cleanup(100, 30)
    after = datetime.now(UTC) - timedelta(days=30)

    assert deleted == 1
    assert repository.get("user-interactions", "evt-old") is None
    assert repository.get("user-interactions", "evt-fresh") is not None
    assert repository.cleanup_calls[0][0] == 100
    assert before <= repository.cleanup_calls[0][1] <= after


def test_record_interaction_marks_postgres_failures() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    recorder.error = PostgresError("boom")
    service = _service(repository, recorder)

    with pytest.raises(PostgresError):
        _record(service)

    event = repository.get("user-interactions", "evt-1")
    assert event is not None
    assert event.status is InteractionEventStatus.FAILED
    assert event.last_error == "boom"


def test_record_interaction_marks_unindexed_post_failures() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    recorder.error = PostNotIndexedError("post 'post-1' is not indexed")
    service = _service(repository, recorder)

    with pytest.raises(PostNotIndexedError):
        _record(service)

    event = repository.get("user-interactions", "evt-1")
    assert event is not None
    assert event.status is InteractionEventStatus.FAILED


def test_record_interaction_leaves_unexpected_failures_processing() -> None:
    repository = _FakeRepository()
    recorder = _FakeRecorder()
    recorder.error = RuntimeError("boom")
    service = _service(repository, recorder)

    with pytest.raises(RuntimeError):
        _record(service)

    event = repository.get("user-interactions", "evt-1")
    assert event is not None
    assert event.status is InteractionEventStatus.PROCESSING
    assert event.last_error == ""
