from pathlib import Path

import pytest
from pydantic import ValidationError

from app.config.adapters import dotenv as dotenv_module
from app.config.adapters.dotenv import DotEnvAdapter
from app.config.provider import DevConfig
from app.config.settings import Settings, deployment_flick
from app.config.types import EmbeddingMode


class StubProvider:
    def __init__(self, values: dict[str, str]) -> None:
        self._values = values

    def get(self, key: str, default: str | None = None) -> str | None:
        return self._values.get(key, default)


def test_provider_values_win_over_a_poisoned_process_env(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    monkeypatch.setenv("API_KEY", "a" * 20)

    settings = Settings.from_provider(StubProvider({"API_KEY": "b" * 20}))

    assert settings.api_key == "b" * 20


def test_a_dev_plane_off_the_process_env_fills_the_required_key(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch
) -> None:
    monkeypatch.delenv(dotenv_module.DOTENV_PATH_VAR, raising=False)
    monkeypatch.setattr(
        dotenv_module, "_DEFAULT_DOTENV_PATH", tmp_path / "absent" / ".env"
    )
    monkeypatch.setenv("API_KEY", "a" * 20)

    settings = Settings.from_provider(DevConfig(DotEnvAdapter()))

    assert settings.api_key == "a" * 20


def test_an_unseeded_required_key_fails_the_boot() -> None:
    with pytest.raises(ValidationError):
        Settings.from_provider(StubProvider({}))


def test_a_short_required_key_fails_the_boot() -> None:
    with pytest.raises(ValidationError):
        Settings.from_provider(StubProvider({"API_KEY": "short"}))


def test_undeclared_plane_keys_ride_and_drop() -> None:
    settings = Settings.from_provider(
        StubProvider(
            {
                "API_KEY": "a" * 20,
                "WORKER_THREADS": "4",
                "ENV_TYPE": "prod",
            }
        )
    )

    assert settings.api_key == "a" * 20
    assert not hasattr(settings, "env_type")
    assert not hasattr(settings, "worker_threads")


@pytest.mark.parametrize(
    ("raw", "expected"),
    [
        ("prod", "prod"),
        ("PROD", "prod"),
        (" prod ", "prod"),
        ("dev", "dev"),
        ("production", "dev"),
        ("", "dev"),
    ],
)
def test_deployment_flick_is_fail_closed(
    monkeypatch: pytest.MonkeyPatch, raw: str, expected: str
) -> None:
    monkeypatch.setenv("ENV_TYPE", raw)
    assert deployment_flick() == expected


def test_an_endpoint_without_a_license_key_fails_the_boot() -> None:
    with pytest.raises(ValidationError):
        Settings.from_provider(
            StubProvider(
                {
                    "API_KEY": "a" * 20,
                    "OTEL_EXPORTER_OTLP_ENDPOINT": "http://localhost:4318",
                }
            )
        )


def test_an_endpoint_with_a_short_license_key_fails_the_boot() -> None:
    with pytest.raises(ValidationError):
        Settings.from_provider(
            StubProvider(
                {
                    "API_KEY": "a" * 20,
                    "OTEL_EXPORTER_OTLP_ENDPOINT": "http://localhost:4318",
                    "NEW_RELIC_LICENSE_KEY": "d" * 8,
                }
            )
        )


def test_an_endpoint_with_a_key_over_the_floor_passes() -> None:
    settings = Settings.from_provider(
        StubProvider(
            {
                "API_KEY": "a" * 20,
                "OTEL_EXPORTER_OTLP_ENDPOINT": "http://localhost:4318",
                "NEW_RELIC_LICENSE_KEY": "d" * 16,
            }
        )
    )

    assert settings.otel_exporter_otlp_endpoint == "http://localhost:4318"
    assert settings.new_relic_license_key == "d" * 16


def test_the_endpoint_planes_trim_their_whitespace() -> None:
    settings = Settings.from_provider(
        StubProvider(
            {
                "API_KEY": "a" * 20,
                "OTEL_EXPORTER_OTLP_ENDPOINT": " http://localhost:4318 ",
                "NEW_RELIC_LICENSE_KEY": "d" * 16,
            }
        )
    )

    assert settings.otel_exporter_otlp_endpoint == "http://localhost:4318"


def test_a_blank_endpoint_is_a_legitimate_disabled_boot() -> None:
    settings = Settings.from_provider(
        StubProvider({"API_KEY": "a" * 20, "OTEL_EXPORTER_OTLP_ENDPOINT": " "})
    )

    assert settings.otel_exporter_otlp_endpoint is None
    assert settings.new_relic_license_key is None


def test_an_unset_endpoint_needs_no_license_key() -> None:
    settings = Settings.from_provider(StubProvider({"API_KEY": "a" * 20}))

    assert settings.otel_exporter_otlp_endpoint is None
    assert settings.new_relic_license_key is None


@pytest.mark.parametrize("seeded", ["0", "-0.5", "1.5", "2", "not a ratio"])
def test_a_sample_ratio_outside_its_unit_interval_fails_the_boot(seeded: str) -> None:
    with pytest.raises(ValidationError):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "OTEL_TRACE_SAMPLE_RATIO": seeded})
        )


def test_the_sample_ratio_dials_a_partial_push() -> None:
    settings = Settings.from_provider(
        StubProvider({"API_KEY": "a" * 20, "OTEL_TRACE_SAMPLE_RATIO": "0.25"})
    )

    assert settings.otel_trace_sample_ratio == 0.25


@pytest.mark.parametrize(
    ("seeded", "expected"),
    [
        ("DEBUG", "debug"),
        ("Info", "info"),
        ("warn", "warning"),
        ("WARNING", "warning"),
        ("error", "error"),
        ("critical", "critical"),
        ("", "info"),
        ("  ", "info"),
    ],
)
def test_the_log_level_normalizes(seeded: str, expected: str) -> None:
    settings = Settings.from_provider(
        StubProvider({"API_KEY": "a" * 20, "LOG_LEVEL": seeded})
    )

    assert settings.log_level == expected


def test_the_log_level_defaults_to_info() -> None:
    settings = Settings.from_provider(StubProvider({"API_KEY": "a" * 20}))

    assert settings.log_level == "info"


@pytest.mark.parametrize("seeded", ["bogus", "verbose", "1"])
def test_an_unknown_log_level_fails_the_boot(seeded: str) -> None:
    with pytest.raises(ValidationError, match="LOG_LEVEL"):
        Settings.from_provider(StubProvider({"API_KEY": "a" * 20, "LOG_LEVEL": seeded}))


def test_bedrock_defaults_need_no_seeding() -> None:
    settings = Settings.from_provider(StubProvider({"API_KEY": "a" * 20}))

    assert settings.bedrock_model_id == "global.anthropic.claude-haiku-5-5"
    assert settings.aws_region == "ap-south-1"
    assert settings.aws_endpoint_url is None
    assert settings.bedrock_timeout_seconds == 60


def test_bedrock_values_trim_and_override() -> None:
    settings = Settings.from_provider(
        StubProvider(
            {
                "API_KEY": "a" * 20,
                "BEDROCK_MODEL_ID": " global.anthropic.claude-haiku-5-5 ",
                "AWS_REGION": " ap-southeast-2 ",
                "AWS_ENDPOINT_URL": " http://localhost:4566 ",
                "BEDROCK_TIMEOUT_SECONDS": "30",
            }
        )
    )

    assert settings.bedrock_model_id == "global.anthropic.claude-haiku-5-5"
    assert settings.aws_region == "ap-southeast-2"
    assert settings.aws_endpoint_url == "http://localhost:4566"
    assert settings.bedrock_timeout_seconds == 30


@pytest.mark.parametrize("seeded", ["", "   "])
def test_a_blank_bedrock_model_fails_the_boot(seeded: str) -> None:
    with pytest.raises(ValidationError):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "BEDROCK_MODEL_ID": seeded})
        )


def test_a_blank_aws_region_fails_the_boot() -> None:
    with pytest.raises(ValidationError):
        Settings.from_provider(StubProvider({"API_KEY": "a" * 20, "AWS_REGION": " "}))


def test_a_blank_endpoint_stays_unset() -> None:
    settings = Settings.from_provider(
        StubProvider({"API_KEY": "a" * 20, "AWS_ENDPOINT_URL": " "})
    )

    assert settings.aws_endpoint_url is None


@pytest.mark.parametrize("seeded", ["localhost:4566", "ftp://x", "4566"])
def test_a_non_http_endpoint_fails_the_boot(seeded: str) -> None:
    with pytest.raises(ValidationError, match="AWS_ENDPOINT_URL"):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "AWS_ENDPOINT_URL": seeded})
        )


@pytest.mark.parametrize("seeded", ["0", "-5", "not-a-number"])
def test_a_non_positive_bedrock_timeout_fails_the_boot(seeded: str) -> None:
    with pytest.raises(ValidationError):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "BEDROCK_TIMEOUT_SECONDS": seeded})
        )


def test_embedding_and_qdrant_defaults_need_no_seeding() -> None:
    settings = Settings.from_provider(StubProvider({"API_KEY": "a" * 20}))

    assert settings.embedding_mode is EmbeddingMode.FASTEMBED
    assert settings.embedding_model == "BAAI/bge-small-en-v1.5"
    assert settings.embedding_sparse_model == "Qdrant/bm25"
    assert settings.embedding_cache_dir == ".cache/fastembed"
    assert settings.embedding_max_chars == 8000
    assert settings.qdrant_url == "http://localhost:6333"
    assert settings.qdrant_api_key == ""
    assert settings.qdrant_collection == "posts"
    assert settings.qdrant_vector_size == 384
    assert settings.qdrant_timeout_seconds == 10
    assert settings.related_limit == 3


def test_embedding_and_qdrant_values_trim_and_override() -> None:
    settings = Settings.from_provider(
        StubProvider(
            {
                "API_KEY": "a" * 20,
                "EMBEDDING_MODE": " inference ",
                "EMBEDDING_MODEL": " BAAI/bge-small-en-v1.5 ",
                "EMBEDDING_SPARSE_MODEL": " ",
                "QDRANT_URL": " https://cluster.example:6333 ",
                "QDRANT_API_KEY": " qdrant-key-000001 ",
                "QDRANT_COLLECTION": " posts_v1 ",
                "QDRANT_VECTOR_SIZE": "384",
                "QDRANT_TIMEOUT_SECONDS": "5",
                "EMBEDDING_MAX_CHARS": "4000",
                "RELATED_LIMIT": "7",
            }
        )
    )

    assert settings.embedding_mode is EmbeddingMode.INFERENCE
    assert settings.embedding_sparse_model == ""
    assert settings.qdrant_url == "https://cluster.example:6333"
    assert settings.qdrant_api_key == "qdrant-key-000001"
    assert settings.qdrant_collection == "posts_v1"
    assert settings.qdrant_timeout_seconds == 5
    assert settings.embedding_max_chars == 4000
    assert settings.related_limit == 7


def test_related_limit_out_of_range_fails_validation() -> None:
    for value in ("0", "101"):
        with pytest.raises(ValidationError, match="related_limit"):
            Settings.from_provider(
                StubProvider({"API_KEY": "a" * 20, "RELATED_LIMIT": value})
            )


def test_inference_without_a_qdrant_api_key_fails_the_boot() -> None:
    with pytest.raises(ValidationError, match="QDRANT_API_KEY"):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "EMBEDDING_MODE": "inference"})
        )


def test_fastembed_without_a_cache_dir_fails_the_boot() -> None:
    with pytest.raises(ValidationError, match="EMBEDDING_CACHE_DIR"):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "EMBEDDING_CACHE_DIR": "  "})
        )


@pytest.mark.parametrize("seeded", ["fake", "ollama", ""])
def test_an_unknown_embedding_mode_fails_the_boot(seeded: str) -> None:
    with pytest.raises(ValidationError, match="embedding_mode"):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "EMBEDDING_MODE": seeded})
        )


@pytest.mark.parametrize("seeded", ["localhost:6333", "ftp://x", ""])
def test_a_non_http_qdrant_url_fails_the_boot(seeded: str) -> None:
    with pytest.raises(ValidationError, match="QDRANT_URL"):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "QDRANT_URL": seeded})
        )


@pytest.mark.parametrize("seeded", ["0", "-1", "not-a-size"])
def test_a_non_positive_vector_size_fails_the_boot(seeded: str) -> None:
    with pytest.raises(ValidationError, match="qdrant_vector_size"):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "QDRANT_VECTOR_SIZE": seeded})
        )


def test_a_blank_embedding_model_fails_the_boot() -> None:
    with pytest.raises(ValidationError):
        Settings.from_provider(
            StubProvider({"API_KEY": "a" * 20, "EMBEDDING_MODEL": " "})
        )
