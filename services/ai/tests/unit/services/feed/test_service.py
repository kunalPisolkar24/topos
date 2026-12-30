from collections.abc import Sequence
from datetime import UTC, datetime, timedelta

import pytest

from app.models.feed.feed import ExplorerCursor, FeedCursor
from app.models.feed.methods import encode_explorer_cursor, encode_feed_cursor
from app.models.user_taste.user_taste import UserTasteProfile
from app.models.users.users import RecommendMode
from app.platform.vector.inputs import ChunkHit, FeedCandidate, PostIndexInput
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
    def __init__(
        self,
        candidates: list[FeedCandidate],
        explore_candidates: list[FeedCandidate] | None = None,
    ) -> None:
        self.candidates = candidates
        self.explore_candidates = explore_candidates
        self.calls: list[dict[str, object]] = []

    def ping(self) -> None:
        pass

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

    def search_chunks(self, query: str, *, limit: int) -> list[ChunkHit]:
        raise AssertionError("feed must not search chunks")

    def get_post_chunks(self, post_id: str) -> list[ChunkHit]:
        raise AssertionError("feed must not fetch chunks")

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
        if tuple(dense) != (1.0, 0.0, 0.0) and self.explore_candidates is not None:
            return list(self.explore_candidates)
        return list(self.candidates)


def _service(
    profile: UserTasteProfile | None,
    candidates: list[FeedCandidate],
    explore_candidates: list[FeedCandidate] | None = None,
) -> tuple[FeedServiceImpl, _FakeProfiles, _FakePostIndex]:
    profiles = _FakeProfiles(profile)
    post_index = _FakePostIndex(candidates, explore_candidates)
    service = FeedServiceImpl(
        FeedDependencies(
            profiles=profiles,
            post_index=post_index,
            embedding_model=_MODEL,
            vector_size=3,
            default_recency_days=60,
            fresh_recency_days=14,
            window=500,
            explorer_interval=4,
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


def _explore_candidates() -> list[FeedCandidate]:
    return [
        FeedCandidate(post_id="wild-2", tags=("rust",), score=0.2),
        FeedCandidate(post_id="wild-1", tags=("rust",), score=0.4),
    ]


def test_explorer_weaves_every_fourth_slot() -> None:
    service, _, post_index = _service(_profile(), _candidates(), _explore_candidates())

    first = service.recommend("user-1", RecommendMode.EXPLORER, None, 4)

    assert first.post_ids == ["post-1", "post-2", "post-3", "wild-1"]
    assert first.next_cursor is not None
    assert first.reasons == {
        "post-1": "Because you engage with rust posts",
        "post-2": "Because you engage with go posts",
    }
    exploit_call, explore_call = post_index.calls[0], post_index.calls[1]
    assert exploit_call["exclude_post_ids"] == ("seen-1",)
    assert explore_call["exclude_post_ids"] == (
        "seen-1",
        "post-1",
        "post-2",
        "post-3",
        "post-4",
    )

    second = service.recommend("user-1", RecommendMode.EXPLORER, first.next_cursor, 4)

    assert second.post_ids == ["post-4", "wild-2"]
    assert second.next_cursor is None
    assert set(first.post_ids).isdisjoint(second.post_ids)


def test_explorer_seed_is_stable_within_a_session_and_changes_on_refresh() -> None:
    service, _, post_index = _service(_profile(), _candidates(), _explore_candidates())

    first = service.recommend("user-1", RecommendMode.EXPLORER, None, 4)
    service.recommend("user-1", RecommendMode.EXPLORER, first.next_cursor, 4)
    refreshed = service.recommend("user-1", RecommendMode.EXPLORER, None, 4)

    vectors = [call["dense"] for call in post_index.calls]
    explore_vectors = [vectors[1], vectors[3], vectors[5]]
    assert explore_vectors[0] == explore_vectors[1]
    assert explore_vectors[0] != (1.0, 0.0, 0.0)
    assert explore_vectors[2] != explore_vectors[0]
    assert refreshed.post_ids == first.post_ids


def test_explorer_backfills_from_exploit_when_explore_is_empty() -> None:
    service, _, _ = _service(_profile(), _candidates(), [])

    page = service.recommend("user-1", RecommendMode.EXPLORER, None, 4)

    assert page.post_ids == ["post-1", "post-2", "post-3", "post-4"]
    assert page.next_cursor is None
    assert page.total == 4


def test_explorer_stops_at_the_depth_cap() -> None:
    service, _, _ = _service(_profile(), _candidates(), _explore_candidates())
    cursor = encode_explorer_cursor(
        ExplorerCursor(
            seed=42,
            depth=498,
            exploit_score=None,
            exploit_post_id=None,
            explore_score=None,
            explore_post_id=None,
        )
    )

    page = service.recommend("user-1", RecommendMode.EXPLORER, cursor, 10)

    assert page.post_ids == ["post-1", "wild-1"]
    assert page.total == 2
    assert page.next_cursor is None


def test_explorer_cold_start_returns_an_empty_page() -> None:
    service, _, post_index = _service(None, _candidates(), _explore_candidates())

    page = service.recommend("user-1", RecommendMode.EXPLORER, None, 4)

    assert page.post_ids == []
    assert page.total == 0
    assert page.next_cursor is None
    assert post_index.calls == []


def test_explorer_invalid_cursor_raises() -> None:
    service, _, _ = _service(_profile(), _candidates(), _explore_candidates())

    with pytest.raises(ValueError, match="invalid feed cursor"):
        service.recommend("user-1", RecommendMode.EXPLORER, "bogus", 4)

    default_cursor = encode_feed_cursor(
        FeedCursor(score=0.9, post_id="post-1", mode=RecommendMode.DEFAULT)
    )
    with pytest.raises(ValueError, match="invalid feed cursor"):
        service.recommend("user-1", RecommendMode.EXPLORER, default_cursor, 4)
