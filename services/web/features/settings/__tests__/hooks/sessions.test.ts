import { act, renderHook, waitFor } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { useRevokeSession } from "@/features/settings/hooks/sessions/use-revoke-session"
import { useSessionList } from "@/features/settings/hooks/sessions/use-session-list"
import { useSessionQuery } from "@/features/settings/hooks/sessions/use-session-query"
import { useSessions } from "@/features/settings/hooks/sessions/use-sessions"
import type { UserSession } from "@/features/settings/interfaces"
import { createTestQueryClient, deferred, jsonResponse, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  fetchAuthedJson: vi.fn(),
  signIn: vi.fn(async () => undefined),
}))

vi.mock("@/features/settings/services/query-fetcher", () => ({
  fetchAuthedJson: mocks.fetchAuthedJson,
}))

vi.mock("next-auth/react", () => ({ signIn: mocks.signIn, signOut: mocks.signIn }))

const fetchMock = vi.fn()
const rawSession = {
  id: "s1",
  ipAddress: "1.2.3.4",
  browser: "Firefox",
  os: "Linux",
  deviceType: "desktop",
  city: "Pune",
  countryCode: "IN",
  current: true,
}

function render<T>(hook: () => T, client = createTestQueryClient()) {
  return { client, ...renderHook(hook, { wrapper: queryClientWrapper(client) }) }
}

beforeEach(() => {
  mocks.fetchAuthedJson.mockReset()
  mocks.signIn.mockClear()
  vi.stubGlobal("fetch", fetchMock)
  fetchMock.mockReset()
})

afterEach(() => vi.unstubAllGlobals())

describe("useSessionQuery", () => {
  it("maps wire sessions to view sessions with defaults", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ sessions: [rawSession, { id: "s2" }] })
    const { result } = render(() => useSessionQuery())
    await waitFor(() => expect(result.current.sessions).toHaveLength(2))
    expect(result.current.sessions[0]).toMatchObject({
      id: "s1",
      ipAddress: "1.2.3.4",
      current: true,
      createdAt: null,
    })
    expect(result.current.sessions[1]).toMatchObject({ id: "s2", ipAddress: "", current: false })
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/sessions", expect.anything())
  })

  it("surfaces errors and refetches", async () => {
    mocks.fetchAuthedJson.mockRejectedValueOnce(new Error("down"))
    const { result } = render(() => useSessionQuery())
    await waitFor(() => expect(result.current.error).not.toBeNull())
    expect(result.current.sessions).toEqual([])

    mocks.fetchAuthedJson.mockResolvedValue({ sessions: [] })
    act(() => result.current.refetch())
    await waitFor(() => expect(mocks.fetchAuthedJson).toHaveBeenCalledTimes(2))
  })
})

describe("useRevokeSession", () => {
  const target = { id: "s-target" } as UserSession

  it("posts the target id, tracks revokingId, and invalidates sessions on success", async () => {
    const gate = deferred<unknown>()
    mocks.fetchAuthedJson.mockReturnValue(gate.promise)
    const client = createTestQueryClient()
    const invalidate = vi.spyOn(client, "invalidateQueries")
    const { result } = render(() => useRevokeSession(), client)

    act(() => result.current.revoke(target))
    await waitFor(() => expect(result.current.revokingId).toBe("s-target"))
    await act(async () => gate.resolve({}))
    await waitFor(() => expect(result.current.revokingId).toBeNull())
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/sessions/revoke", client, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ sessionId: "s-target" }),
    })
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["sessions"] })
    expect(result.current.revokeError).toBeNull()
  })

  it("exposes revoke failures and clears revokingId", async () => {
    mocks.fetchAuthedJson.mockRejectedValue(new Error("boom"))
    const { result } = render(() => useRevokeSession())
    act(() => result.current.revoke(target))
    await waitFor(() => expect(result.current.revokeError).not.toBeNull())
    expect(result.current.revokingId).toBeNull()
  })
})

describe("useSessions facade", () => {
  it("combines the query and revoke mutation", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ sessions: [rawSession] })
    const { result } = render(() => useSessions())
    await waitFor(() => expect(result.current.sessions).toHaveLength(1))
    expect(result.current.revokeError).toBeNull()

    mocks.fetchAuthedJson.mockResolvedValue({})
    act(() => result.current.revoke(result.current.sessions[0] as UserSession))
    await waitFor(() => expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/sessions/revoke", expect.anything(), expect.anything()))
  })
})

describe("useSessionList facade", () => {
  it("adds sign-out-current on top of useSessions", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ sessions: [rawSession] })
    fetchMock.mockResolvedValue(jsonResponse({}))
    const { result } = render(() => useSessionList())
    await waitFor(() => expect(result.current.sessions).toHaveLength(1))
    expect(result.current.logoutErrorMessage).toBeNull()

    act(() => result.current.signOutCurrent())
    await waitFor(() => expect(mocks.signIn).toHaveBeenCalledWith({ callbackUrl: "/login" }))
    expect(fetchMock).toHaveBeenCalledWith("/api/session/logout", { method: "POST" })
  })
})
