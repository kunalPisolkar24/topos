import { QueryClient } from "@tanstack/react-query"
import { signOut } from "next-auth/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { fetchAuthedJson, gqlFetch } from "@/features/settings/services/query-fetcher"
import { jsonResponse } from "@/__tests__/support/test-utils"

vi.mock("next-auth/react", () => ({
  signOut: vi.fn(async () => undefined),
}))

const fetchMock = vi.fn()

describe("fetchAuthedJson", () => {
  let queryClient: QueryClient

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock)
    fetchMock.mockReset()
    vi.mocked(signOut).mockClear()
    queryClient = new QueryClient()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it("returns parsed JSON on success and forwards init", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ ok: true }))
    await expect(fetchAuthedJson("/api/x", queryClient, { method: "POST" })).resolves.toEqual({ ok: true })
    expect(fetchMock).toHaveBeenCalledWith("/api/x", { method: "POST" })
  })

  it("on 401 clears the query cache, signs out, and throws AuthedFetchError", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ error: "unauthorized" }, { status: 401 }))
    const removeSpy = vi.spyOn(queryClient, "removeQueries")
    await expect(fetchAuthedJson("/api/x", queryClient)).rejects.toMatchObject({
      name: "AuthedFetchError",
      message: "Unable to load data",
      code: "unauthenticated",
    })
    expect(removeSpy).toHaveBeenCalledWith()
    expect(signOut).toHaveBeenCalledWith({ callbackUrl: "/login" })
  })

  it("surfaces the server error code on other failures", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ error: "not_found" }, { status: 404 }))
    await expect(fetchAuthedJson("/api/x", queryClient)).rejects.toMatchObject({ code: "not_found" })
    expect(signOut).not.toHaveBeenCalled()
  })

  it("tolerates non-JSON and non-string error bodies", async () => {
    fetchMock.mockResolvedValue(new Response("not json", { status: 500 }))
    await expect(fetchAuthedJson("/api/x", queryClient)).rejects.toMatchObject({ code: undefined })

    fetchMock.mockResolvedValue(jsonResponse({ error: 123 }, { status: 400 }))
    await expect(fetchAuthedJson("/api/x", queryClient)).rejects.toMatchObject({ code: undefined })
  })
})

describe("gqlFetch", () => {
  let queryClient: QueryClient

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock)
    fetchMock.mockReset()
    vi.mocked(signOut).mockClear()
    queryClient = new QueryClient()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it("posts to the proxy and unwraps the root field", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ data: { me: { id: "u1" } } }))
    await expect(gqlFetch("query Me { me { id } }", {}, queryClient)).resolves.toEqual({ id: "u1" })
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe("/api/graphql")
    expect(JSON.parse(init.body as string)).toEqual({
      query: "query Me { me { id } }",
      variables: {},
    })
  })

  it("throws AuthedFetchError with the lowercased GraphQL code", async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({ errors: [{ message: "bad", extensions: { code: "INVALID_ARGUMENT" } }] }),
    )
    await expect(gqlFetch("mutation X { x }", {}, queryClient)).rejects.toMatchObject({
      name: "AuthedFetchError",
      code: "invalid_argument",
    })
    expect(signOut).not.toHaveBeenCalled()
  })

  it("on 401 clears the query cache and signs out", async () => {
    fetchMock.mockResolvedValue(jsonResponse({}, { status: 401 }))
    const removeSpy = vi.spyOn(queryClient, "removeQueries")
    await expect(gqlFetch("query Me { me { id } }", {}, queryClient)).rejects.toMatchObject({
      name: "AuthedFetchError",
    })
    expect(removeSpy).toHaveBeenCalledWith()
    expect(signOut).toHaveBeenCalledWith({ callbackUrl: "/login" })
  })
})
