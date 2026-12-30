from dataclasses import dataclass

from ..users.users import RecommendMode


@dataclass(frozen=True)
class FeedCursor:
    score: float
    post_id: str
    mode: RecommendMode


@dataclass(frozen=True)
class ExplorerCursor:
    seed: int
    depth: int
    exploit_score: float | None
    exploit_post_id: str | None
    explore_score: float | None
    explore_post_id: str | None
