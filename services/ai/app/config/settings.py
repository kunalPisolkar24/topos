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
    DEFAULT_LOG_LEVEL,
    DEFAULT_OTEL_SERVICE_NAME,
    NEW_RELIC_LICENSE_KEY_MIN_LENGTH,
)
from .interfaces import ConfigProvider
from .types import DeploymentEnvironment


def deployment_flick() -> DeploymentEnvironment:
    if os.environ.get("ENV_TYPE", "").strip().lower() == "prod":
        return DeploymentEnvironment.PROD
    return DeploymentEnvironment.DEV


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

    @field_validator("bedrock_model_id", "aws_region", mode="before")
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
