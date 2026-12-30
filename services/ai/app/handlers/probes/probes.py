from fastapi import Request, Response
from fastapi.responses import JSONResponse
from starlette.concurrency import run_in_threadpool

from ...platform.postgres.errors import PostgresError
from ...platform.vector.errors import VectorStoreError
from ..utils.provider import post_index_provider, postgres_provider


async def health() -> dict[str, str]:
    return {"status": "ok"}


async def ready(http_request: Request) -> Response:
    try:
        await run_in_threadpool(postgres_provider(http_request).ping)
        await run_in_threadpool(post_index_provider(http_request).ping)
    except (PostgresError, VectorStoreError):
        return JSONResponse(status_code=503, content={"status": "not_ready"})
    return JSONResponse(status_code=200, content={"status": "ready"})
