import { DiagLogLevel, context, diag, metrics as metricsApi, trace } from "@opentelemetry/api"
import { AsyncLocalStorageContextManager } from "@opentelemetry/context-async-hooks"
import { registerInstrumentations } from "@opentelemetry/instrumentation"
import { RuntimeNodeInstrumentation } from "@opentelemetry/instrumentation-runtime-node"

import { attachLogBridge, getLogger, setLogLevel } from "../logger"
import { LogsAdapter } from "../adapters/logs"
import { MetricsAdapter } from "../adapters/metrics"
import { TracesAdapter } from "../adapters/traces"
import { buildExporters } from "./otlp"
import { buildResource } from "./resource"
import { TelemetryService } from "./service"
import type { ObservabilityInputs } from "./inputs"

export function boot(inputs: ObservabilityInputs): TelemetryService {
  const log = getLogger({ module: "observability" })
  setLogLevel(inputs.logLevel)

  const exporters = buildExporters(inputs)
  const traces = new TracesAdapter(exporters.traceExporter)
  const metrics = new MetricsAdapter(exporters.metricExporter)
  const logs = new LogsAdapter(exporters.logExporter)

  const resource = buildResource(inputs)
  traces.start(resource, inputs.traceSampleRatio)
  metrics.start(resource)
  logs.start(resource)

  const service = new TelemetryService(traces, metrics, logs)

  const traceProvider = traces.getProvider()
  const meterProvider = metrics.getProvider()

  // Next.js built-in spans go through the global API, so the adapter
  // providers must be registered globally — registerInstrumentations only
  // reads globals, it never sets them.
  context.setGlobalContextManager(new AsyncLocalStorageContextManager().enable())
  if (traceProvider) {
    trace.setGlobalTracerProvider(traceProvider)
  }
  if (meterProvider) {
    metricsApi.setGlobalMeterProvider(meterProvider)
  }

  registerInstrumentations({
    instrumentations: [new RuntimeNodeInstrumentation()],
    ...(traceProvider ? { tracerProvider: traceProvider } : {}),
    ...(meterProvider ? { meterProvider } : {}),
  })

  diag.setLogger(
    {
      error: (message, ...args) => log.error({ diagArgs: args }, message),
      warn: (message, ...args) => log.warn({ diagArgs: args }, message),
      info: () => undefined,
      debug: () => undefined,
      verbose: () => undefined,
    },
    DiagLogLevel.WARN,
  )

  attachLogBridge(logs.getBridgeStream())

  log.info(
    {
      service: inputs.serviceName,
      environment: inputs.environmentType,
      realization: "otel",
    },
    "observability wired",
  )

  return service
}
