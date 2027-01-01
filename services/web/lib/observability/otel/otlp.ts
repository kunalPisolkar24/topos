import { OTLPLogExporter } from "@opentelemetry/exporter-logs-otlp-http"
import { CompressionAlgorithm } from "@opentelemetry/otlp-exporter-base"
import {
  AggregationTemporalityPreference,
  OTLPMetricExporter,
} from "@opentelemetry/exporter-metrics-otlp-http"
import { OTLPTraceExporter } from "@opentelemetry/exporter-trace-otlp-http"

import {
  LOGS_PATH,
  METRICS_PATH,
  NEW_RELIC_KEY_HEADER,
  TRACES_PATH,
} from "./constants"
import type { ObservabilityInputs } from "./inputs"
import type { ExporterBundle } from "./types"

export function buildExporters(inputs: ObservabilityInputs): ExporterBundle {
  const base = inputs.endpoint.replace(/\/$/, "")
  const headers = { [NEW_RELIC_KEY_HEADER]: inputs.licenseKey }

  return {
    traceExporter: new OTLPTraceExporter({
      url: `${base}${TRACES_PATH}`,
      headers,
      compression: CompressionAlgorithm.GZIP,
    }),
    metricExporter: new OTLPMetricExporter({
      url: `${base}${METRICS_PATH}`,
      headers,
      compression: CompressionAlgorithm.GZIP,
      temporalityPreference: AggregationTemporalityPreference.DELTA,
    }),
    logExporter: new OTLPLogExporter({
      url: `${base}${LOGS_PATH}`,
      headers,
      compression: CompressionAlgorithm.GZIP,
    }),
  }
}
