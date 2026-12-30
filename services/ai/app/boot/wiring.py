import time
from contextlib import suppress
from datetime import timedelta

from botocore.config import Config
from psycopg import Connection
from psycopg_pool import ConnectionPool
from qdrant_client import QdrantClient

from ..config.factories.aws_client_factory import AWSClientFactory
from ..config.factories.config_factory import ConfigFactory
from ..config.settings import Settings
from ..config.types import DeploymentEnvironment, EmbeddingMode
from ..platform.embedding.adapters.fastembed import FastEmbedAdapter
from ..platform.embedding.adapters.inference import InferenceAdapter
from ..platform.embedding.interfaces import EmbeddingProvider
from ..platform.embedding.strategies.fastembed import FastEmbedStrategy
from ..platform.embedding.strategies.inference import InferenceStrategy
from ..platform.llm.adapters.bedrock import BedrockAdapter
from ..platform.llm.interfaces import LLMProvider
from ..platform.llm.strategies.bedrock import BedrockStrategy
from ..platform.postgres.adapters.psycopg import PsycopgPostgres
from ..platform.postgres.errors import PostgresError
from ..platform.postgres.interfaces import Postgres
from ..platform.rerank.adapters.fastembed import FastEmbedRerankAdapter
from ..platform.rerank.interfaces import Reranker
from ..platform.rerank.strategies.fastembed import FastEmbedRerankStrategy
from ..platform.vector.adapters.qdrant import QdrantPostIndex
from ..platform.vector.interfaces import PostIndex
from ..repository.interaction_events.postgres import PostgresInteractionEventRepository
from ..repository.post_index_events.postgres import PostgresPostIndexEventRepository
from ..repository.user_taste.postgres import PostgresUserTasteRepository
from ..services.chat.inputs import ChatDependencies
from ..services.chat.interfaces import ChatService
from ..services.chat.service import ChatServiceImpl
from ..services.feed.inputs import FeedDependencies
from ..services.feed.interfaces import FeedService
from ..services.feed.service import FeedServiceImpl
from ..services.interaction_events.inputs import InteractionEventDependencies
from ..services.interaction_events.interfaces import InteractionEventService
from ..services.interaction_events.service import InteractionEventServiceImpl
from ..services.post_index_events.inputs import PostIndexEventDependencies
from ..services.post_index_events.interfaces import PostIndexEventService
from ..services.post_index_events.service import PostIndexEventServiceImpl
from ..services.user_taste.inputs import UserTasteDependencies
from ..services.user_taste.service import UserTasteRecorder

_POSTGRES_CONNECT_BUDGET_SECONDS = 15.0
_POSTGRES_CONNECT_RETRY_SECONDS = 1.0


def resolve_settings(flick: DeploymentEnvironment) -> Settings:
    return Settings.from_provider(ConfigFactory.create(flick))


def build_llm(settings: Settings) -> LLMProvider:
    factory = AWSClientFactory(
        settings.aws_region, endpoint_url=settings.aws_endpoint_url
    )
    config = Config(
        connect_timeout=10,
        read_timeout=settings.bedrock_timeout_seconds,
        retries={"max_attempts": 2, "mode": "standard"},
    )
    client = factory.create_client("bedrock-runtime", config=config)
    adapter = BedrockAdapter(client, settings.bedrock_model_id)
    return BedrockStrategy(adapter, model_id=settings.bedrock_model_id)


def build_embedding_provider(settings: Settings) -> EmbeddingProvider:
    sparse_model = settings.embedding_sparse_model or None
    if settings.embedding_mode is EmbeddingMode.INFERENCE:
        adapter = InferenceAdapter(settings.embedding_model, sparse_model)
        return InferenceStrategy(adapter, sparse_enabled=sparse_model is not None)
    adapter = FastEmbedAdapter(
        settings.embedding_model, sparse_model, settings.embedding_cache_dir
    )
    return FastEmbedStrategy(
        adapter,
        vector_size=settings.qdrant_vector_size,
        sparse_enabled=sparse_model is not None,
    )


def build_postgres(settings: Settings) -> Postgres:
    pool: ConnectionPool[Connection] = ConnectionPool(
        settings.database_url,
        min_size=settings.postgres_min_idle_conns,
        max_size=settings.postgres_max_conns,
        timeout=settings.postgres_connect_timeout_seconds,
        max_idle=settings.postgres_max_idle_seconds,
        max_lifetime=settings.postgres_max_lifetime_seconds,
        kwargs={
            "prepare_threshold": None,
            "connect_timeout": settings.postgres_connect_timeout_seconds,
        },
        open=True,
    )
    postgres = PsycopgPostgres(pool)
    deadline = time.monotonic() + _POSTGRES_CONNECT_BUDGET_SECONDS
    while True:
        try:
            postgres.ping()
            return postgres
        except PostgresError as exc:
            if time.monotonic() >= deadline:
                with suppress(PostgresError):
                    postgres.close()
                raise PostgresError(f"connect postgres: {exc}") from exc
            time.sleep(_POSTGRES_CONNECT_RETRY_SECONDS)


def build_post_index_event_service(
    postgres: Postgres, post_index: PostIndex, settings: Settings
) -> PostIndexEventService:
    return PostIndexEventServiceImpl(
        PostIndexEventDependencies(
            events=PostgresPostIndexEventRepository(postgres),
            post_index=post_index,
            lease=timedelta(seconds=settings.post_index_claim_lease_seconds),
        )
    )


def build_interaction_event_service(
    postgres: Postgres, post_index: PostIndex, settings: Settings
) -> InteractionEventService:
    profiles = PostgresUserTasteRepository(
        postgres,
        embedding_model=settings.embedding_model,
        tag_weight_cap=settings.profile_tag_weight_cap,
        max_tags=settings.profile_max_tags,
        seen_cap=settings.profile_seen_cap,
    )
    recorder = UserTasteRecorder(
        UserTasteDependencies(
            post_index=post_index,
            profiles=profiles,
            view_weight=settings.profile_view_weight,
            like_weight=settings.profile_like_weight,
            save_weight=settings.profile_save_weight,
        )
    )
    return InteractionEventServiceImpl(
        InteractionEventDependencies(
            events=PostgresInteractionEventRepository(postgres),
            recorder=recorder,
            lease=timedelta(seconds=settings.interaction_claim_lease_seconds),
        )
    )


def build_feed_service(
    postgres: Postgres, post_index: PostIndex, settings: Settings
) -> FeedService:
    profiles = PostgresUserTasteRepository(
        postgres,
        embedding_model=settings.embedding_model,
        tag_weight_cap=settings.profile_tag_weight_cap,
        max_tags=settings.profile_max_tags,
        seen_cap=settings.profile_seen_cap,
    )
    return FeedServiceImpl(
        FeedDependencies(
            profiles=profiles,
            post_index=post_index,
            embedding_model=settings.embedding_model,
            vector_size=settings.qdrant_vector_size,
            default_recency_days=settings.feed_recency_days,
            fresh_recency_days=settings.feed_fresh_recency_days,
            window=settings.feed_window,
            explorer_interval=settings.feed_explorer_interval,
        )
    )


def build_post_index(settings: Settings, embedder: EmbeddingProvider) -> PostIndex:
    client = QdrantClient(
        url=settings.qdrant_url,
        api_key=settings.qdrant_api_key or None,
        timeout=settings.qdrant_timeout_seconds,
        cloud_inference=settings.embedding_mode is EmbeddingMode.INFERENCE,
    )
    return QdrantPostIndex(
        client,
        embedder,
        collection=settings.qdrant_collection,
        vector_size=settings.qdrant_vector_size,
        sparse_enabled=bool(settings.embedding_sparse_model),
        max_chars=settings.embedding_max_chars,
        related_limit=settings.related_limit,
        chunks_collection=f"{settings.qdrant_collection}_chunks",
        chunk_target_chars=settings.chat_chunk_chars,
        chunk_max_per_post=settings.chat_chunk_max_per_post,
        dense_score_threshold=settings.chat_dense_score_threshold,
    )


def build_chat_service(
    settings: Settings,
    llm: LLMProvider,
    post_index: PostIndex,
    reranker: Reranker | None,
) -> ChatService:
    return ChatServiceImpl(
        ChatDependencies(
            llm=llm,
            post_index=post_index,
            reranker=reranker,
            top_k_default=settings.chat_top_k_default,
            max_history_turns=settings.chat_max_history_turns,
            max_history_chars=settings.chat_max_history_chars,
            max_context_chars=settings.chat_max_context_chars,
            judge_enabled=settings.chat_judge_enabled,
            deadline_seconds=settings.bedrock_timeout_seconds * 2,
        )
    )


def build_reranker(settings: Settings) -> Reranker | None:
    if not settings.chat_rerank_enabled:
        return None
    adapter = FastEmbedRerankAdapter(
        settings.rerank_model, settings.embedding_cache_dir
    )
    return FastEmbedRerankStrategy(adapter)
