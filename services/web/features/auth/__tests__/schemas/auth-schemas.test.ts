import { describe, expect, it } from "vitest"

import { LoginSchema, SignupSchema } from "@/features/auth/schemas/auth"
import { TurnstileVerifyRequestSchema } from "@/features/auth/schemas/turnstile"

const validSignup = {
  email: "ada@example.com",
  username: "ada_lovelace",
  firstName: "Ada",
  lastName: "Lovelace",
  password: "password-123",
  confirmPassword: "password-123",
}

describe("SignupSchema", () => {
  it("accepts a valid signup", () => {
    expect(SignupSchema.safeParse(validSignup).success).toBe(true)
  })

  it("normalizes username by trimming and lowercasing", () => {
    const result = SignupSchema.safeParse({ ...validSignup, username: "  Ada_Lovelace " })
    expect(result.success).toBe(true)
    if (result.success) {
      expect(result.data.username).toBe("ada_lovelace")
    }
  })

  it("rejects mismatched passwords on confirmPassword", () => {
    const result = SignupSchema.safeParse({ ...validSignup, confirmPassword: "other-password" })
    expect(result.success).toBe(false)
    if (!result.success) {
      expect(result.error.issues[0]?.path).toEqual(["confirmPassword"])
      expect(result.error.issues[0]?.message).toBe("Passwords must match")
    }
  })

  it.each([
    ["email", "not-an-email"],
    ["username", "ab"],
    ["username", "ada lovelace"],
    ["username", "ada!"],
    ["username", "a".repeat(31)],
    ["firstName", ""],
    ["lastName", ""],
    ["password", "short"],
    ["confirmPassword", "short"],
  ])("rejects invalid %s", (field, value) => {
    expect(SignupSchema.safeParse({ ...validSignup, [field]: value }).success).toBe(false)
  })
})

describe("LoginSchema", () => {
  it("accepts valid credentials", () => {
    expect(LoginSchema.safeParse({ email: "a@b.com", password: "x" }).success).toBe(true)
  })

  it.each([
    { email: "bad", password: "x" },
    { email: "a@b.com", password: "" },
  ])("rejects %j", (value) => {
    expect(LoginSchema.safeParse(value).success).toBe(false)
  })
})

describe("TurnstileVerifyRequestSchema", () => {
  it("accepts a non-empty token within limits", () => {
    expect(TurnstileVerifyRequestSchema.safeParse({ token: "abc" }).success).toBe(true)
    expect(TurnstileVerifyRequestSchema.safeParse({ token: "a".repeat(4096) }).success).toBe(true)
  })

  it("rejects empty and over-long tokens", () => {
    expect(TurnstileVerifyRequestSchema.safeParse({ token: "" }).success).toBe(false)
    expect(TurnstileVerifyRequestSchema.safeParse({ token: "a".repeat(4097) }).success).toBe(false)
  })
})
