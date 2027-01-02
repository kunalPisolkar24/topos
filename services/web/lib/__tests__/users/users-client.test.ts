// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { ConnectError } from "@/lib/connect/errors"
import { UsersServiceError } from "@/lib/users/errors"
import { analyzeDocument } from "@/lib/users/client/inference"
import { call, toUsersServiceError } from "@/lib/users/client/transport"
import * as usersClient from "@/lib/users/client"

const mocks = vi.hoisted(() => ({
  recordAnalysis: vi.fn(),
}))

const holder = vi.hoisted(() => ({
  client: {
    call: vi.fn(),
    stream: vi.fn(),
  },
}))

const fetchMock = vi.fn()

vi.mock("@/lib/connect/client", () => ({
  createConnectClient: () => holder.client,
}))

vi.mock("@/lib/observability/observability", () => ({
  getTelemetry: () => ({ recordAnalysis: mocks.recordAnalysis }),
}))

const sessionHeaders = { "X-Session-Id": "sess-1" }
const userWire = {
  id: "u1",
  email: "a@b.c",
  username: "ada",
  firstName: "Ada",
  lastName: "Lovelace",
  avatarUrl: "http://img",
  emailVerified: true,
  createdAt: "t",
}

function gqlOk(data: unknown) {
  return { ok: true, status: 200, json: async () => ({ data }) }
}

function gqlErrors(errors: unknown[]) {
  return { ok: true, status: 200, json: async () => ({ errors }) }
}

function restJson(body: unknown, status = 200) {
  return { ok: status < 300, status, json: async () => body }
}

function lastFetchCall() {
  const [url, init] = fetchMock.mock.calls.at(-1) as [string, RequestInit]
  return { url, init, body: JSON.parse(init.body as string) }
}

beforeEach(() => {
  holder.client.call.mockReset()
  holder.client.stream.mockReset()
  mocks.recordAnalysis.mockClear()
  fetchMock.mockReset()
  vi.stubGlobal("fetch", fetchMock)
})

describe("users GraphQL and REST transport", () => {
  it("register sends a GraphQL mutation with client headers and maps the user", async () => {
    fetchMock.mockResolvedValue(gqlOk({ register: { sessionId: "s", user: userWire } }))
    const result = await usersClient.register(
      { email: "a@b.c", password: "pw", username: "ada", firstName: "Ada", lastName: "Lovelace" },
      { ipAddress: "1.1.1.1", userAgent: "UA" },
    )
    const { url, init, body } = lastFetchCall()
    expect(url).toMatch(/\/graphql$/)
    expect(init.method).toBe("POST")
    expect(init.headers).toMatchObject({
      "x-api-key": expect.any(String),
      "X-Client-IP": "1.1.1.1",
      "X-Client-User-Agent": "UA",
    })
    expect(body.query).toContain("mutation Register")
    expect(body.variables).toEqual({
      input: {
        email: "a@b.c",
        password: "pw",
        username: "ada",
        firstName: "Ada",
        lastName: "Lovelace",
      },
    })
    expect(result).toEqual({
      sessionId: "s",
      user: expect.objectContaining({ id: "u1", username: "ada", image: "http://img" }),
    })
    expect(result.user).not.toHaveProperty("avatarUrl")
  })

  it("login and oauthSignIn send matching variables", async () => {
    fetchMock.mockResolvedValue(gqlOk({ login: { sessionId: "s", user: userWire } }))
    await usersClient.login({ email: "a@b.c", password: "pw" })
    expect(lastFetchCall().body.query).toContain("mutation Login")
    expect(lastFetchCall().body.variables).toEqual({ email: "a@b.c", password: "pw" })

    fetchMock.mockResolvedValue(gqlOk({ oauthSignIn: { sessionId: "s", user: userWire } }))
    await usersClient.oauthSignIn({ provider: "google", idToken: "tok" }, { userAgent: "UA" })
    expect(lastFetchCall().body.query).toContain("mutation OAuthSignIn")
    expect(lastFetchCall().body.variables).toEqual({ provider: "GOOGLE", idToken: "tok" })
    expect(lastFetchCall().init.headers).toMatchObject({ "X-Client-User-Agent": "UA" })
  })

  it("getMe reads the REST profile and maps avatarUrl to image", async () => {
    fetchMock.mockResolvedValue(restJson(userWire))
    const user = await usersClient.getMe("sess-1")
    const [url, init] = fetchMock.mock.calls.at(-1) as [string, RequestInit]
    expect(url).toMatch(/\/api\/v1\/me$/)
    expect(init.headers).toMatchObject({ "x-api-key": expect.any(String), ...sessionHeaders })
    expect(user).toMatchObject({ id: "u1", username: "ada", image: "http://img" })
  })

  it("session and profile procedures send session headers and map results", async () => {
    fetchMock.mockResolvedValue(
      gqlOk({
        linkOAuthAccount: [
          { provider: "GITHUB", providerEmail: "g@x", connectedAt: "t" },
          { provider: "other" },
        ],
      }),
    )
    await expect(
      usersClient.linkOAuthAccount("sess-1", { provider: "github", accessToken: "t" }),
    ).resolves.toEqual([{ provider: "github", providerEmail: "g@x", connectedAt: "t" }])
    expect(lastFetchCall().body.variables).toEqual({ provider: "GITHUB", accessToken: "t" })
    expect(lastFetchCall().init.headers).toMatchObject(sessionHeaders)

    fetchMock.mockResolvedValue(gqlOk({ linkedAccounts: [] }))
    await expect(usersClient.listLinkedAccounts("sess-1")).resolves.toEqual([])

    fetchMock.mockResolvedValue(gqlOk({ updateProfile: userWire }))
    await usersClient.updateProfile("sess-1", { firstName: "A", lastName: "B" })
    expect(lastFetchCall().body.variables).toEqual({ input: { firstName: "A", lastName: "B" } })

    fetchMock.mockResolvedValue(gqlOk({ sessions: [{ id: "s9", current: true }] }))
    await expect(usersClient.listSessions("sess-1")).resolves.toEqual({
      sessions: [{ id: "s9", current: true }],
    })

    fetchMock.mockResolvedValue(gqlOk({ revokeSession: true }))
    await expect(usersClient.revokeSession("sess-1", "target-9")).resolves.toBeUndefined()
    expect(lastFetchCall().body.variables).toEqual({ sessionId: "target-9" })

    fetchMock.mockResolvedValue(gqlOk({ logout: true }))
    await expect(usersClient.logout("sess-1")).resolves.toBeUndefined()
    fetchMock.mockResolvedValue(gqlOk({ logoutAll: true }))
    await expect(usersClient.logoutAll("sess-1")).resolves.toBeUndefined()
  })

  it("normalizes GraphQL and REST error codes into UsersServiceError", async () => {
    fetchMock.mockResolvedValue(
      gqlErrors([{ message: "authentication failed", extensions: { code: "UNAUTHENTICATED" } }]),
    )
    await expect(usersClient.login({ email: "a@b.c", password: "pw" })).rejects.toMatchObject({
      code: "unauthenticated",
      message: "authentication failed",
    })

    fetchMock.mockResolvedValue(
      gqlErrors([
        {
          message: "already exists",
          extensions: { code: "ALREADY_EXISTS", oauthCode: "provider_linked" },
        },
      ]),
    )
    await expect(
      usersClient.oauthSignIn({ provider: "github", accessToken: "t" }),
    ).rejects.toMatchObject({ code: "already_exists", oauthError: "provider_linked" })

    fetchMock.mockResolvedValue(restJson({ code: "UNAUTHENTICATED", message: "authentication failed" }, 401))
    await expect(usersClient.getMe("sess-1")).rejects.toMatchObject({
      code: "unauthenticated",
      oauthError: undefined,
    })

    fetchMock.mockResolvedValue(
      restJson({ code: "UNAUTHENTICATED", message: "authentication failed", oauth_code: "verification_failed" }, 401),
    )
    await expect(usersClient.getMe("sess-1")).rejects.toMatchObject({
      code: "unauthenticated",
      oauthError: "verification_failed",
    })
  })
})

describe("users client connect procedures", () => {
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
      yield { started: { totalChars: 1 } }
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
