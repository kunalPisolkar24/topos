"""The JSON logger: structlog over stdlib transport, JSON on stdout always.

Installed twice at boot — blank identity at import, enriched from Settings
in the lifespan. The OTel handler rides the same stdlib records on a wired
boot; this module only owns the stdout sink.
"""

import json
import logging
import sys
from collections.abc import Callable
from typing import IO, Any

import structlog
from opentelemetry import trace
from structlog.typing import EventDict, WrappedLogger

_UVICORN_LOGGERS = ("uvicorn", "uvicorn.error", "uvicorn.access")
_HANDLER_MARKER = "_document_parser_json_handler"


def _parse_level(level: int | str) -> int:
    if isinstance(level, int):
        return level
    names = logging.getLevelNamesMapping()
    normalized = level.strip().lower()
    parsed = names.get("WARNING") if normalized == "warn" else names.get(normalized.upper())
    if parsed is None:
        raise ValueError(f"unknown log level: {level!r}")
    return parsed


def _identity_processor(identity: dict[str, str]) -> Callable[[WrappedLogger, str, EventDict], EventDict]:
    def process(_logger: WrappedLogger, _method_name: str, event_dict: EventDict) -> EventDict:
        for key, value in identity.items():
            event_dict.setdefault(key, value)
        return event_dict

    return process


def _add_trace_ids(_logger: WrappedLogger, _method_name: str, event_dict: EventDict) -> EventDict:
    span_context = trace.get_current_span().get_span_context()
    if span_context.is_valid:
        event_dict.setdefault("trace_id", trace.format_trace_id(span_context.trace_id))
        event_dict.setdefault("span_id", trace.format_span_id(span_context.span_id))
    return event_dict


def _rename_for_stdout(_logger: WrappedLogger, _method_name: str, event_dict: EventDict) -> EventDict:
    event_dict["msg"] = event_dict.pop("event", "")
    if "exception" in event_dict:
        event_dict["stacktrace"] = event_dict.pop("exception")
    return event_dict


def _dumps(obj: object, **kwargs: Any) -> str:
    kwargs.setdefault("default", str)
    kwargs.setdefault("ensure_ascii", False)
    return json.dumps(obj, **kwargs)


def configure_logging(
    level: int | str = logging.INFO,
    service: str = "",
    version: str = "",
    environment: str = "",
    stream: IO[str] | None = None,
) -> None:
    parsed_level = _parse_level(level)
    identity = {
        key: value
        for key, value in (
            ("service", service),
            ("version", version),
            ("environment", environment),
        )
        if value
    }
    identity_processor = _identity_processor(identity)
    shared = [
        identity_processor,
        _add_trace_ids,
        structlog.stdlib.add_log_level,
        structlog.stdlib.add_logger_name,
        structlog.processors.TimeStamper(fmt="iso", utc=True, key="time"),
        structlog.processors.StackInfoRenderer(),
        structlog.processors.format_exc_info,
    ]
    structlog.configure(
        processors=[*shared, structlog.stdlib.ProcessorFormatter.wrap_for_formatter],
        wrapper_class=structlog.stdlib.BoundLogger,
        logger_factory=structlog.stdlib.LoggerFactory(),
        cache_logger_on_first_use=False,
    )

    handler = logging.StreamHandler(stream if stream is not None else sys.stdout)
    handler.setFormatter(
        structlog.stdlib.ProcessorFormatter(
            processors=[
                structlog.stdlib.ProcessorFormatter.remove_processors_meta,
                _rename_for_stdout,
                structlog.processors.JSONRenderer(serializer=_dumps),
            ],
            foreign_pre_chain=shared,
        )
    )
    setattr(handler, _HANDLER_MARKER, True)
    handler.setLevel(parsed_level)

    root = logging.getLogger()
    for candidate in (root, *(logging.getLogger(name) for name in _UVICORN_LOGGERS)):
        for existing in list(candidate.handlers):
            if getattr(existing, _HANDLER_MARKER, False):
                candidate.removeHandler(existing)
    root.addHandler(handler)
    root.setLevel(parsed_level)
    # Uvicorn's loggers render JSON on stdout like everyone else but stay
    # off the OTel path: they never propagate past their own handler.
    for name in _UVICORN_LOGGERS:
        uvicorn_logger = logging.getLogger(name)
        for existing in list(uvicorn_logger.handlers):
            uvicorn_logger.removeHandler(existing)
        uvicorn_logger.addHandler(handler)
        uvicorn_logger.propagate = False
