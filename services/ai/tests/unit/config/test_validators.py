import pytest

from app.config.utils.validators import (
    db_url,
    http_url,
    log_level,
    lowered_trimmed,
    optional_http_url,
    optional_trimmed,
    sample_ratio,
    trimmed_optional,
    trimmed_required,
)


def test_lowered_trimmed_only_touches_strings() -> None:
    assert lowered_trimmed(" FastEmbed ") == "fastembed"
    assert lowered_trimmed(3) == 3
    assert lowered_trimmed(None) is None


def test_trimmed_optional_maps_none_to_empty_and_trims() -> None:
    assert trimmed_optional(None) == ""
    assert trimmed_optional(" value ") == "value"
    with pytest.raises(TypeError, match="value must be a string"):
        trimmed_optional(3)


def test_optional_trimmed_maps_blank_to_none_and_trims() -> None:
    assert optional_trimmed(None) is None
    assert optional_trimmed(" ") is None
    assert optional_trimmed(" value ") == "value"
    with pytest.raises(TypeError, match="value must be a string"):
        optional_trimmed(3)


def test_trimmed_required_rejects_non_strings() -> None:
    assert trimmed_required(" value ") == "value"
    with pytest.raises(TypeError, match="value must be a non-empty string"):
        trimmed_required(None)


def test_http_url_trims_and_requires_a_scheme() -> None:
    assert http_url(" https://cluster.example:6333 ", "QDRANT_URL") == (
        "https://cluster.example:6333"
    )
    with pytest.raises(ValueError, match="QDRANT_URL must be a non-empty"):
        http_url(" ", "QDRANT_URL")
    with pytest.raises(ValueError, match="QDRANT_URL must start with"):
        http_url("ftp://x", "QDRANT_URL")


def test_optional_http_url_maps_blank_to_none() -> None:
    assert optional_http_url(None, "AWS_ENDPOINT_URL") is None
    assert optional_http_url(" ", "AWS_ENDPOINT_URL") is None
    assert optional_http_url(" http://localhost:4566 ", "AWS_ENDPOINT_URL") == (
        "http://localhost:4566"
    )
    with pytest.raises(TypeError, match="AWS_ENDPOINT_URL must be an http"):
        optional_http_url(3, "AWS_ENDPOINT_URL")
    with pytest.raises(ValueError, match="AWS_ENDPOINT_URL must start with"):
        optional_http_url("localhost:4566", "AWS_ENDPOINT_URL")


def test_db_url_requires_a_db_scheme() -> None:
    assert db_url(" postgres://ai@localhost/db ") == "postgres://ai@localhost/db"
    assert db_url("postgresql://ai@localhost/db") == "postgresql://ai@localhost/db"
    with pytest.raises(ValueError, match="DATABASE_URL is required"):
        db_url("")
    with pytest.raises(ValueError, match="DATABASE_URL must be a postgres"):
        db_url("mysql://ai@localhost/db")


@pytest.mark.parametrize(
    ("raw", "expected"),
    [
        (None, "info"),
        ("", "info"),
        ("  ", "info"),
        ("DEBUG", "debug"),
        ("warn", "warning"),
        ("WARNING", "warning"),
        ("error", "error"),
        ("critical", "critical"),
    ],
)
def test_log_level_normalizes(raw: object, expected: str) -> None:
    assert log_level(raw) == expected


def test_log_level_rejects_unknown_values() -> None:
    with pytest.raises(TypeError, match="LOG_LEVEL must be one of"):
        log_level(3)
    with pytest.raises(ValueError, match="LOG_LEVEL must be one of"):
        log_level("verbose")


@pytest.mark.parametrize("value", [0.0, -0.5, 1.5])
def test_sample_ratio_stays_inside_its_unit_interval(value: float) -> None:
    with pytest.raises(ValueError, match="trace sample ratio"):
        sample_ratio(value)


@pytest.mark.parametrize("value", [0.25, 1.0])
def test_sample_ratio_accepts_its_interval(value: float) -> None:
    assert sample_ratio(value) == value
