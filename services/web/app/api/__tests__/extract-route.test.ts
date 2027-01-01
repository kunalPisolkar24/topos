// @vitest-environment node
import { NextRequest } from "next/server"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { POST } from "@/app/api/chat/extract/route"
import { jsonResponse } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => {
  const spanEnd = vi.fn()
  return {
    spanEnd,
    getToken: vi.fn(async () => ({ sessionId: "sess-1" })),
    logError: vi.fn(),
    logWarn: vi.fn(),
    startDownstreamSpan: vi.fn(() => ({ end: spanEnd })),
    recordDownstreamCall: vi.fn(),
  }
})

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/config/env", () => ({
  env: {
    auth: { secret: "test-auth-secret" },
    documentParser: { url: "http://parser.local", apiKey: "parser-key" },
  },
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: mocks.logError, warn: mocks.logWarn, debug: vi.fn(), info: vi.fn() }),
}))

vi.mock("@/lib/observability/observability", () => ({
  getTelemetry: () => ({
    startDownstreamSpan: mocks.startDownstreamSpan,
    recordDownstreamCall: mocks.recordDownstreamCall,
  }),
}))

const fetchMock = vi.fn()

function requestWith(formData: FormData): NextRequest {
  return new NextRequest(new URL("http://localhost/api/chat/extract"), {
    method: "POST",
    body: formData,
  })
}

function fileFormData(): FormData {
  const formData = new FormData()
  formData.append("file", new File(["hello"], "doc.txt", { type: "text/plain" }))
  return formData
}

describe("POST /api/chat/extract", () => {
  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock)
    fetchMock.mockReset()
    mocks.logError.mockClear()
    mocks.logWarn.mockClear()
    mocks.recordDownstreamCall.mockClear()
    mocks.spanEnd.mockClear()
    mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
  })

  afterEach(() => vi.unstubAllGlobals())

  it("requires an uploaded file", async () => {
    const res = await POST(requestWith(new FormData()))
    expect(res.status).toBe(400)
    await expect(res.json()).resolves.toEqual({ error: "A document file is required." })
    expect(fetchMock).not.toHaveBeenCalled()

    const textForm = new FormData()
    textForm.append("file", "not-a-file")
    const res2 = await POST(requestWith(textForm))
    expect(res2.status).toBe(400)
  })

  it("proxies the file upstream and returns text/truncated with success telemetry", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ text: "extracted", truncated: true }))
    const res = await POST(requestWith(fileFormData()))
    expect(res.status).toBe(200)
    await expect(res.json()).resolves.toEqual({ text: "extracted", truncated: true })

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe("http://parser.local/api/v1/extract")
    expect(init.headers).toMatchObject({ "x-api-key": "parser-key" })
    expect((init.body as FormData).get("file")).toBeInstanceOf(File)
    expect(mocks.recordDownstreamCall).toHaveBeenCalledWith(
      "document-parser",
      "/api/v1/extract",
      "success",
      expect.any(Number),
    )
    expect(mocks.spanEnd).toHaveBeenCalledWith("success")
  })

  it("defaults text to empty and truncated to false", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ truncated: "yes" }))
    const res = await POST(requestWith(fileFormData()))
    await expect(res.json()).resolves.toEqual({ text: "", truncated: false })
  })

  it("passes through upstream errors with their detail and status", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ detail: "corrupt document" }, { status: 422 }))
    const res = await POST(requestWith(fileFormData()))
    expect(res.status).toBe(422)
    await expect(res.json()).resolves.toEqual({ error: "corrupt document" })
    expect(mocks.logWarn).toHaveBeenCalled()
    expect(mocks.spanEnd).toHaveBeenCalledWith("error")
  })

  it("falls back to the unavailable message for detail-less/non-JSON upstream errors", async () => {
    fetchMock.mockResolvedValue(jsonResponse({}, { status: 500 }))
    const res = await POST(requestWith(fileFormData()))
    expect(res.status).toBe(500)
    await expect(res.json()).resolves.toEqual({
      error: "Document parsing is temporarily unavailable. Please try again later.",
    })

    fetchMock.mockResolvedValue(new Response("garbage", { status: 503 }))
    const res2 = await POST(requestWith(fileFormData()))
    expect(res2.status).toBe(503)
  })

  it("returns 502 on network failure with error telemetry", async () => {
    fetchMock.mockRejectedValueOnce(new Error("down"))
    const res = await POST(requestWith(fileFormData()))
    expect(res.status).toBe(502)
    await expect(res.json()).resolves.toEqual({
      error: "Document parsing is temporarily unavailable. Please try again later.",
    })
    expect(mocks.recordDownstreamCall).toHaveBeenCalledWith(
      "document-parser",
      "/api/v1/extract",
      "error",
      expect.any(Number),
    )
    expect(mocks.logError).toHaveBeenCalled()
  })
})
