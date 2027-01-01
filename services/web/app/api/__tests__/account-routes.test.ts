// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { GET as listLinked, } from "@/app/api/linked-accounts/route"
import { GET as getMeRoute, PATCH as patchMe } from "@/app/api/me/route"
import { POST as logoutAllRoute } from "@/app/api/session/logout-all/route"
import { POST as logoutRoute } from "@/app/api/session/logout/route"
import { POST as revokeRoute } from "@/app/api/sessions/revoke/route"
import { GET as listSessionsRoute } from "@/app/api/sessions/route"
import { GET as usageRoute } from "@/app/api/usage/route"
import {
  getMe,
  getUsage,
  listLinkedAccounts,
  listSessions,
  logout,
  logoutAll,
  revokeSession,
  updateProfile,
} from "@/lib/users/client"
import { UsersServiceError } from "@/lib/users/errors"
import { makeRequest } from "@/__tests__/support/api-request"

const mocks = vi.hoisted(() => ({
  getToken: vi.fn(async () => ({ sessionId: "sess-1" })),
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/users/client", () => ({
  getMe: vi.fn(),
  updateProfile: vi.fn(),
  listLinkedAccounts: vi.fn(),
  listSessions: vi.fn(),
  revokeSession: vi.fn(),
  logout: vi.fn(),
  logoutAll: vi.fn(),
  getUsage: vi.fn(),
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: vi.fn(), warn: vi.fn(), debug: vi.fn(), info: vi.fn() }),
}))

const user = {
  id: "u1",
  email: "ada@example.com",
  name: "Ada Lovelace",
  firstName: "Ada",
  lastName: "Lovelace",
}

beforeEach(() => {
  for (const fn of [getMe, updateProfile, listLinkedAccounts, listSessions, revokeSession, logout, logoutAll, getUsage]) {
    vi.mocked(fn).mockReset()
  }
  mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
})

describe("GET /api/me", () => {
  it("returns the profile view", async () => {
    vi.mocked(getMe).mockResolvedValue(user as never)
    const res = await getMeRoute(makeRequest("http://localhost/api/me"))
    expect(res.status).toBe(200)
    await expect(res.json()).resolves.toMatchObject({ user: { id: "u1", name: "Ada Lovelace", emailVerified: false } })
    expect(getMe).toHaveBeenCalledWith("sess-1")
  })
})

describe("PATCH /api/me", () => {
  it.each([
    ["invalid json", "junk"],
    ["empty first name", { firstName: " ", lastName: "L" }],
    ["missing last name", { firstName: "A" }],
    ["overlong name", { firstName: "a".repeat(51), lastName: "L" }],
  ])("rejects %s with 400", async (_label, body) => {
    const res = await patchMe(makeRequest("http://localhost/api/me", { method: "PATCH", body }))
    expect(res.status).toBe(400)
    await expect(res.json()).resolves.toEqual({ error: "invalid_argument" })
    expect(updateProfile).not.toHaveBeenCalled()
  })

  it("updates with trimmed names", async () => {
    vi.mocked(updateProfile).mockResolvedValue({ ...user, firstName: "Grace" } as never)
    const res = await patchMe(
      makeRequest("http://localhost/api/me", { method: "PATCH", body: { firstName: " Grace ", lastName: " Hopper " } }),
    )
    expect(res.status).toBe(200)
    expect(updateProfile).toHaveBeenCalledWith("sess-1", { firstName: "Grace", lastName: "Hopper" })
  })

  it("maps invalid_argument to 400 and other codes through withAuth", async () => {
    vi.mocked(updateProfile).mockRejectedValueOnce(new UsersServiceError("invalid_argument", "bad"))
    const body = { firstName: "A", lastName: "B" }
    const res = await patchMe(makeRequest("http://localhost/api/me", { method: "PATCH", body }))
    expect(res.status).toBe(400)

    vi.mocked(updateProfile).mockRejectedValueOnce(new UsersServiceError("internal", "boom"))
    const res2 = await patchMe(makeRequest("http://localhost/api/me", { method: "PATCH", body }))
    expect(res2.status).toBe(502)
  })
})

describe("simple authed GET/POST routes", () => {
  it("GET /api/linked-accounts", async () => {
    vi.mocked(listLinkedAccounts).mockResolvedValue([{ provider: "google" } as never])
    const res = await listLinked(makeRequest("http://localhost/api/linked-accounts"))
    await expect(res.json()).resolves.toEqual({ accounts: [{ provider: "google" }] })
    expect(listLinkedAccounts).toHaveBeenCalledWith("sess-1")
  })

  it("GET /api/sessions", async () => {
    vi.mocked(listSessions).mockResolvedValue({ sessions: [{ id: "s1" }] } as never)
    const res = await listSessionsRoute(makeRequest("http://localhost/api/sessions"))
    await expect(res.json()).resolves.toEqual({ sessions: [{ id: "s1" }] })
  })

  it("GET /api/usage", async () => {
    vi.mocked(getUsage).mockResolvedValue({ dailyCount: 1 } as never)
    const res = await usageRoute(makeRequest("http://localhost/api/usage"))
    await expect(res.json()).resolves.toEqual({ usage: { dailyCount: 1 } })
  })

  it("POST /api/session/logout and logout-all", async () => {
    vi.mocked(logout).mockResolvedValue(undefined)
    vi.mocked(logoutAll).mockResolvedValue(undefined)
    const res = await logoutRoute(makeRequest("http://localhost/api/session/logout", { method: "POST" }))
    await expect(res.json()).resolves.toEqual({ ok: true })
    expect(logout).toHaveBeenCalledWith("sess-1")

    const res2 = await logoutAllRoute(makeRequest("http://localhost/api/session/logout-all", { method: "POST" }))
    await expect(res2.json()).resolves.toEqual({ ok: true })
    expect(logoutAll).toHaveBeenCalledWith("sess-1")
  })
})

describe("POST /api/sessions/revoke", () => {
  it.each([
    ["invalid json", "junk"],
    ["missing field", {}],
    ["non-string", { sessionId: 42 }],
    ["empty string", { sessionId: "" }],
  ])("requires sessionId (%s)", async (_label, body) => {
    const res = await revokeRoute(
      makeRequest("http://localhost/api/sessions/revoke", { method: "POST", body }),
    )
    expect(res.status).toBe(400)
    await expect(res.json()).resolves.toEqual({ error: "sessionId is required" })
    expect(revokeSession).not.toHaveBeenCalled()
  })

  it("revokes the target session", async () => {
    vi.mocked(revokeSession).mockResolvedValue(undefined)
    const res = await revokeRoute(
      makeRequest("http://localhost/api/sessions/revoke", { method: "POST", body: { sessionId: "target-1" } }),
    )
    expect(res.status).toBe(200)
    await expect(res.json()).resolves.toEqual({ ok: true })
    expect(revokeSession).toHaveBeenCalledWith("sess-1", "target-1")
  })
})
