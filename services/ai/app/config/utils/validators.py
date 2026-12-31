from ..constants import DEFAULT_LOG_LEVEL

_LOG_LEVELS = ("debug", "info", "warning", "error", "critical")


def lowered_trimmed(value: object) -> object:
    if isinstance(value, str):
        return value.strip().lower()
    return value


def trimmed_optional(value: object) -> str:
    if value is None:
        return ""
    if not isinstance(value, str):
        raise TypeError("value must be a string")
    return value.strip()


def optional_trimmed(value: object) -> str | None:
    if value is None:
        return None
    if not isinstance(value, str):
        raise TypeError("value must be a string")
    trimmed = value.strip()
    return trimmed or None


def trimmed_required(value: object) -> str:
    if not isinstance(value, str):
        raise TypeError("value must be a non-empty string")
    return value.strip()


def http_url(value: object, key: str) -> str:
    if not isinstance(value, str) or not value.strip():
        raise ValueError(f"{key} must be a non-empty http(s) URL")
    trimmed = value.strip()
    if not trimmed.startswith(("http://", "https://")):
        raise ValueError(f"{key} must start with http:// or https://")
    return trimmed


def optional_http_url(value: object, key: str) -> str | None:
    if value is None:
        return None
    if not isinstance(value, str):
        raise TypeError(f"{key} must be an http(s) URL")
    trimmed = value.strip()
    if not trimmed:
        return None
    if not trimmed.startswith(("http://", "https://")):
        raise ValueError(f"{key} must start with http:// or https://")
    return trimmed


def db_url(value: object) -> str:
    if not isinstance(value, str) or not value.strip():
        raise ValueError("DATABASE_URL is required")
    trimmed = value.strip()
    if not trimmed.startswith(("postgres://", "postgresql://")):
        raise ValueError("DATABASE_URL must be a postgres:// or postgresql:// URL")
    return trimmed


def log_level(value: object) -> str:
    if value is None:
        return DEFAULT_LOG_LEVEL
    if not isinstance(value, str):
        raise TypeError("LOG_LEVEL must be one of debug, info, warn, error, critical")
    normalized = value.strip().lower()
    if not normalized:
        return DEFAULT_LOG_LEVEL
    if normalized == "warn":
        normalized = "warning"
    if normalized not in _LOG_LEVELS:
        raise ValueError(
            "LOG_LEVEL must be one of debug, info, warn, error, critical; "
            f"got {value!r}"
        )
    return normalized


def sample_ratio(value: float) -> float:
    if not 0.0 < value <= 1.0:
        raise ValueError("trace sample ratio must lie in the interval (0, 1]")
    return value
