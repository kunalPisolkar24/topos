from collections.abc import Sequence
from typing import Any, cast

import pytest

from app.models.users.users import InteractionKind
from app.platform.postgres.errors import PostgresError
from app.platform.vector.errors import PostNotIndexedError, VectorStoreError
from app.platform.vector.inputs import IndexedPostVector
from app.services.user_taste.inputs import UserTasteDependencies
from app.services.user_taste.service import UserTasteRecorder

_INDEXED = IndexedPostVector(dense=(0.5, 0.5), tags=("go", "rust"))


class _FakePostIndex:
    def __init__(
        self,
        result: IndexedPostVector | None = _INDEXED,
        error: Exception | None = None,
    ) -> None:
        self._result = result
        self._error = error
        self.calls: list[str] = []

    def get_post_vector(self, post_id: str) -> IndexedPostVector | None:
        self.calls.append(post_id)
        if self._error is not None:
            raise self._error
        return self._result


class _FakeProfiles:
    def __init__(self, error: Exception | None = None) -> None:
        self._error = error
        self.calls: list[tuple[str, str, Sequence[float], Sequence[str], float]] = []

    def get(self, user_id: str) -> None:
        return None

    def fold(
        self,
        user_id: str,
        post_id: str,
        post_dense: Sequence[float],
        post_tags: Sequence[str],
        weight: float,
    ) -> None:
        self.calls.append((user_id, post_id, post_dense, post_tags, weight))
        if self._error is not None:
            raise self._error


def _recorder(post_index: _FakePostIndex, profiles: _FakeProfiles) -> UserTasteRecorder:
    return UserTasteRecorder(
        UserTasteDependencies(
            post_index=cast(Any, post_index),
            profiles=cast(Any, profiles),
            view_weight=1.5,
            like_weight=3.5,
            save_weight=5.5,
        )
    )


@pytest.mark.parametrize(
    ("kind", "weight"),
    [
        (InteractionKind.VIEW, 1.5),
        (InteractionKind.LIKE, 3.5),
        (InteractionKind.SAVE, 5.5),
    ],
)
def test_record_folds_with_the_kind_weight(
    kind: InteractionKind, weight: float
) -> None:
    post_index = _FakePostIndex()
    profiles = _FakeProfiles()
    recorder = _recorder(post_index, profiles)

    recorder.record("user-1", "post-1", kind)

    assert post_index.calls == ["post-1"]
    assert profiles.calls == [("user-1", "post-1", (0.5, 0.5), ("go", "rust"), weight)]


def test_record_raises_for_an_unindexed_post_without_folding() -> None:
    post_index = _FakePostIndex(result=None)
    profiles = _FakeProfiles()
    recorder = _recorder(post_index, profiles)

    with pytest.raises(PostNotIndexedError):
        recorder.record("user-1", "post-404", InteractionKind.LIKE)

    assert profiles.calls == []


def test_record_propagates_post_index_errors_without_folding() -> None:
    post_index = _FakePostIndex(error=VectorStoreError("store down"))
    profiles = _FakeProfiles()
    recorder = _recorder(post_index, profiles)

    with pytest.raises(VectorStoreError):
        recorder.record("user-1", "post-1", InteractionKind.VIEW)

    assert profiles.calls == []


def test_record_propagates_profile_store_errors() -> None:
    post_index = _FakePostIndex()
    profiles = _FakeProfiles(error=PostgresError("boom"))
    recorder = _recorder(post_index, profiles)

    with pytest.raises(PostgresError):
        recorder.record("user-1", "post-1", InteractionKind.SAVE)

    assert len(profiles.calls) == 1
