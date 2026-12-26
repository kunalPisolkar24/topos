"""Metrics adapter: one MeterProvider against the shared Resource; delta temporality, 15 s cadence."""

from opentelemetry.metrics import Meter
from opentelemetry.sdk.metrics import MeterProvider
from opentelemetry.sdk.metrics.export import (
    MetricExporter,
    PeriodicExportingMetricReader,
)
from opentelemetry.sdk.resources import Resource

from .constants import FLUSH_TIMEOUT_MILLIS


class MetricsAdapter:
    """Starts once — the provider installs are global singletons, so a double
    start is a wiring bug and fails the boot loudly."""

    _DEFAULT_INTERVAL_MILLIS = 15_000

    def __init__(
        self,
        metric_exporter: MetricExporter,
        export_interval_millis: int = _DEFAULT_INTERVAL_MILLIS,
    ) -> None:
        self._metric_exporter = metric_exporter
        self._export_interval_millis = export_interval_millis
        self._provider: MeterProvider | None = None

    def start(self, resource: Resource) -> None:
        if self._provider is not None:
            raise RuntimeError("MetricsAdapter already started")
        reader = PeriodicExportingMetricReader(
            self._metric_exporter,
            export_interval_millis=self._export_interval_millis,
            export_timeout_millis=FLUSH_TIMEOUT_MILLIS,
        )
        self._provider = MeterProvider(resource=resource, metric_readers=[reader])

    def meter(self) -> Meter:
        """The facade builds instruments through this, never OTel module globals."""
        if self._provider is None:
            raise RuntimeError("MetricsAdapter has no meter; start() first")
        return self._provider.get_meter(__name__)

    def shutdown(self) -> None:
        """The 5 s cap clamps the reader's 30 s default budget at a dead endpoint."""
        if self._provider is None:
            return
        provider = self._provider
        self._provider = None
        provider.shutdown(timeout_millis=FLUSH_TIMEOUT_MILLIS)
