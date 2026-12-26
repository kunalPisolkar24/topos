"""The wired boot: one shared Resource, three injected exporters, app instrumentation.

Unset endpoint -> NullObservability (zero SDK objects); otherwise the build
either returns ready or fails the boot — there is no degraded middle state.
"""

from opentelemetry.exporter.otlp.proto.http import Compression
from opentelemetry.exporter.otlp.proto.http._log_exporter import OTLPLogExporter
from opentelemetry.exporter.otlp.proto.http.metric_exporter import OTLPMetricExporter
from opentelemetry.exporter.otlp.proto.http.trace_exporter import OTLPSpanExporter
from opentelemetry.instrumentation.fastapi import FastAPIInstrumentor
from opentelemetry.sdk.metrics import Counter, Histogram
from opentelemetry.sdk.metrics.export import AggregationTemporality

from ..adapters import LogsAdapter, MetricsAdapter, TracesAdapter
from ..inputs import BuildObservabilityInput, ObservabilityDependencies
from ..interfaces import Observability
from ..null import NullObservability
from .otlp import headers, logs_url, metrics_url, traces_url
from .resource import build_resource
from .service import ObservabilityService


def build_observability_service(build: BuildObservabilityInput) -> Observability:
    """Unset endpoint -> NullObservability (zero SDK objects); otherwise build ready or fail the boot."""
    settings = build.settings
    app = build.app
    # app is only consumed by the wired build; the disabled path installs nothing.
    endpoint = settings.otel_exporter_otlp_endpoint
    if endpoint is None:
        return NullObservability()
    license_key = settings.new_relic_license_key
    # Catches a bypassed Settings gate with an immediate, named error.
    if license_key is None:
        raise RuntimeError("an OTLP endpoint demands its ingest license key")
    resource = build_resource(
        settings.otel_service_name,
        settings.otel_service_version or "dev",
        str(build.flick),
    )
    traces = TracesAdapter(
        OTLPSpanExporter(
            endpoint=traces_url(endpoint),
            headers=headers(license_key),
            compression=Compression.Gzip,
        ),
        sample_ratio=settings.otel_trace_sample_ratio,
    )
    metrics = MetricsAdapter(
        OTLPMetricExporter(
            endpoint=metrics_url(endpoint),
            headers=headers(license_key),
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
            headers=headers(license_key),
            compression=Compression.Gzip,
        ),
    )
    traces.start(resource)
    metrics.start(resource)
    logs.start(resource)
    FastAPIInstrumentor.instrument_app(app, tracer_provider=traces.provider())
    # Starlette builds the middleware stack lazily inside the lifespan probe,
    # so rebuilding once here puts the ASGI spans on the serving path.
    app.middleware_stack = app.build_middleware_stack()
    return ObservabilityService(
        ObservabilityDependencies(traces=traces, metrics=metrics, logs=logs)
    )
