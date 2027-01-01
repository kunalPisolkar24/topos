// @vitest-environment node
import { NextRequest } from "next/server"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { config, proxy } from "@/proxy"

const mocks = vi.hoisted(() => ({ getToken: vi.fn() }))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/config/env", () => ({
  env: { auth: { secret: "test-auth-secret" } },
}))

function request(path: string): NextRequest {
  return new NextRequest(new URL(`http://localhost${path}`))
}

beforeEach(() => {
  mocks.getToken.mockReset()
})

describe("proxy", () => {
  it("declares the expected matcher routes", () => {
    expect(config.matcher).toEqual([
      "/",
      "/login",
      "/signup",
      "/about",
      "/contact",
      "/privacy",
      "/support",
      "/terms",
      "/chat",
      "/settings",
    ])
  })

  it.each(["/", "/login", "/signup", "/about", "/contact", "/privacy", "/support", "/terms"])(
    "redirects authenticated users from public page %s to /chat",
    async (path) => {
      mocks.getToken.mockResolvedValue({ sub: "u1" })
      const res = await proxy(request(path))
      expect(res.headers.get("location")).toBe("http://localhost/chat")
    },
  )

  it.each(["/chat", "/settings"])("lets authenticated users through %s", async (path) => {
    mocks.getToken.mockResolvedValue({ sub: "u1" })
    const res = await proxy(request(path))
    expect(res.headers.get("location")).toBeNull()
    expect(res.status).toBe(200)
  })

  it("asks getToken for the request with the configured secret", async () => {
    mocks.getToken.mockResolvedValue({ sub: "u1" })
    const req = request("/chat")
    await proxy(req)
    expect(mocks.getToken).toHaveBeenCalledWith({ req, secret: "test-auth-secret" })
  })

  it.each(["/chat", "/settings"])("redirects guests from protected page %s to login with callbackUrl", async (path) => {
    mocks.getToken.mockResolvedValue(null)
    const res = await proxy(request(path))
    expect(res.headers.get("location")).toBe(`http://localhost/login?callbackUrl=${encodeURIComponent(path)}`)
  })

  it.each(["/", "/login", "/about", "/unknown-page"])("lets guests through %s", async (path) => {
    mocks.getToken.mockResolvedValue(null)
    const res = await proxy(request(path))
    expect(res.headers.get("location")).toBeNull()
    expect(res.status).toBe(200)
  })
})
