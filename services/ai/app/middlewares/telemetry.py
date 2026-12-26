"""Request bracket and transport refusal recording at the HTTP edge."""

from collections.abc import Awaitable, Callable

from fastapi import Request, Response
from fastapi.responses import JSONResponse
from starlette.middleware.base import BaseHTTPMiddleware

from ..handlers.errors import TransportRejection


class RequestTelemetryMiddleware(BaseHTTPMiddleware):
    async def dispatch(
        self, request: Request, call_next: Callable[[Request], Awaitable[Response]]
    ) -> Response:
        observability = request.app.state.observability
        with observability.track_request():
            try:
                return await call_next(request)
            except TransportRejection as rejection:
                observability.record_rejection(rejection.reason)
                return JSONResponse(
                    status_code=rejection.status_code, content={"detail": rejection.detail}
                )
