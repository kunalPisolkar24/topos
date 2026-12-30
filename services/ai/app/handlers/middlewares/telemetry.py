from collections.abc import Awaitable, Callable

from fastapi import Request, Response
from starlette.middleware.base import BaseHTTPMiddleware


class RequestTelemetryMiddleware(BaseHTTPMiddleware):
    async def dispatch(
        self, request: Request, call_next: Callable[[Request], Awaitable[Response]]
    ) -> Response:
        observability = getattr(request.app.state, "observability", None)
        if observability is None:
            return await call_next(request)
        with observability.track_request():
            return await call_next(request)
