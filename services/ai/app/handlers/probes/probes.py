from fastapi import Request, Response
from fastapi.responses import JSONResponse
from starlette.concurrency import run_in_threadpool

from ...platform.postgres.errors import PostgresError
from ..utils.provider import postgres_provider


async def health() -> dict[str, str]:
    return {"status": "ok"}


async def ready(http_request: Request) -> Response:
    try:
        await run_in_threadpool(postgres_provider(http_request).ping)
    except PostgresError:
        return JSONResponse(status_code=503, content={"status": "not_ready"})
    return JSONResponse(status_code=200, content={"status": "ready"})
