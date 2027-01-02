// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { POST } from "@/app/api/graphql/route"

const mocks = vi.hoisted(() => ({
  getToken: vi.fn(),
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: vi.fn(), warn: vi.fn(), debug: vi.fn(), info: vi.fn() }),
}))

const fetchMock = vi.fn()

function makeGraphQLRequest(body: unknown, contentType = "application/json"): Request {
  return new Request("http://localhost/api/graphql", {
    method: "POST",
    headers: { "content-type": contentType },
    body: JSON.stringify(body),
  })
}

beforeEach(() => {
  mocks.getToken.mockReset()
  fetchMock.mockReset()
  vi.stubGlobal("fetch", fetchMock)
})

describe("POST /api/graphql", () => {
  it("returns 401 without a session token", async () => {
    mocks.getToken.mockResolvedValue(null)
    const res = await POST(makeGraphQLRequest({ query: "query Me { me { id } }", variables: {} }))
    expect(res.status).toBe(401)
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it("rejects non-JSON requests", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-1", sub: "u1" })
    const res = await POST(makeGraphQLRequest("query Me { me { id } }", "text/plain"))
    expect(res.status).toBe(415)
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it("blocks session-minting mutations", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-1", sub: "u1" })
    const res = await POST(
      makeGraphQLRequest({
        query: 'mutation { login(email: "a@b.c", password: "pw") { sessionId } }',
        variables: {},
      }),
    )
    expect(res.status).toBe(403)
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it("forwards to the gateway with asserted identity headers and passes the response through", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-1", sub: "u1" })
    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ data: { me: { id: "u1" } } }), {
        status: 200,
        headers: { "content-type": "application/json" },
      }),
    )
    const res = await POST(
      makeGraphQLRequest({ query: "query Me { me { id } }", variables: { a: 1 } }),
    )
    expect(res.status).toBe(200)
    await expect(res.json()).resolves.toEqual({ data: { me: { id: "u1" } } })
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toMatch(/\/graphql$/)
    expect(init.headers).toMatchObject({
      "X-Session-Id": "sess-1",
      "X-User-Id": "u1",
    })
    expect(JSON.parse(init.body as string)).toMatchObject({
      query: "query Me { me { id } }",
      variables: { a: 1 },
    })
  })

  it("returns 502 when the gateway is unreachable", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-1", sub: "u1" })
    fetchMock.mockRejectedValue(new TypeError("fetch failed"))
    const res = await POST(makeGraphQLRequest({ query: "query Me { me { id } }", variables: {} }))
    expect(res.status).toBe(502)
  })
})
