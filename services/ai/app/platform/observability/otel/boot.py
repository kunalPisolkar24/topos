from opentelemetry.exporter.otlp.proto.http import Compression
from opentelemetry.exporter.otlp.proto.http._log_exporter import OTLPLogExporter
from opentelemetry.exporter.otlp.proto.http.metric_exporter import OTLPMetricExporter
from opentelemetry.exporter.otlp.proto.http.trace_exporter import OTLPSpanExporter
from opentelemetry.instrumentation.fastapi import FastAPIInstrumentor
from opentelemetry.sdk.metrics import Counter, Histogram
from opentelemetry.sdk.metrics.export import AggregationTemporality

from ..adapters.logs import LogsAdapter
from ..adapters.metrics import MetricsAdapter
from ..adapters.traces import TracesAdapter
from ..inputs import BuildObservabilityInput, ObservabilityDependencies
from ..interfaces import Observability
from ..null import NullObservability
from ..utils.constants import DEFAULT_SERVICE_VERSION
from .otlp import headers, logs_url, metrics_url, traces_url
from .resource import build_resource
from .service import ObservabilityService


def build_observability_service(build: BuildObservabilityInput) -> Observability:
    settings = build.settings
    app = build.app
    endpoint = settings.otel_exporter_otlp_endpoint
    if endpoint is None:
        return NullObservability()
    license_key = settings.new_relic_license_key
    if license_key is None:
        raise RuntimeError("an OTLP endpoint demands its ingest license key")
    resource = build_resource(
        settings.otel_service_name,
        settings.otel_service_version or DEFAULT_SERVICE_VERSION,
        str(build.flick),
    )
    export_headers = headers(license_key)
    traces = TracesAdapter(
        OTLPSpanExporter(
            endpoint=traces_url(endpoint),
            headers=export_headers,
            compression=Compression.Gzip,
        ),
        sample_ratio=settings.otel_trace_sample_ratio,
    )
    metrics = MetricsAdapter(
        OTLPMetricExporter(
            endpoint=metrics_url(endpoint),
            headers=export_headers,
            compression=Compression.Gzip,
            preferred_temporality={
                Counter: AggregationTemporality.DELTA,
                Histogram: AggregationTemporality.DELTA,
            },
        ),
    )
    logs = LogsAdapter(
        OTLPLogExporter(
            endpoint=logs_url(endpoint),
            headers=export_headers,
            compression=Compression.Gzip,
        ),
    )
    for adapter in (traces, metrics, logs):
        adapter.start(resource)
    FastAPIInstrumentor.instrument_app(app, tracer_provider=traces.provider())
    app.middleware_stack = app.build_middleware_stack()
    return ObservabilityService(
        ObservabilityDependencies(traces=traces, metrics=metrics, logs=logs)
    )
