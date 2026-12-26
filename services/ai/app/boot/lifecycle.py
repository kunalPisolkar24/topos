"""The lifespan: resolve once, wire state, flush observability on the way out."""

from collections.abc import AsyncGenerator
from contextlib import asynccontextmanager

import structlog
from fastapi import FastAPI

from ..config import deployment_flick
from ..observability import BuildObservabilityInput, build_observability_service
from ..observability.logger import configure_logging
from .wiring import build_processing, resolve_settings

logger = structlog.get_logger(__name__)


@asynccontextmanager
async def lifespan(app: FastAPI) -> AsyncGenerator[None]:
    flick = deployment_flick()
    settings = resolve_settings(flick)
    app.state.settings = settings
    configure_logging(
        settings.log_level,
        service=settings.otel_service_name,
        version=settings.otel_service_version or "dev",
        environment=str(flick),
    )
    obs = None
    try:
        obs = build_observability_service(
            BuildObservabilityInput(settings=settings, app=app, flick=flick)
        )
        app.state.observability = obs
        app.state.document_processing_service = build_processing(settings, obs)
        logger.info("config plane", plane=str(flick))
        logger.info("observability", realization=type(obs).__name__)
        yield
    finally:
        if obs is not None:
            logger.info("document parser shutdown complete")
            obs.shutdown()
