import { QueryClient } from "@tanstack/react-query"
import { signOut } from "next-auth/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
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
      code: undefined,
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
