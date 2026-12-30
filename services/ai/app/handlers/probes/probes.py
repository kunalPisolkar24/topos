from fastapi import Request, Response
from fastapi.responses import JSONResponse
from starlette.concurrency import run_in_threadpool

from ...platform.db.errors import DbError
from ...platform.vector.errors import VectorStoreError
from ..utils.provider import db_provider, post_index_provider


async def health() -> dict[str, str]:
    return {"status": "ok"}


async def ready(http_request: Request) -> Response:
    try:
        await run_in_threadpool(db_provider(http_request).ping)
        await run_in_threadpool(post_index_provider(http_request).ping)
    except (DbError, VectorStoreError):
        return JSONResponse(status_code=503, content={"status": "not_ready"})
    return JSONResponse(status_code=200, content={"status": "ready"})
