import { describe, expect, it } from "vitest"

import { asText } from "@/features/auth/utils/as-text"
import { headerValue } from "@/features/auth/utils/header-value"
import { oauthInputFromAccount } from "@/features/auth/utils/mappers/oauth-input-from-account"
import { toAuthenticatedUser } from "@/features/auth/utils/mappers/to-authenticated-user"

describe("asText", () => {
  it("returns strings unchanged", () => {
    expect(asText("hello")).toBe("hello")
    expect(asText("")).toBe("")
  })

  it.each([undefined, null, 42, {}, [], true])("returns empty string for %s", (value) => {
    expect(asText(value)).toBe("")
  })
})

describe("headerValue", () => {
  it("returns undefined for missing or non-object headers", () => {
    expect(headerValue(undefined, "x-token")).toBeUndefined()
    expect(headerValue(null, "x-token")).toBeUndefined()
    expect(headerValue("raw", "x-token")).toBeUndefined()
    expect(headerValue(42, "x-token")).toBeUndefined()
  })

  it("reads via a get() function, converting null to undefined", () => {
    const headers = { get: (name: string) => (name === "x-token" ? "abc" : null) }
    expect(headerValue(headers, "x-token")).toBe("abc")
    expect(headerValue(headers, "missing")).toBeUndefined()
  })

  it("reads plain records by exact then lowercase key", () => {
    expect(headerValue({ "X-Token": "v1" }, "X-Token")).toBe("v1")
    expect(headerValue({ "x-token": "v2" }, "X-TOKEN")).toBe("v2")
    expect(headerValue({}, "x-token")).toBeUndefined()
  })

  it("returns the first value for array headers", () => {
    expect(headerValue({ "x-token": ["a", "b"] }, "x-token")).toBe("a")
  })
})

describe("oauthInputFromAccount", () => {
  it("maps google id_token and github access_token", () => {
    expect(oauthInputFromAccount({ provider: "google", id_token: "tok" })).toEqual({
      provider: "google",
      idToken: "tok",
    })
    expect(oauthInputFromAccount({ provider: "github", access_token: "gh" })).toEqual({
      provider: "github",
      accessToken: "gh",
    })
  })

  it.each([
    { provider: "google", access_token: "gh" },
    { provider: "google" },
    { provider: "github", id_token: "tok" },
    { provider: "github" },
    { provider: "apple", id_token: "tok", access_token: "gh" },
    {},
    { provider: null, id_token: "tok" },
  ])("returns null for unsupported account %j", (account) => {
    expect(oauthInputFromAccount(account)).toBeNull()
  })
})

describe("toAuthenticatedUser", () => {
  const session = {
    sessionId: "sess-1",
    user: { id: "u1", email: "a@example.com", name: "Ada Lovelace", image: "img.png" },
  }

  it("prefers the trimmed display name and carries ids through", () => {
    expect(toAuthenticatedUser(session, "fallback@example.com")).toEqual({
      id: "u1",
      email: "a@example.com",
      name: "Ada Lovelace",
      image: "img.png",
      sessionId: "sess-1",
    })
  })

  it("falls back to first + last name, then to the fallback email", () => {
    const named = { sessionId: "s", user: { ...session.user, name: "  ", firstName: "Ada", lastName: "Lovelace" } }
    expect(toAuthenticatedUser(named, "f@example.com").name).toBe("Ada Lovelace")

    const unnamed = { sessionId: "s", user: { id: "u", email: "e@x.com" } }
    const result = toAuthenticatedUser(unnamed, "f@example.com")
    expect(result.name).toBe("f@example.com")
    expect(result.image).toBeNull()
  })
})
