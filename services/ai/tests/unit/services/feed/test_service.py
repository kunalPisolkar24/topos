from collections.abc import Sequence
from datetime import UTC, datetime, timedelta

import pytest

from app.models.feed.feed import FeedCursor, encode_feed_cursor
from app.models.user_taste.user_taste import UserTasteProfile
from app.models.users.users import RecommendMode
from app.platform.vector.inputs import FeedCandidate, PostIndexInput
from app.services.feed.inputs import FeedDependencies
from app.services.feed.service import FeedServiceImpl

_MODEL = "test-model"
_NOW = datetime(2026, 1, 15, tzinfo=UTC)


def _profile(
    *,
    total_weight: float = 5.0,
    dense_vector: tuple[float, ...] = (1.0, 0.0, 0.0),
    embedding_model: str = _MODEL,
) -> UserTasteProfile:
    return UserTasteProfile(
        user_id="user-1",
        total_weight=total_weight,
        dense_vector=dense_vector,
        tag_weights={"go": 2.0, "rust": 5.0},
        seen_post_ids=("seen-1",),
        embedding_model=embedding_model,
        created_at=_NOW,
        updated_at=_NOW,
    )


class _FakeProfiles:
    def __init__(self, profile: UserTasteProfile | None) -> None:
        self.profile = profile
        self.get_calls: list[str] = []

    def get(self, user_id: str) -> UserTasteProfile | None:
        self.get_calls.append(user_id)
        return self.profile

    def fold(
        self,
        user_id: str,
        post_id: str,
        post_dense: Sequence[float],
        post_tags: Sequence[str],
        weight: float,
    ) -> UserTasteProfile:
        raise AssertionError("feed must not fold profiles")


class _FakePostIndex:
    def __init__(self, candidates: list[FeedCandidate]) -> None:
        self.candidates = candidates
        self.calls: list[dict[str, object]] = []

    def ensure_collection(self) -> None:
        pass

    def index_post(self, post: PostIndexInput) -> None:
        raise AssertionError("feed must not index posts")

    def delete_post(self, post_id: str) -> None:
        raise AssertionError("feed must not delete posts")

    def search(self, query: str, *, offset: int, limit: int) -> list[str]:
        raise AssertionError("feed must rank by vector, not text search")

    def related(self, post_id: str) -> list[str]:
        raise AssertionError("feed must not fetch related posts")

    def get_post_vector(self, post_id: str) -> None:
        raise AssertionError("feed must not fetch post vectors")

    def close(self) -> None:
        pass

    def feed_candidates(
        self,
        dense: Sequence[float],
        *,
        exclude_post_ids: Sequence[str],
        created_after: datetime,
        limit: int,
    ) -> list[FeedCandidate]:
        self.calls.append(
            {
                "dense": tuple(dense),
                "exclude_post_ids": tuple(exclude_post_ids),
                "created_after": created_after,
                "limit": limit,
            }
        )
        return list(self.candidates)


def _service(
    profile: UserTasteProfile | None,
    candidates: list[FeedCandidate],
) -> tuple[FeedServiceImpl, _FakeProfiles, _FakePostIndex]:
    profiles = _FakeProfiles(profile)
    post_index = _FakePostIndex(candidates)
    service = FeedServiceImpl(
        FeedDependencies(
            profiles=profiles,
            post_index=post_index,
            embedding_model=_MODEL,
            vector_size=3,
            default_recency_days=60,
            fresh_recency_days=14,
            window=500,
        )
    )
    return service, profiles, post_index


def _candidates() -> list[FeedCandidate]:
    return [
        FeedCandidate(post_id="post-3", tags=("python",), score=0.5),
        FeedCandidate(post_id="post-1", tags=("go", "rust"), score=0.9),
        FeedCandidate(post_id="post-2", tags=("go",), score=0.5),
        FeedCandidate(post_id="post-4", tags=("rust",), score=0.1),
    ]


@pytest.mark.parametrize(
    "profile",
    [
        None,
        _profile(total_weight=0.0),
        _profile(embedding_model="other-model"),
        _profile(dense_vector=(1.0, 0.0)),
        _profile(dense_vector=()),
    ],
)
def test_cold_start_returns_an_empty_page(profile: UserTasteProfile | None) -> None:
    service, _, post_index = _service(profile, _candidates())

    page = service.recommend("user-1", RecommendMode.DEFAULT, None, 2)

    assert page.post_ids == []
    assert page.reasons == {}
    assert page.next_cursor is None
    assert page.total == 0
    assert post_index.calls == []


@pytest.mark.parametrize(
    "mode,days",
    [(RecommendMode.DEFAULT, 60), (RecommendMode.FRESH, 14)],
)
def test_recency_cutoff_depends_on_mode(mode: RecommendMode, days: int) -> None:
    service, _, post_index = _service(_profile(), _candidates())
    before = datetime.now(UTC)

    service.recommend("user-1", mode, None, 2)

    after = datetime.now(UTC)
    created_after = post_index.calls[0]["created_after"]
    assert isinstance(created_after, datetime)
    assert (
        before - timedelta(days=days) <= created_after <= after - timedelta(days=days)
    )
    assert post_index.calls[0]["dense"] == (1.0, 0.0, 0.0)
    assert post_index.calls[0]["exclude_post_ids"] == ("seen-1",)
    assert post_index.calls[0]["limit"] == 500


def test_pages_walk_the_ranking_and_end() -> None:
    service, _, _ = _service(_profile(), _candidates())

    first = service.recommend("user-1", RecommendMode.DEFAULT, None, 2)
    assert first.post_ids == ["post-1", "post-2"]
    assert first.total == 4
    assert first.next_cursor is not None
    assert first.reasons == {
        "post-1": "Because you engage with rust posts",
        "post-2": "Because you engage with go posts",
    }

    second = service.recommend("user-1", RecommendMode.DEFAULT, first.next_cursor, 2)
    assert second.post_ids == ["post-3", "post-4"]
    assert second.total == 2
    assert second.next_cursor is None
    assert set(first.post_ids).isdisjoint(second.post_ids)


def test_new_top_scoring_post_does_not_shift_the_next_page() -> None:
    service, _, post_index = _service(_profile(), _candidates())
    first = service.recommend("user-1", RecommendMode.DEFAULT, None, 2)

    post_index.candidates = [
        FeedCandidate(post_id="post-new", tags=("go",), score=0.99),
        FeedCandidate(post_id="post-1", tags=("go", "rust"), score=0.9),
        FeedCandidate(post_id="post-2", tags=("go",), score=0.5),
        FeedCandidate(post_id="post-3", tags=("python",), score=0.5),
        FeedCandidate(post_id="post-4", tags=("rust",), score=0.1),
    ]

    second = service.recommend("user-1", RecommendMode.DEFAULT, first.next_cursor, 2)

    assert second.post_ids == ["post-3", "post-4"]


def test_cursor_after_the_last_item_returns_an_empty_page() -> None:
    service, _, _ = _service(_profile(), _candidates())
    cursor = encode_feed_cursor(
        FeedCursor(score=0.1, post_id="post-4", mode=RecommendMode.DEFAULT)
    )

    page = service.recommend("user-1", RecommendMode.DEFAULT, cursor, 2)

    assert page.post_ids == []
    assert page.total == 0
    assert page.next_cursor is None


def test_invalid_cursor_raises() -> None:
    service, _, _ = _service(_profile(), _candidates())

    with pytest.raises(ValueError, match="invalid feed cursor"):
        service.recommend("user-1", RecommendMode.DEFAULT, "bogus", 2)


def test_cursor_mode_mismatch_raises() -> None:
    service, _, _ = _service(_profile(), _candidates())
    cursor = encode_feed_cursor(
        FeedCursor(score=0.9, post_id="post-1", mode=RecommendMode.FRESH)
    )

    with pytest.raises(ValueError, match="mode does not match"):
        service.recommend("user-1", RecommendMode.DEFAULT, cursor, 2)
