from fastapi import FastAPI

from .api import api_router
from .boot import lifespan
from .middlewares import APIKeyMiddleware, RequestTelemetryMiddleware
from .observability.logger import configure_logging

# Early JSON logger at INFO with blank identity; the lifespan re-configures
# with the resolved level and identity before anything serves.
configure_logging()


app = FastAPI(title="Document Parser", lifespan=lifespan)
app.add_middleware(RequestTelemetryMiddleware)
app.add_middleware(APIKeyMiddleware)
app.include_router(api_router)
