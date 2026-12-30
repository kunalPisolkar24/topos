import secrets
from collections.abc import Awaitable, Callable

import structlog
from fastapi import Request, Response
from fastapi.responses import JSONResponse
from starlette.middleware.base import BaseHTTPMiddleware

from .constants import API_KEY_HEADER, PROTECTED_PREFIX, REJECT_DETAIL

logger = structlog.get_logger(__name__)


def credential_matches(expected: str, candidate: str | None) -> bool:
    if candidate is None:
        return False
    try:
        candidate_bytes = candidate.encode("utf-8")
    except UnicodeEncodeError:
        return False
    return secrets.compare_digest(expected.encode("utf-8"), candidate_bytes)


class APIKeyMiddleware(BaseHTTPMiddleware):
    async def dispatch(
        self, request: Request, call_next: Callable[[Request], Awaitable[Response]]
    ) -> Response:
        path = request.url.path
        if path == PROTECTED_PREFIX or path.startswith(f"{PROTECTED_PREFIX}/"):
            candidate = request.headers.get(API_KEY_HEADER)
            settings = getattr(request.app.state, "settings", None)
            if settings is None or not credential_matches(settings.api_key, candidate):
                logger.warning(
                    "authentication rejected",
                    path=request.url.path,
                    reason="missing" if candidate is None else "invalid",
                )
                return JSONResponse(status_code=401, content={"detail": REJECT_DETAIL})
        return await call_next(request)
