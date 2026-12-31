from botocore.config import Config
from langsmith.client import Client
from psycopg import Connection
from psycopg_pool import ConnectionPool
from qdrant_client import QdrantClient

from ..config.factories.aws_client_factory import AWSClientFactory
from ..config.settings import Settings
from ..config.types import EmbeddingMode
from ..platform.db.adapters.psycopg import PsycopgDb
from ..platform.db.interfaces import Db
from ..platform.embedding.adapters.fastembed import FastEmbedAdapter
from ..platform.embedding.adapters.inference import InferenceAdapter
from ..platform.embedding.interfaces import EmbeddingProvider
from ..platform.embedding.strategies.fastembed import FastEmbedStrategy
from ..platform.embedding.strategies.inference import InferenceStrategy
from ..platform.llm.adapters.bedrock import BedrockAdapter
from ..platform.llm.interfaces import LLMProvider
from ..platform.llm.strategies.bedrock import BedrockStrategy
from ..platform.rerank.adapters.fastembed import FastEmbedRerankAdapter
from ..platform.rerank.interfaces import Reranker
from ..platform.rerank.strategies.fastembed import FastEmbedRerankStrategy
from ..platform.vector.adapters.qdrant import QdrantPostIndex
from ..platform.vector.interfaces import PostIndex
from .utils.db import wait_for_db
from .utils.settings import sparse_model


def build_langsmith_client(settings: Settings) -> Client | None:
    if not settings.langsmith_api_key:
        return None
    return Client(
        api_url=settings.langsmith_endpoint,
        api_key=settings.langsmith_api_key,
        tracing_sampling_rate=settings.langsmith_sample_rate,
    )


def build_llm(
    settings: Settings, langsmith_client: Client | None = None
) -> LLMProvider:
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
    return BedrockStrategy(
        adapter,
        model_id=settings.bedrock_model_id,
        langsmith_client=langsmith_client,
        langsmith_project=settings.langsmith_project,
    )


def build_embedding_provider(settings: Settings) -> EmbeddingProvider:
    sparse = sparse_model(settings)
    if settings.embedding_mode is EmbeddingMode.INFERENCE:
        adapter = InferenceAdapter(settings.embedding_model, sparse)
        return InferenceStrategy(adapter, sparse_enabled=sparse is not None)
    adapter = FastEmbedAdapter(
        settings.embedding_model, sparse, settings.embedding_cache_dir
    )
    return FastEmbedStrategy(
        adapter,
        vector_size=settings.qdrant_vector_size,
        sparse_enabled=sparse is not None,
    )


def build_db(settings: Settings) -> Db:
    pool: ConnectionPool[Connection] = ConnectionPool(
        settings.database_url,
        min_size=settings.db_min_idle_conns,
        max_size=settings.db_max_conns,
        timeout=settings.db_connect_timeout_seconds,
        max_idle=settings.db_max_idle_seconds,
        max_lifetime=settings.db_max_lifetime_seconds,
        kwargs={
            "prepare_threshold": None,
            "connect_timeout": settings.db_connect_timeout_seconds,
        },
        open=True,
    )
    db = PsycopgDb(pool)
    wait_for_db(db)
    return db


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
        sparse_enabled=sparse_model(settings) is not None,
        max_chars=settings.embedding_max_chars,
        related_limit=settings.related_limit,
        chunks_collection=f"{settings.qdrant_collection}_chunks",
        chunk_target_chars=settings.chat_chunk_chars,
        chunk_max_per_post=settings.chat_chunk_max_per_post,
        dense_score_threshold=settings.chat_dense_score_threshold,
    )


def build_reranker(settings: Settings) -> Reranker | None:
    if not settings.chat_rerank_enabled:
        return None
    adapter = FastEmbedRerankAdapter(
        settings.rerank_model, settings.embedding_cache_dir
    )
    return FastEmbedRerankStrategy(adapter)
