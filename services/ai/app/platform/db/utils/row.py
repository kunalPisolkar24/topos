from typing import Any

from ..errors import DbError


def changed(row: tuple[Any, ...] | None) -> bool:
    return bool(row[0]) if row is not None else False


def require_row(row: tuple[Any, ...] | None, message: str) -> tuple[Any, ...]:
    if row is None:
        raise DbError(f"{message}: no row returned")
    return row
