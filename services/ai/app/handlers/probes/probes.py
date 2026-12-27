from fastapi import Request, Response
from fastapi.responses import JSONResponse

from ...platform.postgres.errors import PostgresError
from ..utils.provider import postgres_provider


def health() -> dict[str, str]:
    return {"status": "ok"}


def ready(http_request: Request) -> Response:
    try:
        postgres_provider(http_request).ping()
    except PostgresError:
        return JSONResponse(status_code=503, content={"status": "not_ready"})
    return JSONResponse(status_code=200, content={"status": "ready"})
