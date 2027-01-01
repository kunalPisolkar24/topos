// @vitest-environment node
import { describe, expect, it } from "vitest"

import { clientHeaders } from "@/lib/users/utils/client-headers"
import { oauthBody } from "@/lib/users/utils/oauth-body"
import { toChatSummary } from "@/lib/users/utils/to-chat-summary"
import { toLinkedAccount } from "@/lib/users/utils/to-linked-account"
import { toLinkedAccounts } from "@/lib/users/utils/to-linked-accounts"
import { unauthorized } from "@/lib/users/utils/unauthorized"

describe("clientHeaders", () => {
  it("includes only the present fields", () => {
    expect(clientHeaders()).toEqual({})
    expect(clientHeaders({})).toEqual({})
    expect(clientHeaders({ ipAddress: "1.1.1.1" })).toEqual({ "X-Client-IP": "1.1.1.1" })
    expect(clientHeaders({ userAgent: "UA" })).toEqual({ "X-Client-User-Agent": "UA" })
    expect(clientHeaders({ ipAddress: "1.1.1.1", userAgent: "UA" })).toEqual({
      "X-Client-IP": "1.1.1.1",
      "X-Client-User-Agent": "UA",
    })
  })
})

describe("oauthBody", () => {
  it("maps provider enums and token fields", () => {
    expect(oauthBody({ provider: "google", idToken: "t" })).toEqual({
      provider: "OAUTH_PROVIDER_GOOGLE",
      idToken: "t",
    })
    expect(oauthBody({ provider: "github", accessToken: "t" })).toEqual({
      provider: "OAUTH_PROVIDER_GITHUB",
      accessToken: "t",
    })
  })
})

describe("toChatSummary", () => {
  it("defaults id/title/updatedAt", () => {
    expect(toChatSummary({})).toEqual({ id: "", title: "New chat", updatedAt: null })
    expect(toChatSummary({ id: "1", title: "  ", updatedAt: "now" })).toEqual({
      id: "1",
      title: "New chat",
      updatedAt: "now",
    })
    expect(toChatSummary({ id: "1", title: "Hello" }).title).toBe("Hello")
  })
})

describe("toLinkedAccount(s)", () => {
  it("maps known providers and drops unknown ones", () => {
    expect(toLinkedAccount({ provider: "OAUTH_PROVIDER_GOOGLE", providerEmail: "a@b.c" })).toEqual({
      provider: "google",
      providerEmail: "a@b.c",
      connectedAt: null,
    })
    expect(toLinkedAccount({ provider: "OAUTH_PROVIDER_GITHUB", connectedAt: "then" })).toEqual({
      provider: "github",
      providerEmail: "",
      connectedAt: "then",
    })
    expect(toLinkedAccount({ provider: "OAUTH_PROVIDER_APPLE" })).toBeNull()
    expect(toLinkedAccount({})).toBeNull()
  })

  it("filters nulls and tolerates a missing list", () => {
    expect(toLinkedAccounts({})).toEqual([])
    expect(
      toLinkedAccounts({
        accounts: [{ provider: "OAUTH_PROVIDER_GOOGLE" }, { provider: "nope" }],
      }),
    ).toHaveLength(1)
  })
})

describe("unauthorized", () => {
  it("returns a 401 JSON response", async () => {
    const response = unauthorized()
    expect(response.status).toBe(401)
    await expect(response.json()).resolves.toEqual({ error: "Unauthorized" })
  })
})
