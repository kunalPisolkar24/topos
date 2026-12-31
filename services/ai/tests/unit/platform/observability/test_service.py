from typing import Any, cast

import pytest
from opentelemetry.sdk.metrics import MeterProvider
from opentelemetry.sdk.resources import Resource
from opentelemetry.sdk.trace import TracerProvider

from app.platform.observability.adapters.logs import LogsAdapter
from app.platform.observability.adapters.metrics import MetricsAdapter
from app.platform.observability.adapters.traces import TracesAdapter
from app.platform.observability.inputs import ObservabilityDependencies
from app.platform.observability.otel.service import ObservabilityService
from tests.unit.platform.observability.memory import (
    MemoryLogExporter,
    MemoryMetricExporter,
    MemorySpanExporter,
)

_Pipeline = tuple[
    ObservabilityService,
    tuple[MemorySpanExporter, MemoryMetricExporter, MemoryLogExporter],
]


class _StubAdapter:
    def __init__(self, name: str, order: list[str], *, fail: bool = False) -> None:
        self._name = name
        self._order = order
        self._fail = fail
        self._done = False
        self._meter_provider = MeterProvider()

    def provider(self) -> TracerProvider:
        return TracerProvider()

    def meter(self):
        return self._meter_provider.get_meter("stub")

    def shutdown(self) -> None:
        if self._done:
            return
        self._done = True
        if self._fail:
            raise RuntimeError("flush died")
        self._order.append(self._name)


def _stub_pipeline(
    order: list[str], *, traces_fail: bool = False
) -> ObservabilityService:
    return ObservabilityService(
        ObservabilityDependencies(
            traces=cast(
                TracesAdapter,
                cast(object, _StubAdapter("traces", order, fail=traces_fail)),
            ),
            metrics=cast(MetricsAdapter, cast(object, _StubAdapter("metrics", order))),
            logs=cast(LogsAdapter, cast(object, _StubAdapter("logs", order))),
        )
    )


@pytest.fixture(name="pipeline")
def _pipeline() -> _Pipeline:
    span_exporter = MemorySpanExporter()
    metric_exporter = MemoryMetricExporter()
    log_exporter = MemoryLogExporter()
    traces = TracesAdapter(span_exporter, sample_ratio=1.0)
    metrics = MetricsAdapter(metric_exporter, export_interval_millis=3600_000)
    logs = LogsAdapter(log_exporter)
    resource = Resource.create({"service.name": "ai"})
    traces.start(resource)
    metrics.start(resource)
    logs.start(resource)
    service = ObservabilityService(
        ObservabilityDependencies(traces=traces, metrics=metrics, logs=logs)
    )
    return service, (span_exporter, metric_exporter, log_exporter)


def _metric_points(
    exporter: MemoryMetricExporter,
) -> dict[str, list[tuple[dict[str, object], Any]]]:
    points: dict[str, list[tuple[dict[str, object], Any]]] = {}
    for batch in exporter.batches:
        for resource_batch in batch.resource_metrics:
            for scope_batch in resource_batch.scope_metrics:
                for metric in scope_batch.metrics:
                    for point in metric.data.data_points:
                        points.setdefault(metric.name, []).append(
                            (dict(cast(Any, point.attributes)), point)
                        )
    return points


def test_the_request_bracket_feeds_the_gauge_while_open(pipeline) -> None:
    service, (_, metric_exporter, _) = pipeline

    with service.track_request(), service.track_request():
        service.shutdown()

    gauge = _metric_points(metric_exporter)["in_flight_requests"]
    assert gauge[0][1].value == 2


def test_the_drain_runs_spans_first_then_metrics_then_logs() -> None:
    order: list[str] = []
    service = _stub_pipeline(order)

    service.shutdown()

    assert order == ["traces", "metrics", "logs"]


def test_the_drain_keeps_going_when_a_flush_dies() -> None:
    order: list[str] = []
    service = _stub_pipeline(order, traces_fail=True)

    service.shutdown()

    assert order == ["metrics", "logs"]


def test_the_drain_is_idempotent() -> None:
    order: list[str] = []
    service = _stub_pipeline(order)

    service.shutdown()
    service.shutdown()

    assert order == ["traces", "metrics", "logs"]
