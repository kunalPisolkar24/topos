// @vitest-environment node
import { describe, expect, it, vi } from "vitest"

const mocks = vi.hoisted(() => ({
  GET: vi.fn(async () => new Response("get")),
  POST: vi.fn(async () => new Response("post")),
}))

vi.mock("@/auth", () => ({
  handlers: { GET: mocks.GET, POST: mocks.POST },
}))

const route = await import("@/app/api/auth/[...nextauth]/route")

describe("NextAuth catch-all route", () => {
  it("re-exports the handlers from @/auth", () => {
    expect(route.GET).toBe(mocks.GET)
    expect(route.POST).toBe(mocks.POST)
  })
})
