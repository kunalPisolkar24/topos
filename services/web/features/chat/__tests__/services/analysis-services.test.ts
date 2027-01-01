import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import {
  ANALYSIS_UNAVAILABLE_MESSAGE,
  DOCUMENT_UNAVAILABLE_MESSAGE,
} from "@/features/chat/services/analysis/errors"
import { extractDocument } from "@/features/chat/services/analysis/extract-document"
import { streamAnalysis } from "@/features/chat/services/analysis/stream-analysis"
import { jsonResponse, streamResponse } from "@/__tests__/support/test-utils"

const fetchMock = vi.fn()
const controller = new AbortController()
const submission = {
  text: "hello world",
  model: "spark" as const,
  chatId: "c1",
  userMessageId: "u1",
  assistantMessageId: "a1",
}

async function collect(gen: AsyncGenerator<unknown>): Promise<unknown[]> {
  const events: unknown[] = []
  for await (const event of gen) events.push(event)
  return events
}

describe("extractDocument", () => {
  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock)
    fetchMock.mockReset()
  })

  afterEach(() => vi.unstubAllGlobals())

  const file = () => new File(["hello"], "doc.pdf", { type: "application/pdf" })

  it("posts the file as form data and returns text/truncated", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ text: "extracted", truncated: true }))
    await expect(extractDocument(file())).resolves.toEqual({ text: "extracted", truncated: true })
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(init.method).toBe("POST")
    expect(init.body).toBeInstanceOf(FormData)
    expect((init.body as FormData).get("file")).toBeInstanceOf(File)
  })

  it("truncated is true only for boolean true", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ text: "x", truncated: "yes" }))
    await expect(extractDocument(file())).resolves.toEqual({ text: "x", truncated: false })
    fetchMock.mockResolvedValue(jsonResponse({ text: "x" }))
    await expect(extractDocument(file())).resolves.toEqual({ text: "x", truncated: false })
  })

  it("maps network failure to the unavailable message", async () => {
    fetchMock.mockRejectedValue(new Error("down"))
    await expect(extractDocument(file())).rejects.toThrow(DOCUMENT_UNAVAILABLE_MESSAGE)
  })

  it("prefers a server error string, else the status mapping, else unavailable", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ error: "custom boom" }, { status: 400 }))
    await expect(extractDocument(file())).rejects.toThrow("custom boom")

    for (const [status, message] of [
      [413, "The document is too large."],
      [500, DOCUMENT_UNAVAILABLE_MESSAGE],
    ] as const) {
      fetchMock.mockResolvedValue(jsonResponse({ error: 42 }, { status }))
      await expect(extractDocument(file())).rejects.toThrow(message)
    }

    fetchMock.mockResolvedValue(new Response("garbage", { status: 422 }))
    await expect(extractDocument(file())).rejects.toThrow("The document is corrupt or unreadable.")
  })

  it.each([
    jsonResponse(null),
    jsonResponse({}),
    jsonResponse({ text: 42 }),
    jsonResponse("plain"),
  ])("rejects malformed success payloads", async (response) => {
    fetchMock.mockResolvedValue(response)
    await expect(extractDocument(file())).rejects.toThrow(DOCUMENT_UNAVAILABLE_MESSAGE)
  })
})

describe("streamAnalysis", () => {
  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock)
    fetchMock.mockReset()
  })

  afterEach(() => vi.unstubAllGlobals())

  it("posts the submission and yields events split across chunks, incl. the trailing buffer", async () => {
    fetchMock.mockResolvedValue(
      streamResponse([
        '{"type":"started","totalChars":10,"totalChunks":2}\n{"type":"prog',
        'ress","processedChunks":1,"totalChunks":2}\n\nnot-json\n{"type":"accepted","chatId":"c1","userMessageId":"u1"}',
        '\n{"type":"final","result":{"model":"spark"}}',
      ]),
    )
    const events = await collect(streamAnalysis(submission, controller.signal))
    expect(events.map((e) => (e as { type: string }).type)).toEqual(["started", "progress", "accepted", "final"])

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe("/api/chat/analyze/stream")
    expect(init.method).toBe("POST")
    expect(init.signal).toBe(controller.signal)
    expect(JSON.parse(init.body as string)).toEqual({
      text: "hello world",
      model: "spark",
      chatId: "c1",
      userMessageId: "u1",
      assistantMessageId: "a1",
    })
  })

  it("rethrows aborts untouched, maps other fetch failures to unavailable", async () => {
    const abortError = new DOMException("aborted", "AbortError")
    fetchMock.mockRejectedValue(abortError)
    const aborted = new AbortController()
    aborted.abort()
    await expect(collect(streamAnalysis(submission, aborted.signal))).rejects.toBe(abortError)

    fetchMock.mockRejectedValue(new Error("down"))
    await expect(collect(streamAnalysis(submission, controller.signal))).rejects.toThrow(
      ANALYSIS_UNAVAILABLE_MESSAGE,
    )
  })

  it("surfaces server error strings and falls back for other failure bodies", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ error: "quota exceeded" }, { status: 429 }))
    await expect(collect(streamAnalysis(submission, controller.signal))).rejects.toThrow("quota exceeded")

    fetchMock.mockResolvedValue(jsonResponse({ error: 7 }, { status: 500 }))
    await expect(collect(streamAnalysis(submission, controller.signal))).rejects.toThrow(
      ANALYSIS_UNAVAILABLE_MESSAGE,
    )

    fetchMock.mockResolvedValue(new Response("junk", { status: 502 }))
    await expect(collect(streamAnalysis(submission, controller.signal))).rejects.toThrow(
      ANALYSIS_UNAVAILABLE_MESSAGE,
    )
  })

  it("rejects a body-less OK response", async () => {
    fetchMock.mockResolvedValue(new Response(null, { status: 200 }))
    await expect(collect(streamAnalysis(submission, controller.signal))).rejects.toThrow(
      ANALYSIS_UNAVAILABLE_MESSAGE,
    )
  })

  it("ignores a malformed trailing buffer", async () => {
    fetchMock.mockResolvedValue(streamResponse(['{"type":"started","totalChars":1,"totalChunks":1}\n{"type":"bogus"}']))
    const events = await collect(streamAnalysis(submission, controller.signal))
    expect(events).toHaveLength(1)
  })
})
