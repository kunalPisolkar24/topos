import math
import random
import secrets
from datetime import UTC, datetime, timedelta

from ...models.feed.feed import ExplorerCursor, FeedCursor
from ...models.feed.methods import (
    build_reasons,
    decode_explorer_cursor,
    decode_feed_cursor,
    encode_explorer_cursor,
    encode_feed_cursor,
)
from ...models.user_taste.user_taste import UserTasteProfile
from ...models.users.users import RecommendMode
from ...platform.vector.inputs import FeedCandidate
from .inputs import FeedDependencies, FeedPage


def _is_cold(profile: UserTasteProfile | None, model: str, vector_size: int) -> bool:
    return (
        profile is None
        or profile.total_weight <= 0
        or profile.embedding_model != model
        or len(profile.dense_vector) != vector_size
    )


def _ordered(candidates: list[FeedCandidate]) -> list[FeedCandidate]:
    return sorted(
        candidates, key=lambda candidate: (-candidate.score, candidate.post_id)
    )


def _after(
    ordered: list[FeedCandidate],
    score: float | None,
    post_id: str | None,
) -> list[FeedCandidate]:
    if score is None or post_id is None:
        return ordered
    return [
        candidate
        for candidate in ordered
        if candidate.score < score
        or (candidate.score == score and candidate.post_id > post_id)
    ]


def _random_vector(seed: int, size: int) -> tuple[float, ...]:
    rng = random.Random(seed)
    vector = [rng.gauss(0.0, 1.0) for _ in range(size)]
    norm = math.sqrt(sum(component**2 for component in vector))
    if norm == 0:
        return tuple(vector)
    return tuple(component / norm for component in vector)


class FeedServiceImpl:
    def __init__(self, dependencies: FeedDependencies) -> None:
        self._profiles = dependencies.profiles
        self._post_index = dependencies.post_index
        self._embedding_model = dependencies.embedding_model
        self._vector_size = dependencies.vector_size
        self._default_recency_days = dependencies.default_recency_days
        self._fresh_recency_days = dependencies.fresh_recency_days
        self._window = dependencies.window
        self._explorer_interval = dependencies.explorer_interval

    def recommend(
        self,
        user_id: str,
        mode: RecommendMode,
        cursor: str | None,
        limit: int,
    ) -> FeedPage:
        if mode is RecommendMode.EXPLORER:
            return self._recommend_explorer(user_id, cursor, limit)
        anchor = decode_feed_cursor(cursor) if cursor is not None else None
        if anchor is not None and anchor.mode is not mode:
            raise ValueError("feed cursor mode does not match mode")
        profile = self._profiles.get(user_id)
        if profile is None or _is_cold(
            profile, self._embedding_model, self._vector_size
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
        ordered = _ordered(candidates)
        if anchor is not None:
            ordered = _after(ordered, anchor.score, anchor.post_id)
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

    def _recommend_explorer(
        self,
        user_id: str,
        cursor: str | None,
        limit: int,
    ) -> FeedPage:
        state = decode_explorer_cursor(cursor) if cursor is not None else None
        profile = self._profiles.get(user_id)
        if profile is None or _is_cold(
            profile, self._embedding_model, self._vector_size
        ):
            return FeedPage(post_ids=[], reasons={}, next_cursor=None, total=0)
        depth = state.depth if state is not None else 0
        if depth >= self._window:
            return FeedPage(post_ids=[], reasons={}, next_cursor=None, total=0)
        seed = state.seed if state is not None else secrets.randbits(63)
        since = datetime.now(UTC) - timedelta(days=self._default_recency_days)
        exploit_ordered = _ordered(
            self._post_index.feed_candidates(
                profile.dense_vector,
                exclude_post_ids=profile.seen_post_ids,
                created_after=since,
                limit=self._window,
            )
        )
        exploit_remaining = _after(
            exploit_ordered,
            state.exploit_score if state is not None else None,
            state.exploit_post_id if state is not None else None,
        )
        explore_exclude = tuple(profile.seen_post_ids) + tuple(
            candidate.post_id for candidate in exploit_ordered
        )
        explore_ordered = _ordered(
            self._post_index.feed_candidates(
                _random_vector(seed, self._vector_size),
                exclude_post_ids=explore_exclude,
                created_after=since,
                limit=self._window,
            )
        )
        explore_remaining = _after(
            explore_ordered,
            state.explore_score if state is not None else None,
            state.explore_post_id if state is not None else None,
        )
        slots = min(limit, self._window - depth)
        served: list[tuple[FeedCandidate, bool]] = []
        exploit_index = 0
        explore_index = 0
        exploit_anchor: tuple[float | None, str | None] = (
            state.exploit_score if state is not None else None,
            state.exploit_post_id if state is not None else None,
        )
        explore_anchor: tuple[float | None, str | None] = (
            state.explore_score if state is not None else None,
            state.explore_post_id if state is not None else None,
        )
        for position in range(depth, depth + slots):
            want_explore = (position + 1) % self._explorer_interval == 0
            picked: tuple[FeedCandidate, bool] | None = None
            lanes = (True, False) if want_explore else (False, True)
            for is_explore in lanes:
                if is_explore and explore_index < len(explore_remaining):
                    picked = (explore_remaining[explore_index], True)
                    explore_index += 1
                    break
                if not is_explore and exploit_index < len(exploit_remaining):
                    picked = (exploit_remaining[exploit_index], False)
                    exploit_index += 1
                    break
            if picked is None:
                break
            served.append(picked)
            candidate, is_explore = picked
            if is_explore:
                explore_anchor = (candidate.score, candidate.post_id)
            else:
                exploit_anchor = (candidate.score, candidate.post_id)
        total = min(
            self._window - depth,
            len(exploit_remaining) + len(explore_remaining),
        )
        next_cursor = None
        if total > len(served):
            next_cursor = encode_explorer_cursor(
                ExplorerCursor(
                    seed=seed,
                    depth=depth + len(served),
                    exploit_score=exploit_anchor[0],
                    exploit_post_id=exploit_anchor[1],
                    explore_score=explore_anchor[0],
                    explore_post_id=explore_anchor[1],
                )
            )
        return FeedPage(
            post_ids=[candidate.post_id for candidate, _ in served],
            reasons=build_reasons(
                profile.tag_weights,
                {
                    candidate.post_id: candidate.tags
                    for candidate, is_explore in served
                    if not is_explore
                },
            ),
            next_cursor=next_cursor,
            total=total,
        )
