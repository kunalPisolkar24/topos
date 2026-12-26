from collections.abc import AsyncGenerator
from contextlib import asynccontextmanager

import structlog
from fastapi import FastAPI

from ..config import deployment_flick
from ..platform.observability import (
    BuildObservabilityInput,
    build_observability_service,
)
from ..platform.observability.logger import configure_logging
from .wiring import build_llm, resolve_settings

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
        llm = build_llm(settings)
        app.state.llm = llm
        obs = build_observability_service(
            BuildObservabilityInput(settings=settings, app=app, flick=flick)
        )
        app.state.observability = obs
        logger.info("config plane", plane=str(flick))
        logger.info("observability", realization=type(obs).__name__)
        logger.info("llm", realization=type(llm).__name__, model=settings.bedrock_model_id)
        yield
    finally:
        if obs is not None:
            logger.info("shutdown complete")
            obs.shutdown()
