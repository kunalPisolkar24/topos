from collections.abc import Sequence
from typing import Any

from psycopg.types.json import Jsonb

from ...models.user_taste.methods import fold_profile
from ...models.user_taste.user_taste import UserTasteProfile
from ...platform.db.errors import db_errors
from ...platform.db.interfaces import Db
from ...platform.db.utils.row import require_row


def _to_profile(row: tuple[Any, ...]) -> UserTasteProfile:
    return UserTasteProfile(
        user_id=str(row[0]),
        total_weight=float(row[1]),
        dense_vector=tuple(float(value) for value in row[2]),
        tag_weights={str(tag): float(value) for tag, value in dict(row[3]).items()},
        seen_post_ids=tuple(str(value) for value in row[4]),
        embedding_model=str(row[5]),
        created_at=row[6],
        updated_at=row[7],
    )


class DbUserTasteRepository:
    def __init__(
        self,
        db: Db,
        *,
        embedding_model: str,
        tag_weight_cap: float,
        max_tags: int,
        seen_cap: int,
    ) -> None:
        self._db = db
        self._embedding_model = embedding_model
        self._tag_weight_cap = tag_weight_cap
        self._max_tags = max_tags
        self._seen_cap = seen_cap

    def get(self, user_id: str) -> UserTasteProfile | None:
        with (
            db_errors("get user taste profile"),
            self._db.connection() as conn,
        ):
            row = conn.execute(
                "SELECT * FROM user_taste_profiles_get(%s)",
                (user_id,),
            ).fetchone()
        if row is None:
            return None
        return _to_profile(row)

    def fold(
        self,
        user_id: str,
        post_id: str,
        post_dense: Sequence[float],
        post_tags: Sequence[str],
        weight: float,
    ) -> UserTasteProfile:
        if weight <= 0:
            raise ValueError("weight must be positive")
        if not post_dense:
            raise ValueError("post_dense must not be empty")
        with (
            db_errors("fold user taste profile"),
            self._db.connection() as conn,
        ):
            conn.execute(
                "SELECT user_taste_profiles_lock(%s)",
                (user_id,),
            )
            row = conn.execute(
                "SELECT * FROM user_taste_profiles_get(%s)",
                (user_id,),
            ).fetchone()
            previous = _to_profile(row) if row is not None else None
            folded = fold_profile(
                previous,
                user_id=user_id,
                post_id=post_id,
                post_dense=post_dense,
                post_tags=post_tags,
                weight=weight,
                embedding_model=self._embedding_model,
                tag_weight_cap=self._tag_weight_cap,
                max_tags=self._max_tags,
                seen_cap=self._seen_cap,
            )
            stored = require_row(
                conn.execute(
                    "SELECT * FROM user_taste_profiles_upsert(%s, %s, %s, %s, %s, %s)",
                    (
                        user_id,
                        folded.total_weight,
                        list(folded.dense_vector),
                        Jsonb(dict(folded.tag_weights)),
                        list(folded.seen_post_ids),
                        folded.embedding_model,
                    ),
                ).fetchone(),
                "fold user taste profile",
            )
        return _to_profile(stored)
