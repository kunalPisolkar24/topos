// @vitest-environment node
import { describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  traceCalls: [] as unknown[][],
  metricCalls: [] as unknown[][],
  logCalls: [] as unknown[][],
}))

vi.mock("@opentelemetry/exporter-trace-otlp-http", () => ({
  OTLPTraceExporter: class {
    constructor(...args: unknown[]) {
      h.traceCalls.push(args)
    }
  },
}))

vi.mock("@opentelemetry/exporter-metrics-otlp-http", () => ({
  OTLPMetricExporter: class {
    constructor(...args: unknown[]) {
      h.metricCalls.push(args)
    }
  },
  AggregationTemporalityPreference: { DELTA: "DELTA_TOKEN", CUMULATIVE: "CUMULATIVE_TOKEN" },
}))

vi.mock("@opentelemetry/exporter-logs-otlp-http", () => ({
  OTLPLogExporter: class {
    constructor(...args: unknown[]) {
      h.logCalls.push(args)
    }
  },
}))

vi.mock("@opentelemetry/otlp-exporter-base", () => ({
  CompressionAlgorithm: { GZIP: "GZIP_TOKEN", NONE: "NONE_TOKEN" },
}))

import { ATTR_SERVICE_NAME } from "@opentelemetry/semantic-conventions"

import { buildExporters } from "@/lib/observability/otel/otlp"
import { buildResource } from "@/lib/observability/otel/resource"

const inputs = {
  endpoint: "https://otlp.example.com/",
  licenseKey: "license-key-1234567890",
  serviceName: "web",
  serviceVersion: "9.9.9",
  environmentType: "staging",
  traceSampleRatio: 0.25,
  logLevel: "info",
}

describe("buildExporters", () => {
  it("trims trailing slash, appends signal paths, api-key header, GZIP, DELTA for metrics", () => {
    const bundle = buildExporters({ ...inputs })
    const headers = { "api-key": inputs.licenseKey }
    expect(h.traceCalls).toEqual([
      [{ url: "https://otlp.example.com/v1/traces", headers, compression: "GZIP_TOKEN" }],
    ])
    expect(h.metricCalls).toEqual([
      [
        {
          url: "https://otlp.example.com/v1/metrics",
          headers,
          compression: "GZIP_TOKEN",
          temporalityPreference: "DELTA_TOKEN",
        },
      ],
    ])
    expect(h.logCalls).toEqual([
      [{ url: "https://otlp.example.com/v1/logs", headers, compression: "GZIP_TOKEN" }],
    ])
    expect(bundle.traceExporter).toBeDefined()
    expect(bundle.metricExporter).toBeDefined()
    expect(bundle.logExporter).toBeDefined()
  })

  it("endpoint without trailing slash is unchanged", () => {
    buildExporters({ ...inputs, endpoint: "https://otlp.example.com" })
    expect((h.traceCalls.at(-1)?.[0] as { url: string }).url).toBe(
      "https://otlp.example.com/v1/traces",
    )
  })
})

describe("buildResource", () => {
  it("sets service name/version and environment under both convention keys", () => {
    const resource = buildResource(inputs)
    const attrs = resource.attributes
    expect(attrs[ATTR_SERVICE_NAME]).toBe("web")
    expect(attrs["service.version"]).toBe("9.9.9")
    expect(attrs["deployment.environment.name"]).toBe("staging")
    expect(attrs["deployment.environment"]).toBe("staging")
  })
})
