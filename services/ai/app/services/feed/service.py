from datetime import UTC, datetime, timedelta

from ...models.feed.feed import (
    FeedCursor,
    build_reasons,
    decode_feed_cursor,
    encode_feed_cursor,
)
from ...models.users.users import RecommendMode
from .inputs import FeedDependencies, FeedPage


class FeedServiceImpl:
    def __init__(self, dependencies: FeedDependencies) -> None:
        self._profiles = dependencies.profiles
        self._post_index = dependencies.post_index
        self._embedding_model = dependencies.embedding_model
        self._vector_size = dependencies.vector_size
        self._default_recency_days = dependencies.default_recency_days
        self._fresh_recency_days = dependencies.fresh_recency_days
        self._window = dependencies.window

    def recommend(
        self,
        user_id: str,
        mode: RecommendMode,
        cursor: str | None,
        limit: int,
    ) -> FeedPage:
        anchor = decode_feed_cursor(cursor) if cursor is not None else None
        if anchor is not None and anchor.mode is not mode:
            raise ValueError("feed cursor mode does not match mode")
        profile = self._profiles.get(user_id)
        if (
            profile is None
            or profile.total_weight <= 0
            or profile.embedding_model != self._embedding_model
            or len(profile.dense_vector) != self._vector_size
        ):
            return FeedPage(post_ids=[], reasons={}, next_cursor=None, total=0)
        days = (
            self._fresh_recency_days
            if mode is RecommendMode.FRESH
            else self._default_recency_days
        )
        candidates = self._post_index.feed_candidates(
            profile.dense_vector,
            exclude_post_ids=profile.seen_post_ids,
            created_after=datetime.now(UTC) - timedelta(days=days),
            limit=self._window,
        )
        ordered = sorted(
            candidates, key=lambda candidate: (-candidate.score, candidate.post_id)
        )
        if anchor is not None:
            ordered = [
                candidate
                for candidate in ordered
                if candidate.score < anchor.score
                or (
                    candidate.score == anchor.score
                    and candidate.post_id > anchor.post_id
                )
            ]
        page = ordered[:limit]
        next_cursor = None
        if len(ordered) > limit:
            last = page[-1]
            next_cursor = encode_feed_cursor(
                FeedCursor(score=last.score, post_id=last.post_id, mode=mode)
            )
        return FeedPage(
            post_ids=[candidate.post_id for candidate in page],
            reasons=build_reasons(
                profile.tag_weights,
                {candidate.post_id: candidate.tags for candidate in page},
            ),
            next_cursor=next_cursor,
            total=len(ordered),
        )
