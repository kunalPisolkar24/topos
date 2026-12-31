import time
from contextlib import suppress

from ...platform.db.errors import DbError
from ...platform.db.interfaces import Db
from ..constants import DB_CONNECT_BUDGET_SECONDS, DB_CONNECT_RETRY_SECONDS


def wait_for_db(db: Db) -> None:
    deadline = time.monotonic() + DB_CONNECT_BUDGET_SECONDS
    while True:
        try:
            db.ping()
            return
        except DbError as exc:
            if time.monotonic() >= deadline:
                with suppress(DbError):
                    db.close()
                raise DbError(f"connect db: {exc}") from exc
            time.sleep(DB_CONNECT_RETRY_SECONDS)
