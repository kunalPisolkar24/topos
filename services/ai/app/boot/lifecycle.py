from collections.abc import AsyncGenerator, Callable
from contextlib import asynccontextmanager

import structlog
from fastapi import FastAPI

from ..config.load import load
from ..platform.observability.inputs import BuildObservabilityInput
from ..platform.observability.logger import configure_logging
from ..platform.observability.otel.boot import build_observability_service
from ..platform.observability.utils.constants import DEFAULT_SERVICE_VERSION
from .wiring import (
    build_chat_service,
    build_db,
    build_embedding_provider,
    build_feed_service,
    build_interaction_event_service,
    build_langsmith_client,
    build_llm,
    build_post_index,
    build_post_index_event_service,
    build_reranker,
)

logger = structlog.get_logger(__name__)


def _shutdown_step(step: str, close: Callable[[], None]) -> None:
    try:
        close()
    except Exception as exc:
        logger.warning("shutdown step failed", step=step, error=str(exc), exc_info=True)


@asynccontextmanager
async def lifespan(app: FastAPI) -> AsyncGenerator[None]:
    flick, settings = load()
    app.state.settings = settings
    configure_logging(
        settings.log_level,
        service=settings.otel_service_name,
        version=settings.otel_service_version or DEFAULT_SERVICE_VERSION,
        environment=str(flick),
    )
    obs = None
    post_index = None
    db = None
    langsmith_client = None
    try:
        langsmith_client = build_langsmith_client(settings)
        llm = build_llm(settings, langsmith_client)
        app.state.llm = llm
        embedder = build_embedding_provider(settings)
        db = build_db(settings)
        app.state.db = db
        post_index = build_post_index(settings, embedder)
        post_index.ensure_collection()
        app.state.post_index = post_index
        post_index_events = build_post_index_event_service(db, post_index, settings)
        app.state.post_index_events = post_index_events
        interaction_events = build_interaction_event_service(db, post_index, settings)
        app.state.interaction_events = interaction_events
        feed = build_feed_service(db, post_index, settings)
        app.state.feed = feed
        reranker = build_reranker(settings)
        chat = build_chat_service(settings, llm, post_index, reranker, langsmith_client)
        app.state.chat = chat
        obs = build_observability_service(
            BuildObservabilityInput(settings=settings, app=app, flick=flick)
        )
        app.state.observability = obs
        logger.info("config plane", plane=str(flick))
        logger.info("observability", realization=type(obs).__name__)
        logger.info(
            "langsmith",
            realization=type(langsmith_client).__name__
            if langsmith_client is not None
            else "disabled",
            project=settings.langsmith_project,
            sample_rate=settings.langsmith_sample_rate,
        )
        logger.info(
            "llm", realization=type(llm).__name__, model=settings.bedrock_model_id
        )
        logger.info(
            "embedding",
            realization=type(embedder).__name__,
            model=settings.embedding_model,
            sparse_model=settings.embedding_sparse_model or None,
        )
        logger.info(
            "vector store",
            realization=type(post_index).__name__,
            collection=settings.qdrant_collection,
        )
        logger.info("db", realization=type(db).__name__)
        logger.info("post index events", realization=type(post_index_events).__name__)
        logger.info("interaction events", realization=type(interaction_events).__name__)
        logger.info("feed", realization=type(feed).__name__)
        logger.info(
            "reranker", enabled=reranker is not None, model=settings.rerank_model
        )
        logger.info("chat", realization=type(chat).__name__)
        yield
    finally:
        if db is not None:
            _shutdown_step("db", db.close)
        if post_index is not None:
            _shutdown_step("post_index", post_index.close)
        if langsmith_client is not None:
            _shutdown_step("langsmith", langsmith_client.flush)
        if obs is not None:
            logger.info("shutdown complete")
            _shutdown_step("observability", obs.shutdown)
