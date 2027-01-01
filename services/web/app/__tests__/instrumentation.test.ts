// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  bootObservability: vi.fn(async () => undefined),
  errorLog: vi.fn(),
  getLoggerCalls: [] as unknown[][],
  env: {
    observability: {
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
      serviceName: "web-svc",
      serviceVersion: "4.5.6",
      traceSampleRatio: 0.75,
      logLevel: "debug",
    },
    envType: "prod",
  },
}))

vi.mock("@/lib/observability/observability", () => ({
  bootObservability: h.bootObservability,
}))

vi.mock("@/lib/config/env", () => ({ env: h.env }))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: (...args: unknown[]) => {
    h.getLoggerCalls.push(args)
    return { error: h.errorLog }
  },
}))

import { onRequestError, register } from "@/instrumentation"

const originalRuntime = process.env.NEXT_RUNTIME

beforeEach(() => {
  h.bootObservability.mockClear()
  h.errorLog.mockClear()
  h.getLoggerCalls = []
})

afterEach(() => {
  if (originalRuntime === undefined) delete process.env.NEXT_RUNTIME
  else process.env.NEXT_RUNTIME = originalRuntime
})

describe("register()", () => {
  it("no-ops off the nodejs runtime without importing observability", async () => {
    process.env.NEXT_RUNTIME = "edge"
    await register()
    expect(h.bootObservability).not.toHaveBeenCalled()
  })

  it("no-ops when NEXT_RUNTIME is unset as well (only nodejs proceeds)", async () => {
    delete process.env.NEXT_RUNTIME
    await register()
    expect(h.bootObservability).not.toHaveBeenCalled()
  })

  it("on nodejs boots observability with mapped env fields", async () => {
    process.env.NEXT_RUNTIME = "nodejs"
    await register()
    expect(h.bootObservability).toHaveBeenCalledWith({
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
      serviceName: "web-svc",
      serviceVersion: "4.5.6",
      environmentType: "prod",
      traceSampleRatio: 0.75,
      logLevel: "debug",
    })
  })
})

describe("onRequestError", () => {
  const request = { path: "/api/chat?secret=1&debug=2", method: "POST" }
  const context = {
    routePath: "/api/chat",
    routeType: "route",
    routerKind: "app",
  }

  it("returns early on the edge runtime without logging", async () => {
    process.env.NEXT_RUNTIME = "edge"
    await onRequestError(new Error("boom"), request as never, context as never)
    expect(h.errorLog).not.toHaveBeenCalled()
    expect(h.getLoggerCalls).toHaveLength(0)
  })

  it("logs with query stripped from path and digest extracted", async () => {
    process.env.NEXT_RUNTIME = "nodejs"
    const err = Object.assign(new Error("kaboom"), { digest: "NEXT_NOT_FOUND" })
    await onRequestError(err, request as never, context as never)
    expect(h.getLoggerCalls).toEqual([[{ module: "server" }]])
    expect(h.errorLog).toHaveBeenCalledWith(
      {
        err,
        digest: "NEXT_NOT_FOUND",
        path: "/api/chat",
        method: "POST",
        routePath: "/api/chat",
        routeType: "route",
        routerKind: "app",
      },
      "unhandled server error",
    )
  })

  it("digest is undefined when the error has none", async () => {
    process.env.NEXT_RUNTIME = "nodejs"
    const err = new Error("plain")
    await onRequestError(err, request as never, context as never)
    expect(h.errorLog).toHaveBeenCalledWith(
      expect.objectContaining({ digest: undefined, path: "/api/chat" }),
      "unhandled server error",
    )
  })

  it("non-object errors log with undefined digest", async () => {
    process.env.NEXT_RUNTIME = "nodejs"
    await onRequestError("string-error" as never, request as never, context as never)
    expect(h.errorLog).toHaveBeenCalledWith(
      expect.objectContaining({ err: "string-error", digest: undefined }),
      "unhandled server error",
    )
  })

  it("numeric digest is stringified", async () => {
    process.env.NEXT_RUNTIME = "nodejs"
    const err = { digest: 42 }
    await onRequestError(err as never, request as never, context as never)
    expect(h.errorLog).toHaveBeenCalledWith(
      expect.objectContaining({ digest: "42" }),
      "unhandled server error",
    )
  })
})
