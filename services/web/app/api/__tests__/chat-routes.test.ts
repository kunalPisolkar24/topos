// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { DELETE, GET as getChat, PATCH } from "@/app/api/chat/[chatId]/route"
import { GET as listChatsRoute } from "@/app/api/chat/route"
import { deleteChat, getChatHistory, listChats, renameChat } from "@/lib/users/client"
import { UsersServiceError } from "@/lib/users/errors"
import { makeRequest } from "@/__tests__/support/api-request"

const mocks = vi.hoisted(() => ({
  getToken: vi.fn(async (): Promise<{ sessionId: string } | null> => ({ sessionId: "sess-1" })),
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/users/client", () => ({
  listChats: vi.fn(),
  getChatHistory: vi.fn(),
  renameChat: vi.fn(),
  deleteChat: vi.fn(),
  createChat: vi.fn(),
  saveUserMessage: vi.fn(),
  saveAnalysisMessage: vi.fn(),
  analyzeDocument: vi.fn(),
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: vi.fn(), warn: vi.fn(), debug: vi.fn(), info: vi.fn() }),
}))

const params = (chatId: string) => ({ params: Promise.resolve({ chatId }) })

beforeEach(() => {
  vi.mocked(listChats).mockReset()
  vi.mocked(getChatHistory).mockReset()
  vi.mocked(renameChat).mockReset()
  vi.mocked(deleteChat).mockReset()
  mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
})

describe("GET /api/chat", () => {
  it.each([
    ["http://localhost/api/chat", "", undefined],
    ["http://localhost/api/chat?cursor=abc", "abc", undefined],
    ["http://localhost/api/chat?limit=25", "", 25],
    ["http://localhost/api/chat?limit=500", "", 500],
    ["http://localhost/api/chat?limit=abc", "", undefined],
    ["http://localhost/api/chat?limit=1.5", "", undefined],
  ] as const)("parses %s", async (url, cursor, limit) => {
    vi.mocked(listChats).mockResolvedValue({ chats: [{ id: "1" }], nextCursor: "n" } as never)
    const res = await listChatsRoute(makeRequest(url))
    expect(res.status).toBe(200)
    await expect(res.json()).resolves.toEqual({ chats: [{ id: "1" }], nextCursor: "n" })
    expect(listChats).toHaveBeenCalledWith("sess-1", { cursor, limit })
  })
})

describe("GET /api/chat/[chatId]", () => {
  it("maps, filters and reverses stored messages with clamped limits", async () => {
    vi.mocked(getChatHistory).mockResolvedValue({
      messages: [
        { id: "u1", role: "ROLE_USER", content: "hi" },
        { role: "ROLE_USER", content: "no id is dropped" },
        {
          id: "a1",
          role: "ROLE_ASSISTANT",
          analysis: { state: "ANALYSIS_STATE_COMPLETED", model: "MODEL_FLARE", result: { label: "LABEL_AI", confidence: 0.5 } },
        },
      ],
      nextCursor: "cur-2",
    } as never)
    const res = await getChat(makeRequest("http://localhost/api/chat/c1?cursor=x&limit=9999"), params("c1"))
    expect(res.status).toBe(200)
    const body = await res.json()
    expect(body.nextCursor).toBe("cur-2")
    expect(body.messages.map((m: { id: string }) => m.id)).toEqual(["a1", "u1"])
    expect(body.messages[0].analysis.label).toBe("AI")
    expect(getChatHistory).toHaveBeenCalledWith("sess-1", "c1", { cursor: "x", limit: 200 })
  })

  it.each([
    ["http://localhost/api/chat/c1", 50],
    ["http://localhost/api/chat/c1?limit=0", 50],
    ["http://localhost/api/chat/c1?limit=-3", 50],
    ["http://localhost/api/chat/c1?limit=2.5", 50],
    ["http://localhost/api/chat/c1?limit=abc", 50],
    ["http://localhost/api/chat/c1?limit=7", 7],
  ] as const)("defaults/clamps limit for %s", async (url, limit) => {
    vi.mocked(getChatHistory).mockResolvedValue({ messages: undefined, nextCursor: undefined } as never)
    const res = await getChat(makeRequest(url), params("c1"))
    const body = await res.json()
    expect(body.messages).toEqual([])
    expect(getChatHistory).toHaveBeenCalledWith("sess-1", "c1", { cursor: undefined, limit })
  })

  it("maps not_found to its 404 body and other errors through withAuth", async () => {
    vi.mocked(getChatHistory).mockRejectedValueOnce(new UsersServiceError("not_found", "gone"))
    const res = await getChat(makeRequest("http://localhost/api/chat/c1"), params("c1"))
    expect(res.status).toBe(404)
    await expect(res.json()).resolves.toEqual({ error: "Chat not found." })

    vi.mocked(getChatHistory).mockRejectedValueOnce(new UsersServiceError("internal", "boom"))
    const res2 = await getChat(makeRequest("http://localhost/api/chat/c1"), params("c1"))
    expect(res2.status).toBe(502)
  })
})

describe("PATCH /api/chat/[chatId]", () => {
  it.each([
    ["invalid json", "not-json"],
    ["missing title", {}],
    ["non-string title", { title: 42 }],
    ["blank title", { title: "  " }],
    ["overlong title", { title: "a".repeat(201) }],
  ])("rejects %s with 400 before auth", async (_label, body) => {
    const res = await PATCH(makeRequest("http://localhost/api/chat/c1", { method: "PATCH", body }), params("c1"))
    expect(res.status).toBe(400)
    await expect(res.json()).resolves.toEqual({ error: "invalid_argument" })
    expect(renameChat).not.toHaveBeenCalled()
  })

  it("renames with a trimmed title", async () => {
    vi.mocked(renameChat).mockResolvedValue({ id: "c1", title: "New", updatedAt: null })
    const res = await PATCH(
      makeRequest("http://localhost/api/chat/c1", { method: "PATCH", body: { title: "  New  " } }),
      params("c1"),
    )
    expect(res.status).toBe(200)
    await expect(res.json()).resolves.toEqual({ chat: { id: "c1", title: "New", updatedAt: null } })
    expect(renameChat).toHaveBeenCalledWith("sess-1", "c1", "New")
  })

  it.each([
    ["invalid_argument", 400],
    ["not_found", 404],
  ])("maps %s users errors", async (code, status) => {
    vi.mocked(renameChat).mockRejectedValue(new UsersServiceError(code, "x"))
    const res = await PATCH(
      makeRequest("http://localhost/api/chat/c1", { method: "PATCH", body: { title: "T" } }),
      params("c1"),
    )
    expect(res.status).toBe(status)
    await expect(res.json()).resolves.toEqual({ error: code })
  })

  it("falls through to 502 for unmapped users errors", async () => {
    vi.mocked(renameChat).mockRejectedValue(new UsersServiceError("internal", "boom"))
    const res = await PATCH(
      makeRequest("http://localhost/api/chat/c1", { method: "PATCH", body: { title: "T" } }),
      params("c1"),
    )
    expect(res.status).toBe(502)
  })
})

describe("DELETE /api/chat/[chatId]", () => {
  it("deletes and returns ok; maps action errors", async () => {
    vi.mocked(deleteChat).mockResolvedValue(undefined)
    const res = await DELETE(makeRequest("http://localhost/api/chat/c1", { method: "DELETE" }), params("c1"))
    expect(res.status).toBe(200)
    await expect(res.json()).resolves.toEqual({ ok: true })
    expect(deleteChat).toHaveBeenCalledWith("sess-1", "c1")

    vi.mocked(deleteChat).mockRejectedValueOnce(new UsersServiceError("not_found", "gone"))
    const res2 = await DELETE(makeRequest("http://localhost/api/chat/c1", { method: "DELETE" }), params("c1"))
    expect(res2.status).toBe(404)
  })
})

describe("unauthenticated requests", () => {
  it("short-circuits through withAuth", async () => {
    mocks.getToken.mockResolvedValue(null)
    const res = await listChatsRoute(makeRequest("http://localhost/api/chat"))
    expect(res.status).toBe(401)
    expect(listChats).not.toHaveBeenCalled()
  })
})
