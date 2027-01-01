import { describe, expect, it } from "vitest"

import { updateProfileErrorMessage } from "@/features/settings/hooks/profile/errors"
import { AuthedFetchError } from "@/features/settings/services/query-fetcher"

describe("updateProfileErrorMessage", () => {
  it("returns null without an error", () => {
    expect(updateProfileErrorMessage(null)).toBeNull()
  })

  it("maps invalid_argument to field guidance", () => {
    expect(updateProfileErrorMessage(new AuthedFetchError("m", "invalid_argument"))).toBe(
      "Please check your first and last name and try again.",
    )
  })

  it("falls back generically", () => {
    expect(updateProfileErrorMessage(new Error("m"))).toBe("Unable to save your profile. Please try again.")
  })
})
