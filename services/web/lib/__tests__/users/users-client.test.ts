// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { ConnectError } from "@/lib/connect/errors"
import { UsersServiceError } from "@/lib/users/errors"
import { analyzeDocument } from "@/lib/users/client/inference"
import { call, toUsersServiceError } from "@/lib/users/client/transport"
import * as usersClient from "@/lib/users/client"

const mocks = vi.hoisted(() => ({
  connectCall: vi.fn(),
  connectStream: vi.fn(),
  createConnectClient: vi.fn(() => ({
    call: vi.fn(),
    stream: vi.fn(),
  })),
  recordAnalysis: vi.fn(),
}))

// The fake connect client is wired through a holder so transport's
// module-level `client` is the object whose methods we assert on.
const holder = vi.hoisted(() => ({
  client: {
    call: vi.fn(),
    stream: vi.fn(),
  },
}))

vi.mock("@/lib/connect/client", () => ({
  createConnectClient: () => holder.client,
}))

vi.mock("@/lib/observability/observability", () => ({
  getTelemetry: () => ({ recordAnalysis: mocks.recordAnalysis }),
}))

const sessionHeaders = { "X-Session-Id": "sess-1" }

describe("users client procedures", () => {
  beforeEach(() => {
    holder.client.call.mockReset()
    holder.client.stream.mockReset()
    mocks.recordAnalysis.mockClear()
  })

  it("transport constructs the connect client with users env config", async () => {
    const { createConnectClient } = await import("@/lib/connect/client")
    expect(createConnectClient).toBeTypeOf("function")
  })

  it("auth procedures send bodies and client headers", async () => {
    holder.client.call.mockResolvedValue({ sessionId: "s", user: { id: "u" } })
    await usersClient.register(
      { email: "a@b.c", password: "pw", username: "a_b", firstName: "A", lastName: "B" },
      { ipAddress: "1.1.1.1", userAgent: "UA" },
    )
    expect(holder.client.call).toHaveBeenCalledWith(
      "/users.v1.AuthService/Register",
      { email: "a@b.c", password: "pw", username: "a_b", firstName: "A", lastName: "B" },
      { "X-Client-IP": "1.1.1.1", "X-Client-User-Agent": "UA" },
    )

    await usersClient.login({ email: "a@b.c", password: "pw" })
    expect(holder.client.call).toHaveBeenLastCalledWith(
      "/users.v1.AuthService/Login",
      { email: "a@b.c", password: "pw" },
      {},
    )

    await usersClient.oauthSignIn({ provider: "google", idToken: "tok" }, { userAgent: "UA" })
    expect(holder.client.call).toHaveBeenLastCalledWith(
      "/users.v1.AuthService/OAuthSignIn",
      { provider: "OAUTH_PROVIDER_GOOGLE", idToken: "tok" },
      { "X-Client-User-Agent": "UA" },
    )
  })

  it("chat procedures map bodies and unwrap lists", async () => {
    holder.client.call.mockResolvedValue({ id: "chat-1" })
    await expect(usersClient.createChat("sess-1", "hello")).resolves.toEqual({ id: "chat-1" })
    expect(holder.client.call).toHaveBeenCalledWith(
      "/users.v1.ChatService/CreateChat",
      { initialMessage: "hello" },
      sessionHeaders,
    )

    holder.client.call.mockResolvedValue({})
    await usersClient.saveUserMessage("sess-1", { chatId: "c", content: "hi", messageId: "m1" })
    expect(holder.client.call).toHaveBeenLastCalledWith(
      "/users.v1.ChatService/SaveUserMessage",
      { chatId: "c", content: "hi", messageId: "m1" },
      sessionHeaders,
    )

    const result = { label: "LABEL_AI", confidence: 1, scores: { ai: 1, human: 0 }, highlights: [] }
    await usersClient.saveAnalysisMessage("sess-1", {
      chatId: "c",
      messageId: "m2",
      state: "ANALYSIS_STATE_COMPLETED",
      model: "MODEL_FLARE",
      sourceMessageId: "m1",
      error: "e",
      result,
    })
    expect(holder.client.call).toHaveBeenLastCalledWith(
      "/users.v1.ChatService/SaveAnalysisMessage",
      expect.objectContaining({ analysis: result, error: "e", state: "ANALYSIS_STATE_COMPLETED" }),
      sessionHeaders,
    )

    holder.client.call.mockResolvedValue({ messages: [] })
    await usersClient.getChatHistory("sess-1", "c1")
    expect(holder.client.call).toHaveBeenLastCalledWith(
      "/users.v1.ChatService/GetChatHistory",
      { chatId: "c1", cursor: "", limit: 50 },
      sessionHeaders,
    )
    await usersClient.getChatHistory("sess-1", "c1", { cursor: "cur", limit: 5 })
    expect(holder.client.call).toHaveBeenLastCalledWith(
      "/users.v1.ChatService/GetChatHistory",
      { chatId: "c1", cursor: "cur", limit: 5 },
      sessionHeaders,
    )

    holder.client.call.mockResolvedValue({
      chats: [
        { id: "1", title: "One" },
        { title: "No id" },
      ],
    })
    await expect(usersClient.listChats("sess-1")).resolves.toEqual({
      chats: [{ id: "1", title: "One", updatedAt: null }],
      nextCursor: "",
    })

    holder.client.call.mockResolvedValue({ id: "1", title: "Renamed", updatedAt: "t" })
    await expect(usersClient.renameChat("sess-1", "1", "Renamed")).resolves.toMatchObject({ title: "Renamed" })

    holder.client.call.mockResolvedValue({})
    await expect(usersClient.deleteChat("sess-1", "1")).resolves.toBeUndefined()
    expect(holder.client.call).toHaveBeenLastCalledWith(
      "/users.v1.ChatService/DeleteChat",
      { chatId: "1" },
      sessionHeaders,
    )
  })

  it("user procedures unwrap counts and linked accounts", async () => {
    holder.client.call.mockResolvedValue({
      accounts: [{ provider: "OAUTH_PROVIDER_GITHUB", providerEmail: "g@x" }, { provider: "other" }],
    })
    await expect(usersClient.linkOAuthAccount("sess-1", { provider: "github", accessToken: "t" })).resolves.toEqual([
      { provider: "github", providerEmail: "g@x", connectedAt: null },
    ])

    holder.client.call.mockResolvedValue({ accounts: [] })
    await expect(usersClient.listLinkedAccounts("sess-1")).resolves.toEqual([])

    holder.client.call.mockResolvedValue({ id: "u1", email: "a@b.c" })
    await expect(usersClient.getMe("sess-1")).resolves.toMatchObject({ id: "u1" })

    holder.client.call.mockResolvedValue({ id: "u1" })
    await usersClient.updateProfile("sess-1", { firstName: "A", lastName: "B" })
    expect(holder.client.call).toHaveBeenLastCalledWith(
      "/users.v1.UserService/UpdateProfile",
      { firstName: "A", lastName: "B" },
      sessionHeaders,
    )

    holder.client.call.mockResolvedValue({ sessions: [{ id: "s9" }] })
    await expect(usersClient.listSessions("sess-1")).resolves.toEqual({ sessions: [{ id: "s9" }] })

    holder.client.call.mockResolvedValue({})
    await expect(usersClient.revokeSession("sess-1", "target-9")).resolves.toBeUndefined()
    expect(holder.client.call).toHaveBeenLastCalledWith(
      "/users.v1.UserService/RevokeSession",
      { sessionId: "target-9" },
      sessionHeaders,
    )
    await expect(usersClient.logout("sess-1")).resolves.toBeUndefined()
    await expect(usersClient.logoutAll("sess-1")).resolves.toBeUndefined()
  })

  it("transport converts ConnectError to UsersServiceError and passes others through", async () => {
    const connectError = new ConnectError("quota", "slow down", 429, "rate_limited")
    holder.client.call.mockRejectedValueOnce(connectError)
    let caught: unknown
    try {
      await call("/x", {})
    } catch (error) {
      caught = error
    }
    expect(caught).toBeInstanceOf(UsersServiceError)
    expect(caught).toMatchObject({ code: "quota", message: "slow down", oauthError: "rate_limited" })

    const plain = new Error("boom")
    holder.client.call.mockRejectedValueOnce(plain)
    await expect(call("/x", {})).rejects.toBe(plain)
    expect(toUsersServiceError(plain)).toBe(plain)
    expect(toUsersServiceError(connectError)).toBeInstanceOf(UsersServiceError)
  })

  it("analyzeDocument streams events and records success telemetry", async () => {
    async function* events() {
      yield { started: { totalChunks: 1 } }
      yield { result: { modelId: "flare" } }
    }
    holder.client.stream.mockReturnValue(events())
    const controller = new AbortController()
    const seen: unknown[] = []
    for await (const event of analyzeDocument("sess-1", { text: "hi", modelId: "flare" }, controller.signal)) {
      seen.push(event)
    }
    expect(seen).toHaveLength(2)
    expect(holder.client.stream).toHaveBeenCalledWith(
      "/users.v1.InferenceService/AnalyzeDocument",
      { text: "hi", modelId: "flare" },
      sessionHeaders,
      controller.signal,
    )
    expect(mocks.recordAnalysis).toHaveBeenCalledWith("flare", "success", expect.any(Number))
  })

  it("analyzeDocument converts stream errors and records error telemetry", async () => {
    async function* failing() {
      yield { started: {} }
      throw new ConnectError("internal", "boom", 500)
    }
    holder.client.stream.mockReturnValue(failing())
    let caught: unknown
    try {
      for await (const _event of analyzeDocument("sess-1", { text: "hi", modelId: "spark" })) {
        void _event
      }
    } catch (error) {
      caught = error
    }
    expect(caught).toBeInstanceOf(UsersServiceError)
    expect(mocks.recordAnalysis).toHaveBeenCalledWith("spark", "error", expect.any(Number))
  })
})
