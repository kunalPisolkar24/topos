from fastapi import FastAPI

from .api.router import api_router
from .boot.lifecycle import lifespan
from .handlers.middlewares.auth import APIKeyMiddleware
from .handlers.middlewares.telemetry import RequestTelemetryMiddleware
from .platform.observability.logger import configure_logging

configure_logging()


app = FastAPI(title="AI", lifespan=lifespan)
app.add_middleware(RequestTelemetryMiddleware)
app.add_middleware(APIKeyMiddleware)
app.include_router(api_router)
