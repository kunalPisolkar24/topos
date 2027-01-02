// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { POST as logoutAllRoute } from "@/app/api/session/logout-all/route"
import { POST as logoutRoute } from "@/app/api/session/logout/route"
import { logout, logoutAll } from "@/lib/users/client"
import { makeRequest } from "@/__tests__/support/api-request"

const mocks = vi.hoisted(() => ({
  getToken: vi.fn(async () => ({ sessionId: "sess-1" })),
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/users/client", () => ({
  logout: vi.fn(),
  logoutAll: vi.fn(),
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: vi.fn(), warn: vi.fn(), debug: vi.fn(), info: vi.fn() }),
}))

beforeEach(() => {
  vi.mocked(logout).mockReset()
  vi.mocked(logoutAll).mockReset()
  mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
})

describe("session logout routes", () => {
  it("POST /api/session/logout and logout-all revoke and return ok", async () => {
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
