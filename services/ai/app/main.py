from fastapi import FastAPI

from .api import api_router
from .boot import lifespan
from .handlers.middlewares import APIKeyMiddleware, RequestTelemetryMiddleware
from .platform.observability.logger import configure_logging

configure_logging()


app = FastAPI(title="AI", lifespan=lifespan)
app.add_middleware(RequestTelemetryMiddleware)
app.add_middleware(APIKeyMiddleware)
app.include_router(api_router)
