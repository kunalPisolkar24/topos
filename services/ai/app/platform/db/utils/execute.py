from typing import Any, LiteralString

from ..errors import db_errors
from ..interfaces import Db
from .row import changed, require_row


def fetch_one(
    db: Db, operation: str, sql: LiteralString, params: tuple[Any, ...]
) -> tuple[Any, ...] | None:
    with db_errors(operation), db.connection() as conn:
        return conn.execute(sql, params).fetchone()


def execute_changed(
    db: Db, operation: str, sql: LiteralString, params: tuple[Any, ...]
) -> bool:
    with db_errors(operation), db.connection() as conn:
        row = conn.execute(sql, params).fetchone()
    return changed(row)


def execute_count(
    db: Db, operation: str, sql: LiteralString, params: tuple[Any, ...]
) -> int:
    with db_errors(operation), db.connection() as conn:
        row = require_row(conn.execute(sql, params).fetchone(), operation)
    return int(row[0])
