import { describe, expect, it } from "vitest"

import { ProfileFormSchema } from "@/features/settings/schemas/profile-form"

describe("ProfileFormSchema", () => {
  it("accepts and trims valid names", () => {
    const result = ProfileFormSchema.safeParse({ firstName: " Ada ", lastName: " Lovelace " })
    expect(result.success).toBe(true)
    if (result.success) expect(result.data.firstName).toBe("Ada")
  })

  it.each([
    { firstName: "", lastName: "L" },
    { firstName: "A", lastName: "  " },
    { firstName: "a".repeat(51), lastName: "L" },
    { firstName: "A", lastName: "b".repeat(51) },
  ])("rejects %j", (value) => {
    expect(ProfileFormSchema.safeParse(value).success).toBe(false)
  })
})
