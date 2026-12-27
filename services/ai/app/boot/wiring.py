from botocore.config import Config
from qdrant_client import QdrantClient

from ..config import AWSClientFactory, ConfigFactory, Settings
from ..config.types import DeploymentEnvironment, EmbeddingMode
from ..platform.embedding.adapters import FastEmbedAdapter, InferenceAdapter
from ..platform.embedding.interfaces import EmbeddingProvider
from ..platform.embedding.strategies import FastEmbedStrategy, InferenceStrategy
from ..platform.llm import BedrockLLM
from ..platform.llm.interfaces import LLMProvider
from ..platform.vector.adapters import QdrantPostIndex
from ..platform.vector.interfaces import PostIndex


def resolve_settings(flick: DeploymentEnvironment) -> Settings:
    return Settings.from_provider(ConfigFactory.create(flick))


def build_llm(settings: Settings) -> LLMProvider:
    factory = AWSClientFactory(
        settings.aws_region, endpoint_url=settings.aws_endpoint_url
    )
    config = Config(
        connect_timeout=10,
        read_timeout=settings.bedrock_timeout_seconds,
        retries={"max_attempts": 3, "mode": "standard"},
    )
    client = factory.create_client("bedrock-runtime", config=config)
    return BedrockLLM(client, settings.bedrock_model_id)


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
    )
