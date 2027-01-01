// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { createConnectClient } from "@/lib/connect/client"
import { ConnectError } from "@/lib/connect/errors"
import { byteStreamResponse, jsonResponse } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => {
  const spanEnd = vi.fn()
  return {
    spanEnd,
    logError: vi.fn(),
    startDownstreamSpan: vi.fn(() => ({ end: spanEnd })),
    recordDownstreamCall: vi.fn(),
    recordAnalysis: vi.fn(),
  }
})

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: mocks.logError, warn: vi.fn(), info: vi.fn(), debug: vi.fn() }),
}))

vi.mock("@/lib/observability/observability", () => ({
  getTelemetry: () => ({
    startDownstreamSpan: mocks.startDownstreamSpan,
    recordDownstreamCall: mocks.recordDownstreamCall,
    recordAnalysis: mocks.recordAnalysis,
  }),
}))

const fetchMock = vi.fn()

function frame(flags: number, value: unknown): Uint8Array {
  const payload = new TextEncoder().encode(JSON.stringify(value))
  const bytes = new Uint8Array(5 + payload.length)
  bytes[0] = flags
  new DataView(bytes.buffer).setUint32(1, payload.length, false)
  bytes.set(payload, 5)
  return bytes
}

function concat(...parts: Uint8Array[]): Uint8Array {
  const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0))
  let offset = 0
  for (const part of parts) {
    out.set(part, offset)
    offset += part.length
  }
  return out
}

async function collect(gen: AsyncGenerator<unknown>): Promise<unknown[]> {
  const values: unknown[] = []
  for await (const value of gen) values.push(value)
  return values
}

describe("connect client call", () => {
  const client = createConnectClient({
    baseUrl: "http://users.local/",
    headers: { "x-api-key": "secret", "X-Extra": "base" },
  })

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock)
    fetchMock.mockReset()
    mocks.logError.mockClear()
    mocks.recordDownstreamCall.mockClear()
    mocks.spanEnd.mockClear()
    mocks.startDownstreamSpan.mockClear()
  })

  afterEach(() => vi.unstubAllGlobals())

  it("posts JSON, trims the trailing slash, merges headers and records success telemetry", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ hello: "world" }))
    await expect(
      client.call("/users.v1.UserService/GetMe", { a: 1 }, { "X-Extra": "override" }),
    ).resolves.toEqual({ hello: "world" })

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe("http://users.local/users.v1.UserService/GetMe")
    expect(init.method).toBe("POST")
    expect(init.body).toBe(JSON.stringify({ a: 1 }))
    expect(init.cache).toBe("no-store")
    expect(init.headers).toMatchObject({
      "Content-Type": "application/json",
      "Connect-Protocol-Version": "1",
      "x-api-key": "secret",
      "X-Extra": "override",
    })
    expect(mocks.startDownstreamSpan).toHaveBeenCalledWith("users /users.v1.UserService/GetMe", {
      procedure: "/users.v1.UserService/GetMe",
      target: "users",
    })
    expect(mocks.recordDownstreamCall).toHaveBeenCalledWith(
      "users",
      "/users.v1.UserService/GetMe",
      "success",
      expect.any(Number),
    )
    expect(mocks.spanEnd).toHaveBeenCalledWith("success")
  })

  it("maps error payloads (with oauth-error header) to ConnectError without logging 4xx", async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(
        { code: "unauthenticated", message: "expired" },
        { status: 401, headers: { "oauth-error": "verification_failed" } },
      ),
    )
    let caught: unknown
    try {
      await client.call("/x", {})
    } catch (error) {
      caught = error
    }
    expect(caught).toMatchObject({
      name: "ConnectError",
      code: "unauthenticated",
      message: "expired",
      status: 401,
      oauthError: "verification_failed",
    })
    expect(mocks.logError).not.toHaveBeenCalled()
    expect(mocks.spanEnd).toHaveBeenCalledWith("error")
  })

  it("defaults code/message for malformed error bodies and logs 5xx", async () => {
    fetchMock.mockResolvedValue(new Response("garbage", { status: 503 }))
    await expect(client.call("/x", {})).rejects.toMatchObject({
      code: "unknown",
      message: "service returned 503",
      status: 503,
    })
    expect(mocks.logError).toHaveBeenCalledWith(
      { procedure: "/x", status: 503, code: "unknown" },
      expect.any(String),
    )
  })

  it("rethrows network failures after logging them", async () => {
    const failure = new TypeError("fetch failed")
    fetchMock.mockRejectedValueOnce(failure)
    let caught: unknown
    try {
      await client.call("/x", {})
    } catch (error) {
      caught = error
    }
    expect(caught).toBe(failure)
    expect(mocks.logError).toHaveBeenCalledWith({ err: failure, procedure: "/x" }, expect.any(String))
  })
})

describe("connect client stream", () => {
  const client = createConnectClient({ baseUrl: "http://users.local" })

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock)
    fetchMock.mockReset()
    mocks.logError.mockClear()
    mocks.recordDownstreamCall.mockClear()
    mocks.spanEnd.mockClear()
  })

  afterEach(() => vi.unstubAllGlobals())

  it("frames requests and yields payloads across arbitrary chunk splits", async () => {
    const first = frame(0, { n: 1 })
    const second = frame(0, { n: 2 })
    const joined = concat(first, second)
    fetchMock.mockResolvedValue(
      byteStreamResponse([joined.subarray(0, 3), joined.subarray(3, 9), joined.subarray(9)]),
    )
    await expect(collect(client.stream("/infer/Analyze", { text: "hi" }))).resolves.toEqual([{ n: 1 }, { n: 2 }])

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect((init.headers as Record<string, string>)["Content-Type"]).toBe("application/connect+json")
    const body = init.body as Uint8Array
    expect(body[0]).toBe(0)
    expect(new DataView(body.buffer, body.byteOffset + 1, 4).getUint32(0, false)).toBe(body.length - 5)
    expect(new TextDecoder().decode(body.subarray(5))).toBe(JSON.stringify({ text: "hi" }))
    expect(mocks.spanEnd).toHaveBeenCalledWith("success")
  })

  it("stops at a clean trailer frame", async () => {
    fetchMock.mockResolvedValue(
      byteStreamResponse([concat(frame(0, { n: 1 }), frame(2, {}), frame(0, { n: 2 }))]),
    )
    await expect(collect(client.stream("/x", {}))).resolves.toEqual([{ n: 1 }])
  })

  it("throws trailer errors with code/message defaults", async () => {
    fetchMock.mockResolvedValue(byteStreamResponse([frame(2, { error: { code: "quota", message: "slow down" } })]))
    await expect(collect(client.stream("/x", {}))).rejects.toMatchObject({
      code: "quota",
      message: "slow down",
    })

    fetchMock.mockResolvedValue(byteStreamResponse([frame(2, { error: {} })]))
    await expect(collect(client.stream("/x", {}))).rejects.toMatchObject({
      code: "unknown",
      message: "stream failed",
    })
    expect(mocks.spanEnd).toHaveBeenCalledWith("error")
  })

  it("maps non-OK responses like call()", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ code: "internal", message: "boom" }, { status: 500 }))
    await expect(collect(client.stream("/x", {}))).rejects.toBeInstanceOf(ConnectError)
  })

  it("rejects a body-less OK response and a stream ending mid-frame", async () => {
    fetchMock.mockResolvedValue(new Response(null, { status: 200 }))
    await expect(collect(client.stream("/x", {}))).rejects.toMatchObject({
      message: "service returned an empty stream",
    })

    const partial = frame(0, { n: 1 }).subarray(0, 7)
    fetchMock.mockResolvedValue(byteStreamResponse([partial]))
    await expect(collect(client.stream("/x", {}))).rejects.toMatchObject({
      message: "stream ended mid-frame",
    })
  })

  it("records error telemetry when the fetch itself fails", async () => {
    fetchMock.mockRejectedValueOnce(new Error("down"))
    await expect(collect(client.stream("/x", {}))).rejects.toThrow("down")
    expect(mocks.recordDownstreamCall).toHaveBeenCalledWith("users", "/x", "error", expect.any(Number))
  })
})
