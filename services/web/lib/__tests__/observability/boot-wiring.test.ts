// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => {
  const rec = () => {
    const f = ((...a: unknown[]) => {
      f.calls.push(a)
      return undefined
    }) as ((...a: unknown[]) => void) & { calls: unknown[][] }
    f.calls = []
    return f
  }
  return {
    log: { info: rec(), warn: rec(), error: rec() },
    setLogLevelCalls: [] as unknown[][],
    attachCalls: [] as unknown[][],
    exporters: { traceExporter: { kind: "trace" }, metricExporter: { kind: "metrics" }, logExporter: { kind: "logs" } },
    buildExportersCalls: [] as unknown[][],
    resource: { kind: "resource" },
    buildResourceCalls: [] as unknown[][],
    traceProvider: null as unknown,
    meterProvider: null as unknown,
    bridge: { kind: "bridge-stream" },
    traceInstances: [] as Record<string, unknown>[],
    metricInstances: [] as Record<string, unknown>[],
    logInstances: [] as Record<string, unknown>[],
    serviceInstances: [] as Record<string, unknown>[],
    globalTracerCalls: [] as unknown[][],
    globalMeterCalls: [] as unknown[][],
    globalContextCalls: [] as unknown[][],
    ctxEnableCalls: 0,
    registerCalls: [] as unknown[][],
    runtimeInstances: [] as Record<string, unknown>[],
    diagLogger: null as Record<string, (...a: unknown[]) => void> | null,
    diagLevel: null as unknown,
  }
})

function fakeAdapterClass(kind: "trace" | "metric" | "log", store: Record<string, unknown>[]) {
  return class {
    startCalls: unknown[][] = []
    exporter: unknown
    constructor(exporter: unknown) {
      this.exporter = exporter
      store.push(this as unknown as Record<string, unknown>)
    }
    start(...args: unknown[]) {
      this.startCalls.push(args)
    }
    getProvider() {
      return kind === "trace" ? h.traceProvider : kind === "metric" ? h.meterProvider : null
    }
    getBridgeStream() {
      return h.bridge
    }
  }
}

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => h.log,
  setLogLevel: (...a: unknown[]) => {
    h.setLogLevelCalls.push(a)
  },
  attachLogBridge: (...a: unknown[]) => {
    h.attachCalls.push(a)
  },
}))

vi.mock("@/lib/observability/otel/otlp", () => ({
  buildExporters: (...a: unknown[]) => {
    h.buildExportersCalls.push(a)
    return h.exporters
  },
}))

vi.mock("@/lib/observability/otel/resource", () => ({
  buildResource: (...a: unknown[]) => {
    h.buildResourceCalls.push(a)
    return h.resource
  },
}))

vi.mock("@/lib/observability/adapters/traces", () => ({
  TracesAdapter: fakeAdapterClass("trace", h.traceInstances),
}))
vi.mock("@/lib/observability/adapters/metrics", () => ({
  MetricsAdapter: fakeAdapterClass("metric", h.metricInstances),
}))
vi.mock("@/lib/observability/adapters/logs", () => ({
  LogsAdapter: fakeAdapterClass("log", h.logInstances),
}))

vi.mock("@/lib/observability/otel/service", () => ({
  TelemetryService: class {
    args: unknown[]
    constructor(...args: unknown[]) {
      this.args = args
      h.serviceInstances.push(this as unknown as Record<string, unknown>)
    }
  },
}))

vi.mock("@opentelemetry/api", () => ({
  DiagLogLevel: { WARN: 2 },
  context: {
    setGlobalContextManager: (...a: unknown[]) => {
      h.globalContextCalls.push(a)
    },
  },
  diag: {
    setLogger: (logger: Record<string, (...a: unknown[]) => void>, level: unknown) => {
      h.diagLogger = logger
      h.diagLevel = level
    },
  },
  metrics: {
    setGlobalMeterProvider: (...a: unknown[]) => {
      h.globalMeterCalls.push(a)
    },
  },
  trace: {
    setGlobalTracerProvider: (...a: unknown[]) => {
      h.globalTracerCalls.push(a)
    },
  },
}))

vi.mock("@opentelemetry/context-async-hooks", () => ({
  AsyncLocalStorageContextManager: class {
    enable() {
      h.ctxEnableCalls += 1
      return this
    }
  },
}))

vi.mock("@opentelemetry/instrumentation", () => ({
  registerInstrumentations: (...a: unknown[]) => {
    h.registerCalls.push(a)
  },
}))

vi.mock("@opentelemetry/instrumentation-runtime-node", () => ({
  RuntimeNodeInstrumentation: class {
    constructor() {
      h.runtimeInstances.push(this as unknown as Record<string, unknown>)
    }
  },
}))

const inputs = {
  endpoint: "https://otlp.example.com",
  licenseKey: "1234567890abcdef",
  serviceName: "web",
  serviceVersion: "1.0.0",
  environmentType: "prod",
  traceSampleRatio: 0.3,
  logLevel: "warn",
}

async function loadBoot() {
  vi.resetModules()
  return import("@/lib/observability/otel/boot")
}

beforeEach(() => {
  h.log.info.calls.length = 0
  h.log.warn.calls.length = 0
  h.log.error.calls.length = 0
  h.setLogLevelCalls.length = 0
  h.attachCalls.length = 0
  h.buildExportersCalls.length = 0
  h.buildResourceCalls.length = 0
  h.traceProvider = null
  h.meterProvider = null
  h.traceInstances.length = 0
  h.metricInstances.length = 0
  h.logInstances.length = 0
  h.serviceInstances.length = 0
  h.globalTracerCalls.length = 0
  h.globalMeterCalls.length = 0
  h.globalContextCalls.length = 0
  h.ctxEnableCalls = 0
  h.registerCalls.length = 0
  h.runtimeInstances.length = 0
  h.diagLogger = null
  h.diagLevel = null
})

describe("boot wiring", () => {
  it("starts adapters with resource, builds service, registers globals when providers present", async () => {
    h.traceProvider = { kind: "trace-provider" }
    h.meterProvider = { kind: "meter-provider" }
    const { boot } = await loadBoot()
    const service = boot(inputs)

    expect(h.setLogLevelCalls).toEqual([["warn"]])
    expect(h.buildExportersCalls).toEqual([[inputs]])
    expect(h.buildResourceCalls).toEqual([[inputs]])

    expect(h.traceInstances).toHaveLength(1)
    expect(h.traceInstances[0].exporter).toBe(h.exporters.traceExporter)
    expect(h.traceInstances[0].startCalls).toEqual([[h.resource, 0.3]])
    expect(h.metricInstances[0].exporter).toBe(h.exporters.metricExporter)
    expect(h.metricInstances[0].startCalls).toEqual([[h.resource]])
    expect(h.logInstances[0].exporter).toBe(h.exporters.logExporter)
    expect(h.logInstances[0].startCalls).toEqual([[h.resource]])

    expect(h.serviceInstances).toHaveLength(1)
    expect(h.serviceInstances[0].args).toEqual([
      h.traceInstances[0],
      h.metricInstances[0],
      h.logInstances[0],
    ])
    expect(service).toBe(h.serviceInstances[0])

    expect(h.globalContextCalls).toHaveLength(1)
    expect(h.ctxEnableCalls).toBe(1)
    expect(h.globalTracerCalls).toEqual([[h.traceProvider]])
    expect(h.globalMeterCalls).toEqual([[h.meterProvider]])

    expect(h.registerCalls).toHaveLength(1)
    const payload = h.registerCalls[0][0] as Record<string, unknown>
    expect(payload.instrumentations).toHaveLength(1)
    expect(payload.tracerProvider).toBe(h.traceProvider)
    expect(payload.meterProvider).toBe(h.meterProvider)

    expect(h.attachCalls).toEqual([[h.bridge]])
    expect(h.log.info.calls).toEqual([
      [
        { service: "web", environment: "prod", realization: "otel" },
        "observability wired",
      ],
    ])
  })

  it("omits global registration and instrumentation spreads when providers are null", async () => {
    const { boot } = await loadBoot()
    boot(inputs)
    expect(h.globalTracerCalls).toEqual([])
    expect(h.globalMeterCalls).toEqual([])
    expect(h.globalContextCalls).toHaveLength(1)
    const payload = h.registerCalls[0][0] as Record<string, unknown>
    expect(payload).not.toHaveProperty("tracerProvider")
    expect(payload).not.toHaveProperty("meterProvider")
    expect(payload.instrumentations).toHaveLength(1)
  })

  it("includes only the present provider in the instrumentation payload", async () => {
    h.traceProvider = { kind: "trace-provider" }
    const { boot } = await loadBoot()
    boot(inputs)
    expect(h.globalTracerCalls).toEqual([[h.traceProvider]])
    expect(h.globalMeterCalls).toEqual([])
    const payload = h.registerCalls[0][0] as Record<string, unknown>
    expect(payload.tracerProvider).toBe(h.traceProvider)
    expect(payload).not.toHaveProperty("meterProvider")
  })

  it("diag logger forwards error/warn with args and ignores info/debug/verbose", async () => {
    const { boot } = await loadBoot()
    boot(inputs)
    expect(h.diagLevel).toBe(2)
    const diag = h.diagLogger as NonNullable<typeof h.diagLogger>
    diag.error("e-msg", "a1", 2)
    diag.warn("w-msg")
    diag.info("i-msg")
    diag.debug("d-msg")
    diag.verbose("v-msg")
    expect(h.log.error.calls).toEqual([[{ diagArgs: ["a1", 2] }, "e-msg"]])
    expect(h.log.warn.calls).toEqual([[{ diagArgs: [] }, "w-msg"]])
    // info calls: only the boot "observability wired" via log.info, diag info ignored
    expect(h.log.info.calls).toHaveLength(1)
  })
})
