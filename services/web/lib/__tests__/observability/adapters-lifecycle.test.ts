// @vitest-environment node
import { resourceFromAttributes } from "@opentelemetry/resources"
import { afterEach, describe, expect, it, vi } from "vitest"

import { MetricsAdapter } from "@/lib/observability/adapters/metrics"
import { TracesAdapter } from "@/lib/observability/adapters/traces"

const resource = resourceFromAttributes({ "service.name": "web-test" })

function fakeMetricExporter() {
  return {
    export: vi.fn(
      (
        _metrics: unknown,
        cb: (result: { code: number }) => void,
      ) => cb({ code: 0 }),
    ),
    shutdown: vi.fn(async () => undefined),
    forceFlush: vi.fn(async () => undefined),
  }
}

function fakeSpanExporter() {
  return {
    export: vi.fn(
      (_spans: unknown, cb: (result: { code: number }) => void) => cb({ code: 0 }),
    ),
    shutdown: vi.fn(async () => undefined),
    forceFlush: vi.fn(async () => undefined),
  }
}

describe("MetricsAdapter lifecycle", () => {
  let adapter: MetricsAdapter
  afterEach(async () => {
    await adapter?.shutdown()
  })

  it("guards before start, double-start throws, shutdown nulls and is idempotent", async () => {
    adapter = new MetricsAdapter(fakeMetricExporter() as never)
    expect(adapter.getProvider()).toBeNull()
    expect(() => adapter.getMeter()).toThrow("metrics adapter not started")

    adapter.start(resource)
    expect(adapter.getProvider()).not.toBeNull()
    expect(adapter.getMeter()).toBeDefined()
    expect(() => adapter.start(resource)).toThrow("already started")

    await adapter.shutdown()
    expect(adapter.getProvider()).toBeNull()
    expect(() => adapter.getMeter()).toThrow("metrics adapter not started")
    await expect(adapter.shutdown()).resolves.toBeUndefined()
  })

  it("shutdown before start is a no-op", async () => {
    adapter = new MetricsAdapter(fakeMetricExporter() as never)
    await expect(adapter.shutdown()).resolves.toBeUndefined()
    expect(adapter.getProvider()).toBeNull()
  })
})

describe("TracesAdapter lifecycle", () => {
  let adapter: TracesAdapter
  afterEach(async () => {
    await adapter?.shutdown()
  })

  it("guards before start, double-start throws, shutdown nulls and is idempotent", async () => {
    adapter = new TracesAdapter(fakeSpanExporter() as never)
    expect(adapter.getProvider()).toBeNull()
    expect(() => adapter.getTracer()).toThrow("traces adapter not started")

    adapter.start(resource, 1)
    expect(adapter.getProvider()).not.toBeNull()
    const span = adapter.getTracer().startSpan("test-span")
    expect(span).toBeDefined()
    span.end()
    expect(() => adapter.start(resource, 1)).toThrow("already started")

    await adapter.shutdown()
    expect(adapter.getProvider()).toBeNull()
    expect(() => adapter.getTracer()).toThrow("traces adapter not started")
    await expect(adapter.shutdown()).resolves.toBeUndefined()
  })

  it("shutdown before start is a no-op", async () => {
    adapter = new TracesAdapter(fakeSpanExporter() as never)
    await expect(adapter.shutdown()).resolves.toBeUndefined()
    expect(adapter.getProvider()).toBeNull()
  })
})
