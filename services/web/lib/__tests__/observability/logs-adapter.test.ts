// @vitest-environment node
import { SeverityNumber } from "@opentelemetry/api-logs"
import { resourceFromAttributes } from "@opentelemetry/resources"
import { describe, expect, it, vi } from "vitest"

import { LogsAdapter } from "@/lib/observability/adapters/logs"

const resource = resourceFromAttributes({ "service.name": "web-test" })

type Captured = {
  severityNumber?: number
  severityText?: string
  body?: unknown
  attributes?: Record<string, unknown>
}

function makeAdapter() {
  const captured: Captured[] = []
  const exporter = {
    export: vi.fn((records: Captured[], cb: (r: { code: number }) => void) => {
      captured.push(...records)
      cb({ code: 0 })
    }),
    shutdown: vi.fn(async () => undefined),
    forceFlush: vi.fn(async () => undefined),
  }
  const adapter = new LogsAdapter(exporter as never)
  return { adapter, captured, exporter }
}

function line(obj: Record<string, unknown>) {
  return `${JSON.stringify(obj)}\n`
}

describe("LogsAdapter", () => {
  it("maps pino levels to severities and defaults unknown/missing to INFO", async () => {
    const { adapter, captured } = makeAdapter()
    adapter.start(resource)
    expect(() => adapter.start(resource)).toThrow("already started")
    const stream = adapter.getBridgeStream()
    for (const level of [60, 50, 40, 30, 20, 10]) {
      stream.write(line({ level, time: "t", message: `lvl-${level}`, module: "m" }))
    }
    stream.write(line({ level: 35, message: "unknown-level" }))
    stream.write(line({ message: "no-level" }))
    stream.write(line({ level: 30, message: 42 }))
    await adapter.shutdown()
    await adapter.shutdown()

    const byBody = new Map(captured.map((r) => [String(r.body), r]))
    expect(captured).toHaveLength(9)
    expect(byBody.get("lvl-60")).toMatchObject({
      severityNumber: SeverityNumber.FATAL,
      severityText: "FATAL",
    })
    expect(byBody.get("lvl-50")).toMatchObject({
      severityNumber: SeverityNumber.ERROR,
      severityText: "ERROR",
    })
    expect(byBody.get("lvl-40")).toMatchObject({
      severityNumber: SeverityNumber.WARN,
      severityText: "WARN",
    })
    expect(byBody.get("lvl-30")).toMatchObject({
      severityNumber: SeverityNumber.INFO,
      severityText: "INFO",
    })
    expect(byBody.get("lvl-20")).toMatchObject({
      severityNumber: SeverityNumber.DEBUG,
      severityText: "DEBUG",
    })
    expect(byBody.get("lvl-10")).toMatchObject({
      severityNumber: SeverityNumber.TRACE,
      severityText: "TRACE",
    })
    expect(byBody.get("unknown-level")?.severityText).toBe("INFO")
    expect(byBody.get("no-level")?.severityText).toBe("INFO")
    // non-string message -> empty body (keyed by severity only)
    expect(captured.some((r) => r.body === "")).toBe(true)
  })

  it("flattens attributes: primitives, arrays, one-level nesting, deeper stringified, undefined/null handling", async () => {
    const { adapter, captured } = makeAdapter()
    adapter.start(resource)
    const stream = adapter.getBridgeStream()
    stream.write(
      line({
        level: 30,
        time: "2026-01-01",
        message: "attrs",
        str: "v",
        num: 7,
        bool: true,
        tags: ["a", "b"],
        mixed: [1, { nested: true }],
        nested: { a: 1, b: "two", deep: { x: 1 }, arr: [1, 2], nil: null },
        nilTop: null,
      }),
    )
    await adapter.shutdown()
    expect(captured).toHaveLength(1)
    const attrs = captured[0].attributes ?? {}
    expect(attrs).toMatchObject({
      str: "v",
      num: 7,
      bool: true,
      tags: ["a", "b"],
      "nested.a": 1,
      "nested.b": "two",
      "nested.deep": JSON.stringify({ x: 1 }),
      "nested.arr": JSON.stringify([1, 2]),
      "nested.nil": "null",
      nilTop: "null",
    })
    expect(attrs).not.toHaveProperty("level")
    expect(attrs).not.toHaveProperty("time")
    expect(attrs).not.toHaveProperty("message")
    // heterogeneous array is not primitive-homogeneous: object branch stringifies whole value per subkey? arrays are objects with numeric keys
    expect(attrs["mixed.0"]).toBe(1)
    expect(attrs["mixed.1"]).toBe(JSON.stringify({ nested: true }))
  })

  it("buffers partial lines until newline, skips blank and malformed lines", async () => {
    const { adapter, captured } = makeAdapter()
    adapter.start(resource)
    const stream = adapter.getBridgeStream()
    const full = line({ level: 30, message: "joined-after-split" })
    stream.write(full.slice(0, 10))
    stream.write(full.slice(10))
    stream.write("\n\n")
    stream.write("not-json{\n")
    await adapter.shutdown()
    expect(captured.map((r) => r.body)).toEqual(["joined-after-split"])
  })

  it("emit before start and shutdown before start are safe no-ops", async () => {
    const { adapter, captured } = makeAdapter()
    const stream = adapter.getBridgeStream()
    stream.write(line({ level: 30, message: "too-early" }))
    await expect(adapter.shutdown()).resolves.toBeUndefined()
    expect(captured).toHaveLength(0)
  })
})
