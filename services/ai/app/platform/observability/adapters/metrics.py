from opentelemetry.metrics import Meter
from opentelemetry.sdk.metrics import MeterProvider
from opentelemetry.sdk.metrics.export import (
    MetricExporter,
    PeriodicExportingMetricReader,
)
from opentelemetry.sdk.resources import Resource

from ..utils.constants import EXPORT_INTERVAL_MILLIS, FLUSH_TIMEOUT_MILLIS


class MetricsAdapter:
    def __init__(
        self,
        metric_exporter: MetricExporter,
        export_interval_millis: int = EXPORT_INTERVAL_MILLIS,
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
        if self._provider is None:
            raise RuntimeError("MetricsAdapter has no meter; start() first")
        return self._provider.get_meter(__name__)

    def shutdown(self) -> None:
        if self._provider is None:
            return
        provider = self._provider
        self._provider = None
        provider.shutdown(timeout_millis=FLUSH_TIMEOUT_MILLIS)
