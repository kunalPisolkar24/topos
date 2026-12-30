from dataclasses import dataclass
from datetime import UTC, datetime, timedelta
from typing import Any, cast
from uuid import UUID, uuid4

import pytest

from app.models.post_index_events.post_index_events import (
    PostIndexEvent,
    PostIndexEventOperation,
    PostIndexEventStatus,
)
from app.platform.embedding.errors import EmbeddingError
from app.platform.postgres.errors import PostgresError
from app.platform.vector.errors import VectorStoreError
from app.platform.vector.inputs import IndexedPostVector, PostIndexInput
from app.platform.vector.interfaces import PostIndex
from app.services.post_index_events.inputs import (
    PostIndexEventDependencies,
    PostIndexOutcome,
)
from app.services.post_index_events.service import PostIndexEventServiceImpl

_LEASE = timedelta(seconds=120)


@dataclass
class _Record:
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

    def snapshot(self) -> PostIndexEvent:
        return PostIndexEvent(
            consumer=self.consumer,
            event_id=self.event_id,
            post_id=self.post_id,
            operation=self.operation,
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
        post_id: str,
        operation: PostIndexEventOperation,
        claim_token: UUID,
    ) -> bool:
        key = (consumer, event_id)
        if key in self.records:
            return False
        now = datetime.now(UTC)
        self.records[key] = _Record(
            consumer=consumer,
            event_id=event_id,
            post_id=post_id,
            operation=operation,
            status=PostIndexEventStatus.PROCESSING,
            attempts=1,
            claim_token=claim_token,
            claimed_at=now,
            completed_at=None,
            last_error="",
            created_at=now,
            updated_at=now,
        )
        return True

    def get(self, consumer: str, event_id: str) -> PostIndexEvent | None:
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
            PostIndexEventStatus.PROCESSING,
            PostIndexEventStatus.FAILED,
        ):
            return False
        now = datetime.now(UTC)
        record.status = PostIndexEventStatus.PROCESSING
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
        if record.status is not PostIndexEventStatus.PROCESSING:
            return False
        now = datetime.now(UTC)
        record.status = PostIndexEventStatus.COMPLETED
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
        if record.status is not PostIndexEventStatus.PROCESSING:
            return False
        record.status = PostIndexEventStatus.FAILED
        record.last_error = error
        record.updated_at = datetime.now(UTC)
        return True

    def cleanup(self, batch_limit: int, cutoff: datetime) -> int:
        self.cleanup_calls.append((batch_limit, cutoff))
        stale = [
            key
            for key, record in self.records.items()
            if (
                record.status is PostIndexEventStatus.COMPLETED
                and record.completed_at is not None
                and record.completed_at < cutoff
            )
            or (
                record.status is PostIndexEventStatus.FAILED
                and record.updated_at < cutoff
            )
            or (
                record.status is PostIndexEventStatus.PROCESSING
                and record.claimed_at < cutoff
            )
        ]
        for key in stale[:batch_limit]:
            del self.records[key]
        return min(len(stale), batch_limit)

    def age_claimed_at(self, event_id: str, age: timedelta) -> None:
        record = self.records[("posts-indexer", event_id)]
        record.claimed_at = datetime.now(UTC) - age

    def backdate_completed_at(self, event_id: str, when: datetime) -> None:
        self.records[("posts-indexer", event_id)].completed_at = when


class _FakePostIndex:
    def __init__(self) -> None:
        self.indexed: list[PostIndexInput] = []
        self.deleted: list[str] = []
        self.index_error: Exception | None = None
        self.delete_error: Exception | None = None

    def ping(self) -> None:
        pass

    def ensure_collection(self) -> None:
        pass

    def index_post(self, post: PostIndexInput) -> None:
        if self.index_error is not None:
            raise self.index_error
        self.indexed.append(post)

    def delete_post(self, post_id: str) -> None:
        if self.delete_error is not None:
            raise self.delete_error
        self.deleted.append(post_id)

    def search(self, query: str, *, offset: int, limit: int) -> list[str]:
        return []

    def related(self, post_id: str) -> list[str]:
        return []

    def get_post_vector(self, post_id: str) -> IndexedPostVector | None:
        return None

    def close(self) -> None:
        pass


def _post(post_id: str = "post-1") -> PostIndexInput:
    return PostIndexInput(post_id=post_id, title="Title", body="Body")


def _service(
    repository: _FakeRepository, post_index: _FakePostIndex
) -> PostIndexEventServiceImpl:
    return PostIndexEventServiceImpl(
        PostIndexEventDependencies(
            events=cast(Any, repository),
            post_index=cast(PostIndex, cast(object, post_index)),
            lease=_LEASE,
        )
    )


def test_index_post_indexes_and_completes_the_event() -> None:
    repository = _FakeRepository()
    post_index = _FakePostIndex()
    service = _service(repository, post_index)
    post = _post()

    outcome = service.index_post("evt-1", post)

    assert outcome is PostIndexOutcome.INDEXED
    assert post_index.indexed == [post]
    event = repository.get("posts-indexer", "evt-1")
    assert event is not None
    assert event.status is PostIndexEventStatus.COMPLETED


def test_index_post_skips_embedding_a_completed_duplicate() -> None:
    repository = _FakeRepository()
    post_index = _FakePostIndex()
    service = _service(repository, post_index)

    service.index_post("evt-1", _post())
    outcome = service.index_post("evt-1", _post())

    assert outcome is PostIndexOutcome.DUPLICATE
    assert len(post_index.indexed) == 1


def test_index_post_reports_a_fresh_claim_as_in_progress() -> None:
    repository = _FakeRepository()
    post_index = _FakePostIndex()
    service = _service(repository, post_index)
    repository.create(
        "posts-indexer",
        "evt-1",
        "post-1",
        PostIndexEventOperation.INDEX,
        uuid4(),
    )

    outcome = service.index_post("evt-1", _post())

    assert outcome is PostIndexOutcome.IN_PROGRESS
    assert post_index.indexed == []


def test_index_post_reclaims_a_stale_claim() -> None:
    repository = _FakeRepository()
    post_index = _FakePostIndex()
    service = _service(repository, post_index)
    repository.create(
        "posts-indexer",
        "evt-1",
        "post-1",
        PostIndexEventOperation.INDEX,
        uuid4(),
    )
    repository.age_claimed_at("evt-1", _LEASE + timedelta(seconds=1))

    outcome = service.index_post("evt-1", _post())

    assert outcome is PostIndexOutcome.INDEXED
    event = repository.get("posts-indexer", "evt-1")
    assert event is not None
    assert event.attempts == 2


def test_index_post_reports_in_progress_when_the_reclaim_races() -> None:
    repository = _FakeRepository()
    post_index = _FakePostIndex()
    service = _service(repository, post_index)
    repository.create(
        "posts-indexer",
        "evt-1",
        "post-1",
        PostIndexEventOperation.INDEX,
        uuid4(),
    )
    repository.age_claimed_at("evt-1", _LEASE + timedelta(seconds=1))
    repository.fail_next_reclaim = True

    outcome = service.index_post("evt-1", _post())

    assert outcome is PostIndexOutcome.IN_PROGRESS
    assert post_index.indexed == []


def test_index_post_marks_a_failed_attempt_and_reclaims_it_on_retry() -> None:
    repository = _FakeRepository()
    post_index = _FakePostIndex()
    post_index.index_error = EmbeddingError("x" * 600)
    service = _service(repository, post_index)

    with pytest.raises(EmbeddingError):
        service.index_post("evt-1", _post())

    event = repository.get("posts-indexer", "evt-1")
    assert event is not None
    assert event.status is PostIndexEventStatus.FAILED
    assert len(event.last_error) == 500

    post_index.index_error = None
    outcome = service.index_post("evt-1", _post())

    assert outcome is PostIndexOutcome.INDEXED
    retried = repository.get("posts-indexer", "evt-1")
    assert retried is not None
    assert retried.attempts == 2


def test_index_post_failure_surfaces_when_fail_bookkeeping_also_fails() -> None:
    repository = _FakeRepository()
    repository.fail_error = PostgresError("db down")
    post_index = _FakePostIndex()
    post_index.index_error = EmbeddingError("embed boom")
    service = _service(repository, post_index)

    with pytest.raises(EmbeddingError, match="embed boom"):
        service.index_post("evt-1", _post())


def test_index_post_succeeds_when_completion_bookkeeping_fails() -> None:
    repository = _FakeRepository()
    repository.complete_error = PostgresError("db down")
    post_index = _FakePostIndex()
    service = _service(repository, post_index)

    outcome = service.index_post("evt-1", _post())

    assert outcome is PostIndexOutcome.INDEXED
    assert len(post_index.indexed) == 1


def test_index_post_reports_in_progress_when_completion_is_superseded() -> None:
    repository = _FakeRepository()
    repository.complete_override = False
    post_index = _FakePostIndex()
    service = _service(repository, post_index)

    outcome = service.index_post("evt-1", _post())

    assert outcome is PostIndexOutcome.IN_PROGRESS
    assert len(post_index.indexed) == 1


def test_index_post_rejects_an_event_id_reused_for_another_post() -> None:
    repository = _FakeRepository()
    post_index = _FakePostIndex()
    service = _service(repository, post_index)
    service.index_post("evt-1", _post("post-1"))

    with pytest.raises(ValueError, match="different post or operation"):
        service.index_post("evt-1", _post("post-2"))

    with pytest.raises(ValueError, match="different post or operation"):
        service.delete_post("evt-1", "post-1")


def test_delete_post_deletes_once_and_skips_the_duplicate() -> None:
    repository = _FakeRepository()
    post_index = _FakePostIndex()
    service = _service(repository, post_index)

    assert service.delete_post("evt-1", "post-1") is PostIndexOutcome.INDEXED
    assert service.delete_post("evt-1", "post-1") is PostIndexOutcome.DUPLICATE
    assert post_index.deleted == ["post-1"]


def test_delete_post_marks_a_failed_attempt() -> None:
    repository = _FakeRepository()
    post_index = _FakePostIndex()
    post_index.delete_error = VectorStoreError("qdrant down")
    service = _service(repository, post_index)

    with pytest.raises(VectorStoreError):
        service.delete_post("evt-1", "post-1")

    event = repository.get("posts-indexer", "evt-1")
    assert event is not None
    assert event.status is PostIndexEventStatus.FAILED
    assert event.last_error == "qdrant down"


def test_cleanup_validates_its_inputs() -> None:
    service = _service(_FakeRepository(), _FakePostIndex())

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
    post_index = _FakePostIndex()
    service = _service(repository, post_index)
    service.index_post("evt-old", _post())
    service.index_post("evt-fresh", _post())
    repository.backdate_completed_at("evt-old", datetime.now(UTC) - timedelta(days=31))

    before = datetime.now(UTC) - timedelta(days=30)
    deleted = service.cleanup(100, 30)
    after = datetime.now(UTC) - timedelta(days=30)

    assert deleted == 1
    assert repository.get("posts-indexer", "evt-old") is None
    assert repository.get("posts-indexer", "evt-fresh") is not None
    assert repository.cleanup_calls[0][0] == 100
    assert before <= repository.cleanup_calls[0][1] <= after
