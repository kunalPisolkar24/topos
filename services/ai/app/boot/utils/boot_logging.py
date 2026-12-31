import structlog

from ...config.settings import Settings
from ...config.types import DeploymentEnvironment
from ...platform.observability.logger import configure_logging
from ...platform.observability.utils.constants import DEFAULT_SERVICE_VERSION
from ..state import BootState
from .settings import sparse_model

logger = structlog.get_logger(__name__)


def configure_logging_from_settings(
    flick: DeploymentEnvironment, settings: Settings
) -> None:
    configure_logging(
        settings.log_level,
        service=settings.otel_service_name,
        version=settings.otel_service_version or DEFAULT_SERVICE_VERSION,
        environment=str(flick),
    )


def realization_name(obj: object) -> str:
    return "disabled" if obj is None else type(obj).__name__


def log_boot_state(state: BootState) -> None:
    settings = state.settings
    logger.info("config plane", plane=str(state.flick))
    logger.info("observability", realization=realization_name(state.observability))
    logger.info(
        "langsmith",
        realization=realization_name(state.langsmith_client),
        project=settings.langsmith_project,
        sample_rate=settings.langsmith_sample_rate,
    )
    logger.info(
        "llm",
        realization=realization_name(state.llm),
        model=settings.bedrock_model_id,
    )
    logger.info(
        "embedding",
        realization=realization_name(state.embedder),
        model=settings.embedding_model,
        sparse_model=sparse_model(settings),
    )
    logger.info(
        "vector store",
        realization=realization_name(state.post_index),
        collection=settings.qdrant_collection,
    )
    logger.info("db", realization=realization_name(state.db))
    logger.info(
        "post index events", realization=realization_name(state.post_index_events)
    )
    logger.info(
        "interaction events", realization=realization_name(state.interaction_events)
    )
    logger.info("feed", realization=realization_name(state.feed))
    logger.info(
        "reranker", enabled=state.reranker is not None, model=settings.rerank_model
    )
    logger.info("chat", realization=realization_name(state.chat))
