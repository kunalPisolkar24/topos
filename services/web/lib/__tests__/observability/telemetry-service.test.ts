// @vitest-environment node
import { SpanStatusCode } from "@opentelemetry/api"
import { describe, expect, it, vi } from "vitest"

import { TelemetryService } from "@/lib/observability/otel/service"

function makeService() {
  const instruments = new Map<string, { add?: ReturnType<typeof vi.fn>; record?: ReturnType<typeof vi.fn> }>()
  const createCounter = vi.fn((name: string) => {
    const inst = { add: vi.fn() }
    instruments.set(name, inst)
    return inst
  })
  const createHistogram = vi.fn((name: string) => {
    const inst = { record: vi.fn() }
    instruments.set(name, inst)
    return inst
  })
  const fakeSpan = { setAttribute: vi.fn(), setStatus: vi.fn(), end: vi.fn() }
  const tracer = { startSpan: vi.fn(() => fakeSpan) }
  const traces = { getTracer: () => tracer, shutdown: vi.fn(async () => undefined) }
  const metrics = {
    getMeter: () => ({ createCounter, createHistogram }),
    shutdown: vi.fn(async () => undefined),
  }
  const logs = { shutdown: vi.fn(async () => undefined) }
  const service = new TelemetryService(
    traces as never,
    metrics as never,
    logs as never,
  )
  return { service, createCounter, createHistogram, instruments, tracer, fakeSpan, traces, metrics, logs }
}

describe("TelemetryService construction", () => {
  it("creates counters and histograms with frozen names and second units", () => {
    const { createCounter, createHistogram } = makeService()
    expect(createCounter.mock.calls.map((c) => c[0])).toEqual([
      "users_service_calls_total",
      "document_parser_calls_total",
      "auth_failures_total",
    ])
    expect(createHistogram.mock.calls).toEqual([
      ["users_service_call_duration_seconds", { unit: "s" }],
      ["document_parser_duration_seconds", { unit: "s" }],
      ["analysis_duration_seconds", { unit: "s" }],
    ])
  })
})

describe("recordDownstreamCall", () => {
  it("routes users calls with procedure+status attributes and ms to s", () => {
    const { service, instruments } = makeService()
    service.recordDownstreamCall("users", "GetSession", "success", 250)
    expect(instruments.get("users_service_calls_total")?.add).toHaveBeenCalledWith(1, {
      procedure: "GetSession",
      status: "success",
    })
    expect(instruments.get("users_service_call_duration_seconds")?.record).toHaveBeenCalledWith(0.25, {
      procedure: "GetSession",
      status: "success",
    })
    expect(instruments.get("document_parser_calls_total")?.add).not.toHaveBeenCalled()
  })

  it("routes document-parser calls with status only", () => {
    const { service, instruments } = makeService()
    service.recordDownstreamCall("document-parser", "ignored", "error", 2000)
    expect(instruments.get("document_parser_calls_total")?.add).toHaveBeenCalledWith(1, {
      status: "error",
    })
    expect(instruments.get("document_parser_duration_seconds")?.record).toHaveBeenCalledWith(2, {
      status: "error",
    })
    expect(instruments.get("users_service_calls_total")?.add).not.toHaveBeenCalled()
  })
})

describe("recordAuthFailure / recordAnalysis", () => {
  it("records auth failure with reason attribute", () => {
    const { service, instruments } = makeService()
    service.recordAuthFailure("invalid_credentials")
    expect(instruments.get("auth_failures_total")?.add).toHaveBeenCalledWith(1, {
      reason: "invalid_credentials",
    })
  })

  it("records analysis duration in seconds with model+status", () => {
    const { service, instruments } = makeService()
    service.recordAnalysis("gpt-x", "success", 1500)
    expect(instruments.get("analysis_duration_seconds")?.record).toHaveBeenCalledWith(1.5, {
      model: "gpt-x",
      status: "success",
    })
  })
})

describe("startDownstreamSpan", () => {
  it("passes name+attributes to tracer and maps success to OK", () => {
    const { service, tracer, fakeSpan } = makeService()
    const handle = service.startDownstreamSpan("users.GetSession", { a: "b" })
    expect(tracer.startSpan).toHaveBeenCalledWith("users.GetSession", { attributes: { a: "b" } })
    handle.end("success")
    expect(fakeSpan.setAttribute).toHaveBeenCalledWith("status", "success")
    expect(fakeSpan.setStatus).toHaveBeenCalledWith({ code: SpanStatusCode.OK })
    expect(fakeSpan.end).toHaveBeenCalledTimes(1)
  })

  it("maps error to ERROR", () => {
    const { service, fakeSpan } = makeService()
    service.startDownstreamSpan("x", {}).end("error")
    expect(fakeSpan.setStatus).toHaveBeenCalledWith({ code: SpanStatusCode.ERROR })
    expect(fakeSpan.end).toHaveBeenCalledTimes(1)
  })

  it("still ends the span when setAttribute throws", () => {
    const { service, fakeSpan } = makeService()
    fakeSpan.setAttribute.mockImplementation(() => {
      throw new Error("boom")
    })
    const handle = service.startDownstreamSpan("x", {})
    expect(() => handle.end("success")).toThrow("boom")
    expect(fakeSpan.end).toHaveBeenCalledTimes(1)
  })
})

describe("shutdown", () => {
  it("drains all three adapters with no errors", async () => {
    const { service, traces, metrics, logs } = makeService()
    await expect(service.shutdown()).resolves.toBeUndefined()
    expect(traces.shutdown).toHaveBeenCalledTimes(1)
    expect(metrics.shutdown).toHaveBeenCalledTimes(1)
    expect(logs.shutdown).toHaveBeenCalledTimes(1)
  })

  it("rethrows a single drain error as-is and still drains the rest", async () => {
    const { service, metrics, logs } = makeService()
    const failure = new Error("metrics down")
    metrics.shutdown.mockRejectedValue(failure)
    await expect(service.shutdown()).rejects.toBe(failure)
    expect(logs.shutdown).toHaveBeenCalledTimes(1)
  })

  it("aggregates multiple drain errors", async () => {
    const { service, traces, metrics } = makeService()
    const e1 = new Error("traces down")
    const e2 = new Error("metrics down")
    traces.shutdown.mockRejectedValue(e1)
    metrics.shutdown.mockRejectedValue(e2)
    const caught = await service.shutdown().catch((e: unknown) => e)
    expect(caught).toBeInstanceOf(AggregateError)
    expect((caught as AggregateError).errors).toEqual([e1, e2])
    expect((caught as AggregateError).message).toBe("observability drain failed")
  })
})
