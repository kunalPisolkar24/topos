from collections.abc import Sequence
from datetime import UTC, datetime

import pytest

from app.models.errors import ValidationError
from app.models.user_taste.methods import fold_profile
from app.models.user_taste.user_taste import UserTasteProfile

_NOW = datetime(2026, 12, 28, 10, 0, tzinfo=UTC)
_MODEL = "model-a"


def _previous(
    *,
    user_id: str = "user-1",
    total_weight: float = 1.0,
    dense_vector: tuple[float, ...] = (1.0, 0.0),
    tag_weights: dict[str, float] | None = None,
    seen_post_ids: tuple[str, ...] = ("post-0",),
    embedding_model: str = _MODEL,
    created_at: datetime = _NOW,
    updated_at: datetime = _NOW,
) -> UserTasteProfile:
    return UserTasteProfile(
        user_id=user_id,
        total_weight=total_weight,
        dense_vector=dense_vector,
        tag_weights={"go": 1.0} if tag_weights is None else tag_weights,
        seen_post_ids=seen_post_ids,
        embedding_model=embedding_model,
        created_at=created_at,
        updated_at=updated_at,
    )


def _fold(
    previous: UserTasteProfile | None = None,
    *,
    user_id: str = "user-1",
    post_id: str = "post-1",
    post_dense: Sequence[float] = (0.0, 1.0),
    post_tags: Sequence[str] = ("rust",),
    weight: float = 1.0,
    embedding_model: str = _MODEL,
    tag_weight_cap: float = 10.0,
    max_tags: int = 64,
    seen_cap: int = 200,
) -> UserTasteProfile:
    return fold_profile(
        previous,
        user_id=user_id,
        post_id=post_id,
        post_dense=post_dense,
        post_tags=post_tags,
        weight=weight,
        embedding_model=embedding_model,
        tag_weight_cap=tag_weight_cap,
        max_tags=max_tags,
        seen_cap=seen_cap,
    )


def test_first_fold_normalizes_the_post_vector() -> None:
    profile = _fold(post_dense=(3.0, 4.0), post_tags=("go", "rust"), weight=3.0)

    assert profile.user_id == "user-1"
    assert profile.dense_vector == pytest.approx((0.6, 0.8))
    assert profile.total_weight == 3.0
    assert profile.tag_weights == {"go": 3.0, "rust": 3.0}
    assert profile.seen_post_ids == ("post-1",)
    assert profile.embedding_model == _MODEL
    assert profile.created_at == profile.updated_at


def test_second_fold_moves_towards_the_new_post_by_weight() -> None:
    profile = _fold(_previous())

    assert profile.dense_vector == pytest.approx((2**-0.5, 2**-0.5))
    assert profile.total_weight == 2.0
    assert profile.tag_weights == {"go": 1.0, "rust": 1.0}
    assert profile.seen_post_ids == ("post-0", "post-1")
    assert profile.created_at == _NOW


def test_fold_weights_by_accumulated_total() -> None:
    profile = _fold(_previous(total_weight=3.0), weight=1.0)
    norm = (0.75**2 + 0.25**2) ** 0.5

    assert profile.dense_vector == pytest.approx((0.75 / norm, 0.25 / norm))
    assert profile.total_weight == 4.0


def test_tag_casing_is_normalized_when_folding() -> None:
    profile = _fold(post_tags=("Rust", "rust", " Go "), weight=2.0)

    assert profile.tag_weights == {"rust": 4.0, "go": 2.0}


def test_tag_weight_is_capped() -> None:
    profile = _fold(_previous(tag_weights={"go": 9.0}), post_tags=("go",), weight=3.0)

    assert profile.tag_weights == {"go": 10.0}


def test_new_tag_evicts_the_weakest_when_full() -> None:
    profile = _fold(
        _previous(tag_weights={"go": 5.0, "rust": 1.0}),
        post_tags=("python",),
        max_tags=2,
    )

    assert profile.tag_weights == {"go": 5.0, "python": 1.0}


def test_existing_tag_does_not_evict_when_full() -> None:
    profile = _fold(
        _previous(tag_weights={"go": 5.0, "rust": 1.0}),
        post_tags=("rust",),
        max_tags=2,
    )

    assert profile.tag_weights == {"go": 5.0, "rust": 2.0}


def test_empty_tags_are_skipped() -> None:
    profile = _fold(post_tags=("", "go"))

    assert profile.tag_weights == {"go": 1.0}


def test_seen_moves_the_post_to_the_end() -> None:
    profile = _fold(
        _previous(seen_post_ids=("post-1", "post-2", "post-3")),
        post_id="post-1",
    )

    assert profile.seen_post_ids == ("post-2", "post-3", "post-1")


def test_seen_is_capped_to_the_latest_entries() -> None:
    profile = _fold(_previous(seen_post_ids=("post-0", "post-2")), seen_cap=2)

    assert profile.seen_post_ids == ("post-2", "post-1")


def test_model_mismatch_resets_dense_but_keeps_tags_and_seen() -> None:
    profile = _fold(
        _previous(
            total_weight=5.0,
            tag_weights={"go": 5.0},
            embedding_model="old-model",
        ),
        post_dense=(0.0, 2.0),
        weight=2.0,
    )

    assert profile.dense_vector == pytest.approx((0.0, 1.0))
    assert profile.total_weight == 2.0
    assert profile.tag_weights == {"go": 5.0, "rust": 2.0}
    assert profile.seen_post_ids == ("post-0", "post-1")
    assert profile.embedding_model == _MODEL
    assert profile.created_at == _NOW


def test_dimension_mismatch_resets_dense_but_keeps_tags_and_seen() -> None:
    profile = _fold(_previous(dense_vector=(1.0, 0.0, 0.0)), post_dense=(0.0, 5.0))

    assert profile.dense_vector == pytest.approx((0.0, 1.0))
    assert profile.total_weight == 1.0
    assert profile.tag_weights == {"go": 1.0, "rust": 1.0}
    assert profile.seen_post_ids == ("post-0", "post-1")


def test_zero_post_vector_stays_zero() -> None:
    profile = _fold(post_dense=(0.0, 0.0))

    assert profile.dense_vector == (0.0, 0.0)
    assert profile.total_weight == 1.0


def test_non_positive_weight_raises() -> None:
    with pytest.raises(ValidationError):
        _fold(weight=0.0)


def test_empty_post_dense_raises() -> None:
    with pytest.raises(ValidationError):
        _fold(post_dense=())


def test_non_positive_tag_cap_raises() -> None:
    with pytest.raises(ValidationError):
        _fold(tag_weight_cap=0.0)


def test_max_tags_below_one_raises() -> None:
    with pytest.raises(ValidationError):
        _fold(max_tags=0)


def test_seen_cap_below_one_raises() -> None:
    with pytest.raises(ValidationError):
        _fold(seen_cap=0)


def test_previous_profile_for_another_user_raises() -> None:
    with pytest.raises(ValidationError):
        _fold(_previous(user_id="user-2"))
