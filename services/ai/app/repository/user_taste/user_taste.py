from collections.abc import Sequence
from typing import Any

from psycopg import Connection
from psycopg.types.json import Jsonb

from ...models.user_taste.methods import fold_profile
from ...models.user_taste.user_taste import UserTasteProfile
from ...models.user_taste.validations import validate_fold_inputs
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


def _fetch_profile_row(conn: Connection, user_id: str) -> tuple[Any, ...] | None:
    return conn.execute(
        "SELECT * FROM user_taste_profiles_get(%s)",
        (user_id,),
    ).fetchone()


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
            row = _fetch_profile_row(conn, user_id)
        return _to_profile(row) if row is not None else None

    def fold(
        self,
        user_id: str,
        post_id: str,
        post_dense: Sequence[float],
        post_tags: Sequence[str],
        weight: float,
    ) -> UserTasteProfile:
        validate_fold_inputs(
            None,
            user_id=user_id,
            post_dense=post_dense,
            weight=weight,
            tag_weight_cap=self._tag_weight_cap,
            max_tags=self._max_tags,
            seen_cap=self._seen_cap,
        )
        with (
            db_errors("fold user taste profile"),
            self._db.connection() as conn,
        ):
            conn.execute(
                "SELECT user_taste_profiles_lock(%s)",
                (user_id,),
            )
            row = _fetch_profile_row(conn, user_id)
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
