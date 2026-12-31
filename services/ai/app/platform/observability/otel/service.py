import threading
from collections.abc import Iterator
from contextlib import contextmanager

import structlog
from opentelemetry.metrics import Meter, Observation

from ..inputs import ObservabilityDependencies
from .constants import INSTRUMENT_IN_FLIGHT

logger = structlog.get_logger(__name__)


class _InFlight:
    def __init__(self) -> None:
        self._lock = threading.Lock()
        self._count = 0

    def begin(self) -> None:
        with self._lock:
            self._count += 1

    def end(self) -> None:
        with self._lock:
            self._count -= 1

    def value(self) -> int:
        with self._lock:
            return self._count


class ObservabilityService:
    def __init__(self, deps: ObservabilityDependencies) -> None:
        self._traces = deps.traces
        self._metrics = deps.metrics
        self._logs = deps.logs
        self._in_flight = _InFlight()
        meter: Meter = deps.metrics.meter()
        meter.create_observable_gauge(
            INSTRUMENT_IN_FLIGHT, callbacks=[self._in_flight_value]
        )

    def _in_flight_value(self, _options: object) -> Iterator[Observation]:
        yield Observation(self._in_flight.value())

    @contextmanager
    def track_request(self) -> Iterator[None]:
        self._in_flight.begin()
        try:
            yield
        finally:
            self._in_flight.end()

    def shutdown(self) -> None:
        for adapter in (self._traces, self._metrics, self._logs):
            try:
                adapter.shutdown()
            except Exception:
                logger.warning(
                    "observability drain failed",
                    adapter=type(adapter).__name__,
                    exc_info=True,
                )
