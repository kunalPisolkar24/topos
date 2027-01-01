import { describe, expect, it } from "vitest"

import { chatLoadErrorMessage } from "@/features/chat/components/chat-view/errors"
import { chatActionErrorMessage } from "@/features/chat/hooks/actions/errors"
import { isAbortError } from "@/features/chat/hooks/conversation/errors"
import { documentExtractionErrorMessage } from "@/features/chat/services/analysis/errors"
import { AuthedFetchError } from "@/features/settings/services/query-fetcher"

describe("isAbortError", () => {
  it("recognizes DOMException and plain AbortError objects", () => {
    expect(isAbortError(new DOMException("x", "AbortError"))).toBe(true)
    expect(isAbortError({ name: "AbortError" })).toBe(true)
  })

  it.each([new Error("boom"), null, undefined, "AbortError", { name: "Other" }, 42])(
    "rejects %j",
    (value) => {
      expect(isAbortError(value)).toBe(false)
    },
  )
})

describe("chatActionErrorMessage", () => {
  it("maps known server codes and falls back otherwise", () => {
    expect(chatActionErrorMessage(new AuthedFetchError("m", "invalid_argument"), "FB")).toBe(
      "Titles must be between 1 and 200 characters.",
    )
    expect(chatActionErrorMessage(new AuthedFetchError("m", "not_found"), "FB")).toBe(
      "That chat no longer exists.",
    )
    expect(chatActionErrorMessage(new AuthedFetchError("m", "other"), "FB")).toBe("FB")
    expect(chatActionErrorMessage(new Error("m"), "FB")).toBe("FB")
    expect(chatActionErrorMessage("nope", "FB")).toBe("FB")
  })
})

describe("documentExtractionErrorMessage", () => {
  it.each([
    [400, "A document file is required."],
    [401, "Your session has expired. Please sign in again."],
    [413, "The document is too large."],
    [415, "Unsupported file type. Use a PDF, DOCX, or TXT file."],
    [422, "The document is corrupt or unreadable."],
    [504, "Extracting the document timed out. Please try again."],
  ])("maps %s", (status, message) => {
    expect(documentExtractionErrorMessage(status)).toBe(message)
  })

  it.each([200, 404, 500, 0])("returns null for %s", (status) => {
    expect(documentExtractionErrorMessage(status)).toBeNull()
  })
})

describe("chatLoadErrorMessage", () => {
  it("prefers a non-empty string code, else the message", () => {
    expect(chatLoadErrorMessage(Object.assign(new Error("boom"), { code: "not_found" }))).toBe(
      "not_found",
    )
    expect(chatLoadErrorMessage(new Error("boom"))).toBe("boom")
    expect(chatLoadErrorMessage(Object.assign(new Error("boom"), { code: "" }))).toBe("boom")
    expect(chatLoadErrorMessage(Object.assign(new Error("boom"), { code: 42 }))).toBe("boom")
  })
})
