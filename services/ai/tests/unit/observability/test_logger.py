"""The JSON stdout logger: structlog shape, identity, gating, trace join,
and the OTel handler's unwrap of structlog records — all on a StringIO sink."""

import io
import json
import logging
from collections.abc import Iterator
from typing import Any

import pytest
import structlog
from opentelemetry import trace
from opentelemetry.sdk.resources import Resource
from opentelemetry.sdk.trace import TracerProvider

from app.observability.adapters import LogsAdapter
from app.observability.logger import configure_logging
from tests.unit.observability.memory import MemoryLogExporter

_UVICORN_LOGGERS = ("uvicorn", "uvicorn.error", "uvicorn.access")


@pytest.fixture(autouse=True)
def _isolated_logging() -> Iterator[None]:
    root = logging.getLogger()
    saved_handlers = list(root.handlers)
    saved_level = root.level
    saved_uvicorn = {
        name: (
            list(logging.getLogger(name).handlers),
            logging.getLogger(name).level,
            logging.getLogger(name).propagate,
        )
        for name in _UVICORN_LOGGERS
    }
    yield
    root.handlers = saved_handlers
    root.setLevel(saved_level)
    for name, (handlers, level, propagate) in saved_uvicorn.items():
        logger = logging.getLogger(name)
        logger.handlers = handlers
        logger.setLevel(level)
        logger.propagate = propagate
    structlog.reset_defaults()


def _records(stream: io.StringIO) -> list[dict[str, Any]]:
    return [json.loads(line) for line in stream.getvalue().splitlines() if line.strip()]


def test_emits_json_with_identity_fields() -> None:
    stream = io.StringIO()
    configure_logging(
        "info", service="document-parser", version="1.2.3", environment="prod", stream=stream
    )

    structlog.get_logger("app.test.subject").info("payload ready", attempt=3)
    logging.getLogger("app.test.foreign").info("hello %s", "world")

    structured, foreign = _records(stream)
    assert structured["msg"] == "payload ready"
    assert structured["level"] == "info"
    assert structured["logger"] == "app.test.subject"
    assert structured["service"] == "document-parser"
    assert structured["version"] == "1.2.3"
    assert structured["environment"] == "prod"
    assert structured["attempt"] == 3
    assert "time" in structured
    assert foreign["msg"] == "hello world"
    assert foreign["logger"] == "app.test.foreign"
    assert foreign["service"] == "document-parser"


def test_blank_identity_is_omitted() -> None:
    stream = io.StringIO()
    configure_logging(stream=stream)

    structlog.get_logger("app.test.subject").info("payload ready")

    (record,) = _records(stream)
    assert "service" not in record
    assert "version" not in record
    assert "environment" not in record


def test_the_level_gates_below_threshold_records() -> None:
    stream = io.StringIO()
    configure_logging("info", stream=stream)
    logger = structlog.get_logger("app.test.subject")

    logger.debug("below the gate")
    logger.info("kept")

    assert [record["msg"] for record in _records(stream)] == ["kept"]


def test_warn_is_a_level_name() -> None:
    stream = io.StringIO()
    configure_logging("warn", stream=stream)

    structlog.get_logger("app.test.subject").warning("kept")

    (record,) = _records(stream)
    assert record["level"] == "warning"


def test_an_unknown_level_fails_loud() -> None:
    with pytest.raises(ValueError, match="unknown log level"):
        configure_logging("bogus", stream=io.StringIO())


def test_trace_ids_join_the_current_span() -> None:
    stream = io.StringIO()
    configure_logging(stream=stream)
    logger = structlog.get_logger("app.test.subject")
    tracer = TracerProvider().get_tracer("test")

    with tracer.start_as_current_span("probe") as span:
        logger.info("traced")
        span_context = span.get_span_context()
    logger.info("untraced")

    traced, untraced = _records(stream)
    assert traced["trace_id"] == trace.format_trace_id(span_context.trace_id)
    assert traced["span_id"] == trace.format_span_id(span_context.span_id)
    assert "trace_id" not in untraced
    assert "span_id" not in untraced


def test_an_exception_renders_as_a_stacktrace() -> None:
    stream = io.StringIO()
    configure_logging(stream=stream)

    try:
        raise ValueError("boom")
    except ValueError:
        structlog.get_logger("app.test.subject").warning("drain failed", exc_info=True)

    (record,) = _records(stream)
    assert "ValueError: boom" in record["stacktrace"]
    assert "exception" not in record


def test_reconfigure_replaces_the_stdout_handler() -> None:
    first, second = io.StringIO(), io.StringIO()
    configure_logging("info", service="one", stream=first)
    configure_logging("info", service="two", stream=second)

    structlog.get_logger("app.test.subject").info("payload ready")

    assert first.getvalue() == ""
    (record,) = _records(second)
    assert record["service"] == "two"


def test_the_uvicorn_loggers_render_json_without_propagating() -> None:
    stream = io.StringIO()
    configure_logging(stream=stream)

    logging.getLogger("uvicorn.access").info('127.0.0.1 - "GET /health"')

    (record,) = _records(stream)
    assert record["logger"] == "uvicorn.access"
    assert "GET /health" in record["msg"]
    assert logging.getLogger("uvicorn.access").propagate is False


def test_the_otel_handler_unwraps_structlog_records() -> None:
    configure_logging(stream=io.StringIO())
    exporter = MemoryLogExporter()
    adapter = LogsAdapter(exporter)
    adapter.start(Resource.create({"service.name": "document-parser"}))
    try:
        structlog.get_logger("app.test.subject").info("payload ready", attempt=3)
    finally:
        adapter.shutdown()

    (finished,) = exporter.finished_records
    assert finished.log_record.body == "payload ready"
    attributes = finished.log_record.attributes
    assert attributes["attempt"] == 3
    assert "_logger" not in attributes
    assert "_name" not in attributes


def test_the_otel_handler_carries_a_structlog_exception_as_a_stacktrace() -> None:
    configure_logging(stream=io.StringIO())
    exporter = MemoryLogExporter()
    adapter = LogsAdapter(exporter)
    adapter.start(Resource.create({"service.name": "document-parser"}))
    try:
        try:
            raise ValueError("boom")
        except ValueError:
            structlog.get_logger("app.test.subject").warning(
                "drain failed", adapter="LogsAdapter", exc_info=True
            )
    finally:
        adapter.shutdown()

    (finished,) = exporter.finished_records
    assert finished.log_record.body == "drain failed"
    attributes = finished.log_record.attributes
    assert attributes["adapter"] == "LogsAdapter"
    assert "ValueError: boom" in attributes["exception.stacktrace"]
    assert "_logger" not in attributes
