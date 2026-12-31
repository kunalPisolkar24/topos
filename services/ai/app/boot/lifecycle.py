from collections.abc import AsyncGenerator
from contextlib import asynccontextmanager

import structlog
from fastapi import FastAPI

from ..config.load import load
from ..config.settings import Settings
from ..platform.observability.inputs import BuildObservabilityInput
from ..platform.observability.otel.boot import build_observability_service
from .services import (
    build_chat_service,
    build_feed_service,
    build_interaction_event_service,
    build_post_index_event_service,
)
from .state import BootState
from .utils.boot_logging import configure_logging_from_settings, log_boot_state
from .wiring import (
    build_db,
    build_embedding_provider,
    build_langsmith_client,
    build_llm,
    build_post_index,
    build_reranker,
)

logger = structlog.get_logger(__name__)


def _build_providers(settings: Settings, state: BootState) -> None:
    langsmith_client = build_langsmith_client(settings)
    state.langsmith_client = langsmith_client
    if langsmith_client is not None:
        state.add_closer("langsmith", langsmith_client.flush)
    state.llm = build_llm(settings, langsmith_client)
    state.embedder = build_embedding_provider(settings)
    state.reranker = build_reranker(settings)


def _build_stores(settings: Settings, state: BootState) -> None:
    embedder = state.embedder
    if embedder is None:
        raise RuntimeError("boot state is missing embedder")
    db = build_db(settings)
    state.db = db
    state.add_closer("db", db.close)
    post_index = build_post_index(settings, embedder)
    state.post_index = post_index
    state.add_closer("post_index", post_index.close)
    post_index.ensure_collection()


def _build_services(settings: Settings, state: BootState) -> None:
    state.post_index_events = build_post_index_event_service(settings, state)
    state.interaction_events = build_interaction_event_service(settings, state)
    state.feed = build_feed_service(settings, state)
    state.chat = build_chat_service(settings, state)


def _build_observability(app: FastAPI, state: BootState) -> None:
    observability = build_observability_service(
        BuildObservabilityInput(settings=state.settings, app=app, flick=state.flick)
    )
    state.observability = observability

    def close_observability() -> None:
        logger.info("shutdown complete")
        observability.shutdown()

    state.add_closer("observability", close_observability)


@asynccontextmanager
async def lifespan(app: FastAPI) -> AsyncGenerator[None]:
    flick, settings = load()
    state = BootState(flick=flick, settings=settings)
    app.state.settings = settings
    configure_logging_from_settings(flick, settings)
    try:
        _build_providers(settings, state)
        _build_stores(settings, state)
        _build_services(settings, state)
        _build_observability(app, state)
        state.attach(app)
        log_boot_state(state)
        yield
    finally:
        state.shutdown()
