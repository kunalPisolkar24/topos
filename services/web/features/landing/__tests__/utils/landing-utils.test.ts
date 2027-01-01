import { describe, expect, it } from "vitest"

import { contactMailto } from "@/features/landing/utils/contact-mailto"
import { initialsOf } from "@/features/landing/utils/initials-of"

describe("contactMailto", () => {
  it("builds a bare mailto without a subject", () => {
    expect(contactMailto()).toBe("mailto:info@detectai.com")
    expect(contactMailto("")).toBe("mailto:info@detectai.com")
  })

  it("URL-encodes the subject", () => {
    expect(contactMailto("Need help & pricing")).toBe(
      "mailto:info@detectai.com?subject=Need%20help%20%26%20pricing",
    )
  })
})

describe("initialsOf", () => {
  it("takes the first letter of each word", () => {
    expect(initialsOf("John Doe")).toBe("JD")
    expect(initialsOf("Ada")).toBe("A")
    expect(initialsOf("John Jacob Jingleheimer Schmidt")).toBe("JJJS")
  })

  it("returns empty string for an empty name", () => {
    expect(initialsOf("")).toBe("")
  })
})
