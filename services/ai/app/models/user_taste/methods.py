import math
from collections.abc import Sequence
from datetime import UTC, datetime

from .user_taste import UserTasteProfile
from .validations import validate_fold_inputs


def _renormalize(vector: list[float]) -> list[float]:
    norm = math.sqrt(sum(component**2 for component in vector))
    if norm == 0:
        return vector
    return [component / norm for component in vector]


def fold_profile(
    previous: UserTasteProfile | None,
    *,
    user_id: str,
    post_id: str,
    post_dense: Sequence[float],
    post_tags: Sequence[str],
    weight: float,
    embedding_model: str,
    tag_weight_cap: float,
    max_tags: int,
    seen_cap: int,
) -> UserTasteProfile:
    validate_fold_inputs(
        previous,
        user_id=user_id,
        post_dense=post_dense,
        weight=weight,
        tag_weight_cap=tag_weight_cap,
        max_tags=max_tags,
        seen_cap=seen_cap,
    )

    compatible = (
        previous is not None
        and previous.embedding_model == embedding_model
        and len(previous.dense_vector) == len(post_dense)
    )
    total = previous.total_weight if compatible and previous is not None else 0.0
    prev_dense: Sequence[float] = (
        previous.dense_vector
        if compatible and previous is not None
        else [0.0] * len(post_dense)
    )
    dense = _renormalize(
        [
            (prev * total + post * weight) / (total + weight)
            for prev, post in zip(prev_dense, post_dense, strict=True)
        ]
    )

    tag_weights = dict(previous.tag_weights) if previous is not None else {}
    for raw_tag in post_tags:
        tag = raw_tag.strip().lower()
        if not tag:
            continue
        if tag not in tag_weights and len(tag_weights) >= max_tags:
            weakest = min(tag_weights.items(), key=lambda item: item[1])[0]
            tag_weights.pop(weakest)
        tag_weights[tag] = min(tag_weights.get(tag, 0.0) + weight, tag_weight_cap)

    seen_source = previous.seen_post_ids if previous is not None else ()
    seen = [entry for entry in seen_source if entry != post_id]
    seen = (seen + [post_id])[-seen_cap:]

    now = datetime.now(UTC)
    created_at = previous.created_at if previous is not None else now
    return UserTasteProfile(
        user_id=user_id,
        total_weight=total + weight,
        dense_vector=tuple(dense),
        tag_weights=tag_weights,
        seen_post_ids=tuple(seen),
        embedding_model=embedding_model,
        created_at=created_at,
        updated_at=now,
    )
