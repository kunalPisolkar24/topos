import type { OTLPLogExporter } from "@opentelemetry/exporter-logs-otlp-http"
import type { OTLPMetricExporter } from "@opentelemetry/exporter-metrics-otlp-http"
import type { OTLPTraceExporter } from "@opentelemetry/exporter-trace-otlp-http"

export type ExporterBundle = {
  traceExporter: OTLPTraceExporter
  metricExporter: OTLPMetricExporter
  logExporter: OTLPLogExporter
}
