import os

from pydantic import (
    BaseModel,
    ConfigDict,
    Field,
    field_validator,
    model_validator,
)

from .constants import (
    API_KEY_MIN_LENGTH,
    DEFAULT_AWS_REGION,
    DEFAULT_BEDROCK_MODEL_ID,
    DEFAULT_BEDROCK_TIMEOUT_SECONDS,
    DEFAULT_CHAT_CHUNK_CHARS,
    DEFAULT_CHAT_CHUNK_MAX_PER_POST,
    DEFAULT_CHAT_DENSE_SCORE_THRESHOLD,
    DEFAULT_CHAT_JUDGE_ENABLED,
    DEFAULT_CHAT_MAX_CONTEXT_CHARS,
    DEFAULT_CHAT_MAX_HISTORY_CHARS,
    DEFAULT_CHAT_MAX_HISTORY_TURNS,
    DEFAULT_CHAT_RERANK_ENABLED,
    DEFAULT_CHAT_TOP_K,
    DEFAULT_EMBEDDING_CACHE_DIR,
    DEFAULT_EMBEDDING_MAX_CHARS,
    DEFAULT_EMBEDDING_MODEL,
    DEFAULT_FEED_EXPLORER_INTERVAL,
    DEFAULT_FEED_FRESH_RECENCY_DAYS,
    DEFAULT_FEED_RECENCY_DAYS,
    DEFAULT_FEED_WINDOW,
    DEFAULT_INTERACTION_CLAIM_LEASE_SECONDS,
    DEFAULT_LOG_LEVEL,
    DEFAULT_OTEL_SERVICE_NAME,
    DEFAULT_POST_INDEX_CLAIM_LEASE_SECONDS,
    DEFAULT_POSTGRES_CONNECT_TIMEOUT_SECONDS,
    DEFAULT_POSTGRES_MAX_CONNS,
    DEFAULT_POSTGRES_MAX_IDLE_SECONDS,
    DEFAULT_POSTGRES_MAX_LIFETIME_SECONDS,
    DEFAULT_POSTGRES_MIN_IDLE_CONNS,
    DEFAULT_PROFILE_LIKE_WEIGHT,
    DEFAULT_PROFILE_MAX_TAGS,
    DEFAULT_PROFILE_SAVE_WEIGHT,
    DEFAULT_PROFILE_SEEN_CAP,
    DEFAULT_PROFILE_TAG_WEIGHT_CAP,
    DEFAULT_PROFILE_VIEW_WEIGHT,
    DEFAULT_QDRANT_COLLECTION,
    DEFAULT_QDRANT_TIMEOUT_SECONDS,
    DEFAULT_QDRANT_URL,
    DEFAULT_QDRANT_VECTOR_SIZE,
    DEFAULT_RELATED_LIMIT,
    DEFAULT_RERANK_MODEL,
    DEFAULT_SPARSE_EMBEDDING_MODEL,
    NEW_RELIC_LICENSE_KEY_MIN_LENGTH,
)
from .interfaces import ConfigProvider
from .types import DeploymentEnvironment, EmbeddingMode


def deployment_flick() -> DeploymentEnvironment:
    raw = os.environ.get("ENV_TYPE", "").strip().lower()
    if raw in ("", "dev"):
        return DeploymentEnvironment.DEV
    if raw == "prod":
        return DeploymentEnvironment.PROD
    raise ValueError(f"ENV_TYPE must be 'dev' or 'prod', got {raw!r}")


class Settings(BaseModel):
    model_config = ConfigDict(validate_default=True)

    api_key: str = Field(default="", min_length=API_KEY_MIN_LENGTH)

    otel_exporter_otlp_endpoint: str | None = None
    new_relic_license_key: str | None = None
    otel_service_name: str = DEFAULT_OTEL_SERVICE_NAME
    otel_service_version: str | None = None
    otel_trace_sample_ratio: float = 1.0

    log_level: str = DEFAULT_LOG_LEVEL

    bedrock_model_id: str = Field(default=DEFAULT_BEDROCK_MODEL_ID, min_length=1)
    aws_region: str = Field(default=DEFAULT_AWS_REGION, min_length=1)
    aws_endpoint_url: str | None = None
    bedrock_timeout_seconds: float = Field(
        default=DEFAULT_BEDROCK_TIMEOUT_SECONDS, gt=0
    )

    embedding_mode: EmbeddingMode = EmbeddingMode.FASTEMBED
    embedding_model: str = Field(default=DEFAULT_EMBEDDING_MODEL, min_length=1)
    embedding_sparse_model: str = DEFAULT_SPARSE_EMBEDDING_MODEL
    embedding_cache_dir: str = DEFAULT_EMBEDDING_CACHE_DIR
    embedding_max_chars: int = Field(default=DEFAULT_EMBEDDING_MAX_CHARS, gt=0)

    qdrant_url: str = Field(default=DEFAULT_QDRANT_URL, min_length=1)
    qdrant_api_key: str = ""
    qdrant_collection: str = Field(default=DEFAULT_QDRANT_COLLECTION, min_length=1)
    qdrant_vector_size: int = Field(default=DEFAULT_QDRANT_VECTOR_SIZE, gt=0)
    qdrant_timeout_seconds: int = Field(default=DEFAULT_QDRANT_TIMEOUT_SECONDS, gt=0)
    related_limit: int = Field(default=DEFAULT_RELATED_LIMIT, ge=1, le=100)
    chat_chunk_chars: int = Field(default=DEFAULT_CHAT_CHUNK_CHARS, gt=0)
    chat_chunk_max_per_post: int = Field(
        default=DEFAULT_CHAT_CHUNK_MAX_PER_POST, ge=1, le=100
    )
    chat_dense_score_threshold: float = Field(
        default=DEFAULT_CHAT_DENSE_SCORE_THRESHOLD, ge=0.0, le=1.0
    )
    rerank_model: str = Field(default=DEFAULT_RERANK_MODEL, min_length=1)
    chat_rerank_enabled: bool = DEFAULT_CHAT_RERANK_ENABLED
    chat_top_k_default: int = Field(default=DEFAULT_CHAT_TOP_K, ge=1, le=10)
    chat_max_history_turns: int = Field(default=DEFAULT_CHAT_MAX_HISTORY_TURNS, ge=1)
    chat_max_history_chars: int = Field(default=DEFAULT_CHAT_MAX_HISTORY_CHARS, gt=0)
    chat_max_context_chars: int = Field(default=DEFAULT_CHAT_MAX_CONTEXT_CHARS, gt=0)
    chat_judge_enabled: bool = DEFAULT_CHAT_JUDGE_ENABLED

    database_url: str = Field(min_length=1)
    postgres_max_conns: int = Field(default=DEFAULT_POSTGRES_MAX_CONNS, ge=1)
    postgres_min_idle_conns: int = Field(default=DEFAULT_POSTGRES_MIN_IDLE_CONNS, ge=0)
    postgres_max_idle_seconds: int = Field(
        default=DEFAULT_POSTGRES_MAX_IDLE_SECONDS, gt=0
    )
    postgres_max_lifetime_seconds: int = Field(
        default=DEFAULT_POSTGRES_MAX_LIFETIME_SECONDS, gt=0
    )
    postgres_connect_timeout_seconds: int = Field(
        default=DEFAULT_POSTGRES_CONNECT_TIMEOUT_SECONDS, gt=0
    )
    post_index_claim_lease_seconds: int = Field(
        default=DEFAULT_POST_INDEX_CLAIM_LEASE_SECONDS, gt=0
    )
    interaction_claim_lease_seconds: int = Field(
        default=DEFAULT_INTERACTION_CLAIM_LEASE_SECONDS, gt=0
    )
    profile_view_weight: float = Field(default=DEFAULT_PROFILE_VIEW_WEIGHT, gt=0)
    profile_like_weight: float = Field(default=DEFAULT_PROFILE_LIKE_WEIGHT, gt=0)
    profile_save_weight: float = Field(default=DEFAULT_PROFILE_SAVE_WEIGHT, gt=0)
    profile_tag_weight_cap: float = Field(default=DEFAULT_PROFILE_TAG_WEIGHT_CAP, gt=0)
    profile_max_tags: int = Field(default=DEFAULT_PROFILE_MAX_TAGS, ge=1)
    profile_seen_cap: int = Field(default=DEFAULT_PROFILE_SEEN_CAP, ge=1)
    feed_recency_days: int = Field(default=DEFAULT_FEED_RECENCY_DAYS, ge=1)
    feed_fresh_recency_days: int = Field(default=DEFAULT_FEED_FRESH_RECENCY_DAYS, ge=1)
    feed_window: int = Field(default=DEFAULT_FEED_WINDOW, ge=1)
    feed_explorer_interval: int = Field(default=DEFAULT_FEED_EXPLORER_INTERVAL, ge=1)

    @field_validator("embedding_mode", mode="before")
    @classmethod
    def _trimmed_embedding_mode(cls, value: object) -> object:
        if isinstance(value, str):
            return value.strip().lower()
        return value

    @field_validator(
        "embedding_cache_dir", "embedding_sparse_model", "qdrant_api_key", mode="before"
    )
    @classmethod
    def _trimmed_optional_text(cls, value: object) -> str:
        if value is None:
            return ""
        if not isinstance(value, str):
            raise TypeError("value must be a string")
        return value.strip()

    @field_validator("qdrant_url", mode="before")
    @classmethod
    def _http_qdrant_url(cls, value: object) -> str:
        if not isinstance(value, str) or not value.strip():
            raise ValueError("QDRANT_URL must be a non-empty http(s) URL")
        trimmed = value.strip()
        if not trimmed.startswith(("http://", "https://")):
            raise ValueError("QDRANT_URL must start with http:// or https://")
        return trimmed

    @field_validator("database_url", mode="before")
    @classmethod
    def _postgres_database_url(cls, value: object) -> str:
        if not isinstance(value, str) or not value.strip():
            raise ValueError("DATABASE_URL is required")
        trimmed = value.strip()
        if not trimmed.startswith(("postgres://", "postgresql://")):
            raise ValueError("DATABASE_URL must be a postgres:// or postgresql:// URL")
        return trimmed

    @model_validator(mode="after")
    def _gate_postgres_pool(self) -> "Settings":
        if self.postgres_min_idle_conns > self.postgres_max_conns:
            raise ValueError(
                "POSTGRES_MIN_IDLE_CONNS must not exceed POSTGRES_MAX_CONNS"
            )
        return self

    @model_validator(mode="after")
    def _gate_embedding(self) -> "Settings":
        if (
            self.embedding_mode is EmbeddingMode.FASTEMBED
            and not self.embedding_cache_dir.strip()
        ):
            raise ValueError(
                "EMBEDDING_CACHE_DIR must be set when EMBEDDING_MODE=fastembed"
            )
        if (
            self.embedding_mode is EmbeddingMode.INFERENCE
            and not self.qdrant_api_key.strip()
        ):
            raise ValueError("QDRANT_API_KEY must be set when EMBEDDING_MODE=inference")
        return self

    @field_validator(
        "bedrock_model_id",
        "aws_region",
        "embedding_model",
        "qdrant_collection",
        "rerank_model",
        mode="before",
    )
    @classmethod
    def _trimmed_required_text(cls, value: object) -> str:
        if not isinstance(value, str):
            raise TypeError("value must be a non-empty string")
        return value.strip()

    @field_validator("aws_endpoint_url", mode="before")
    @classmethod
    def _optional_endpoint(cls, value: object) -> str | None:
        if value is None:
            return None
        if not isinstance(value, str):
            raise TypeError("AWS_ENDPOINT_URL must be an http(s) URL")
        trimmed = value.strip()
        if not trimmed:
            return None
        if not trimmed.startswith(("http://", "https://")):
            raise ValueError("AWS_ENDPOINT_URL must start with http:// or https://")
        return trimmed

    @model_validator(mode="after")
    def _gate_observability(self) -> "Settings":
        endpoint = (self.otel_exporter_otlp_endpoint or "").strip()
        if not endpoint:
            self.otel_exporter_otlp_endpoint = None
            return self
        self.otel_exporter_otlp_endpoint = endpoint
        key = self.new_relic_license_key
        if key is None or len(key) < NEW_RELIC_LICENSE_KEY_MIN_LENGTH:
            raise ValueError(
                "OTEL_EXPORTER_OTLP_ENDPOINT is set, so NEW_RELIC_LICENSE_KEY must "
                f"be at least {NEW_RELIC_LICENSE_KEY_MIN_LENGTH} characters "
                "(the ingest license key, tools/secrets.py's floor)"
            )
        return self

    @field_validator("log_level", mode="before")
    @classmethod
    def _known_log_level(cls, value: object) -> str:
        if value is None:
            return DEFAULT_LOG_LEVEL
        if not isinstance(value, str):
            raise TypeError(
                "LOG_LEVEL must be one of debug, info, warn, error, critical"
            )
        normalized = value.strip().lower()
        if not normalized:
            return DEFAULT_LOG_LEVEL
        if normalized == "warn":
            normalized = "warning"
        if normalized not in ("debug", "info", "warning", "error", "critical"):
            raise ValueError(
                "LOG_LEVEL must be one of debug, info, warn, error, critical; "
                f"got {value!r}"
            )
        return normalized

    @field_validator("otel_trace_sample_ratio")
    @classmethod
    def _sample_stays_inside_its_unit_interval(cls, value: float) -> float:
        if not 0.0 < value <= 1.0:
            raise ValueError(
                "otel_trace_sample_ratio must lie in the interval (0, 1] (observability.md)"
            )
        return value

    @classmethod
    def from_provider(cls, provider: ConfigProvider) -> "Settings":
        values: dict[str, str] = {}
        for name in cls.model_fields:
            value = provider.get(name.upper())
            if value is not None:
                values[name] = value
        return cls.model_validate(values)
