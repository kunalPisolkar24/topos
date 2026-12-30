from dataclasses import dataclass
from datetime import datetime


@dataclass(frozen=True)
class UserTasteProfile:
    user_id: str
    total_weight: float
    dense_vector: tuple[float, ...]
    tag_weights: dict[str, float]
    seen_post_ids: tuple[str, ...]
    embedding_model: str
    created_at: datetime
    updated_at: datetime
