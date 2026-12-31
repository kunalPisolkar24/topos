import math
import random

from ....models.user_taste.user_taste import UserTasteProfile
from ....platform.vector.inputs import FeedCandidate


def is_cold_profile(
    profile: UserTasteProfile | None, model: str, vector_size: int
) -> bool:
    return (
        profile is None
        or profile.total_weight <= 0
        or profile.embedding_model != model
        or len(profile.dense_vector) != vector_size
    )


def order_candidates(candidates: list[FeedCandidate]) -> list[FeedCandidate]:
    return sorted(
        candidates, key=lambda candidate: (-candidate.score, candidate.post_id)
    )


def after_anchor(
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


def random_vector(seed: int, size: int) -> tuple[float, ...]:
    rng = random.Random(seed)
    vector = [rng.gauss(0.0, 1.0) for _ in range(size)]
    norm = math.sqrt(sum(component**2 for component in vector))
    if norm == 0:
        return tuple(vector)
    return tuple(component / norm for component in vector)
