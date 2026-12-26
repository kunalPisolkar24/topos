"""Logs adapter: one LoggerProvider over the root logger; uvicorn's loggers stay off the OTel path."""

import logging
from typing import Any

from opentelemetry.instrumentation.logging.handler import LoggingHandler
from opentelemetry.sdk._logs import LoggerProvider
from opentelemetry.sdk._logs.export import (
    BatchLogRecordProcessor,
    LogRecordExporter,
)
from opentelemetry.sdk.resources import Resource

from .constants import FLUSH_TIMEOUT_MILLIS

_UVICORN_LOGGERS = ("uvicorn", "uvicorn.error", "uvicorn.access")
_SKIPPED_EVENT_FIELDS = ("event", "level", "logger", "time")


class _UnwrappingLoggingHandler(LoggingHandler):
    """A structlog-wrapped record carries its event dict as ``msg``; the stock
    handler would emit that dict's repr as the body and leak ``_logger`` /
    ``_name`` as attributes. Unwrap it: event text is the body, the remaining
    fields become log attributes, the exception becomes a stacktrace attribute.
    Plain stdlib records pass through untouched."""

    def _translate(self, record: logging.LogRecord) -> Any:
        if not isinstance(record.msg, dict):
            return super()._translate(record)
        event_dict = record.msg
        unwrapped = logging.makeLogRecord(dict(record.__dict__))
        unwrapped.msg = event_dict.get("event", "")
        unwrapped.args = ()
        unwrapped.__dict__.pop("_logger", None)
        unwrapped.__dict__.pop("_name", None)
        for key, value in event_dict.items():
            if key in _SKIPPED_EVENT_FIELDS:
                continue
            attribute = "exception.stacktrace" if key == "exception" else key
            unwrapped.__dict__[attribute] = value
        return super()._translate(unwrapped)


class LogsAdapter:
    """Starts once — the provider installs are global singletons, so a double
    start is a wiring bug and fails the boot loudly."""

    def __init__(self, log_exporter: LogRecordExporter) -> None:
        self._log_exporter = log_exporter
        self._provider: LoggerProvider | None = None
        self._handler: LoggingHandler | None = None
        self._processor: BatchLogRecordProcessor | None = None

    def start(self, resource: Resource) -> None:
        if self._provider is not None:
            raise RuntimeError("LogsAdapter already started")
        provider = LoggerProvider(resource=resource)
        processor = BatchLogRecordProcessor(
            self._log_exporter, export_timeout_millis=FLUSH_TIMEOUT_MILLIS
        )
        provider.add_log_record_processor(processor)
        handler = _UnwrappingLoggingHandler(logger_provider=provider, log_code_attributes=True)
        logging.getLogger().addHandler(handler)
        for name in _UVICORN_LOGGERS:
            logging.getLogger(name).propagate = False
        self._processor = processor
        self._provider = provider
        self._handler = handler

    def shutdown(self) -> None:
        """Detach the handler, flush, then stop the worker; idempotent."""
        if self._provider is None:
            return
        handler = self._handler
        provider = self._provider
        processor = self._processor
        self._provider = None
        self._processor = None
        self._handler = None
        if handler is not None:
            logging.getLogger().removeHandler(handler)
        try:
            provider.force_flush(timeout_millis=FLUSH_TIMEOUT_MILLIS)
        finally:
            if processor is not None:
                processor.shutdown()
