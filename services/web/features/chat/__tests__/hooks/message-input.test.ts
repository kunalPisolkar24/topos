import { act, renderHook, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { MIN_TEXT_LENGTH } from "@/features/chat/constants"
import { useDocumentExtraction } from "@/features/chat/hooks/message-input/use-document-extraction"
import { useMessageInput } from "@/features/chat/hooks/message-input/use-message-input"
import { useModelSelection } from "@/features/chat/hooks/message-input/use-model-selection"
import { useTextareaAutosize } from "@/features/chat/hooks/message-input/use-textarea-autosize"
import { extractDocument } from "@/features/chat/services/analysis/extract-document"
import { createTestQueryClient, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  extractDocument: vi.fn(),
  premium: false,
}))

vi.mock("@/features/chat/services/analysis/extract-document", () => ({
  extractDocument: mocks.extractDocument,
}))

vi.mock("@/features/settings/hooks/use-usage", () => ({
  useUsage: () => ({ usage: mocks.premium ? { premium: true } : null }),
}))

const wrapper = () => queryClientWrapper(createTestQueryClient())
const longText = "a".repeat(MIN_TEXT_LENGTH)

beforeEach(() => {
  mocks.extractDocument.mockReset()
  mocks.premium = false
})

describe("useModelSelection", () => {
  it("flare requires premium usage; toggling alone stays on spark", () => {
    const { result } = renderHook(() => useModelSelection())
    expect(result.current.canUseFlare).toBe(false)
    expect(result.current.model).toBe("spark")
    act(() => result.current.toggleFlare())
    expect(result.current.isFlareSelected).toBe(true)
    expect(result.current.model).toBe("spark")
  })

  it("selects flare when premium and toggled", () => {
    mocks.premium = true
    const { result } = renderHook(() => useModelSelection())
    expect(result.current.canUseFlare).toBe(true)
    expect(result.current.model).toBe("spark")
    act(() => result.current.toggleFlare())
    expect(result.current.model).toBe("flare")
    act(() => result.current.toggleFlare())
    expect(result.current.model).toBe("spark")
  })
})

describe("useTextareaAutosize", () => {
  it("sizes the textarea to its scrollHeight on value changes and tolerates a null ref", () => {
    const textarea = { style: { height: "" }, scrollHeight: 42 } as unknown as HTMLTextAreaElement
    const ref = { current: textarea }
    const { rerender } = renderHook(({ value }: { value: string }) => useTextareaAutosize(ref, value), {
      initialProps: { value: "a" },
    })
    expect(textarea.style.height).toBe("42px")
    rerender({ value: "abc" })
    expect(textarea.style.height).toBe("42px")

    const nullRef = { current: null }
    expect(() =>
      renderHook(({ value }: { value: string }) => useTextareaAutosize(nullRef, value), {
        initialProps: { value: "x" },
      }),
    ).not.toThrow()
  })
})

describe("useDocumentExtraction", () => {
  function fileChangeEvent(file: File | null) {
    const target = { files: file ? [file] : [], value: "C:\\fakepath\\doc.pdf" }
    return { target } as never
  }

  it("opens the picker (clearing errors) and extracts the chosen file's text", async () => {
    mocks.extractDocument.mockResolvedValue({ text: "extracted text", truncated: false })
    const onTextExtracted = vi.fn()
    const { result } = renderHook(() => useDocumentExtraction({ onTextExtracted }), { wrapper: wrapper() })

    const click = vi.fn()
    result.current.fileInputRef.current = { click } as unknown as HTMLInputElement
    act(() => result.current.openFilePicker())
    expect(click).toHaveBeenCalled()

    const file = new File(["x"], "doc.pdf")
    const event = fileChangeEvent(file)
    act(() => result.current.handleFileChange(event))
    expect((event as unknown as { target: { value: string } }).target.value).toBe("")
    await waitFor(() => expect(onTextExtracted).toHaveBeenCalledWith("extracted text"))
    expect(extractDocument).toHaveBeenCalledWith(file, expect.anything())
  })

  it("ignores empty selections, surfaces extraction errors, and clears them", async () => {
    mocks.extractDocument.mockRejectedValue(new Error("corrupt document"))
    const { result } = renderHook(() => useDocumentExtraction({ onTextExtracted: vi.fn() }), {
      wrapper: wrapper(),
    })

    act(() => result.current.handleFileChange(fileChangeEvent(null)))
    expect(mocks.extractDocument).not.toHaveBeenCalled()

    act(() => result.current.handleFileChange(fileChangeEvent(new File(["x"], "doc.pdf"))))
    await waitFor(() => expect(result.current.error).toBe("corrupt document"))
    expect(result.current.isExtracting).toBe(false)

    act(() => result.current.clearError())
    expect(result.current.error).toBeNull()

    mocks.extractDocument.mockRejectedValueOnce("weird")
    act(() => result.current.handleFileChange(fileChangeEvent(new File(["x"], "doc.pdf"))))
    await waitFor(() =>
      expect(result.current.error).toBe("Failed to extract text from the document."),
    )
  })
})

describe("useMessageInput", () => {
  function setup(premium = false, isAnalyzing = false) {
    mocks.premium = premium
    const onSubmit = vi.fn()
    const rendered = renderHook(() => useMessageInput({ onSubmit, isAnalyzing }), { wrapper: wrapper() })
    return { onSubmit, ...rendered }
  }

  const changeEvent = (value: string) => ({ target: { value } }) as never

  it("gates submission on minimum length and analyzing state; submits and clears", () => {
    const { result, onSubmit } = setup()
    expect(result.current.canSubmit).toBe(false)

    act(() => result.current.handleChange(changeEvent("short")))
    expect(result.current.canSubmit).toBe(false)
    act(() => result.current.handleSubmit())
    expect(onSubmit).not.toHaveBeenCalled()

    act(() => result.current.handleChange(changeEvent(longText)))
    expect(result.current.canSubmit).toBe(true)

    const focus = vi.fn()
    result.current.textareaRef.current = { focus, style: {}, scrollHeight: 10 } as unknown as HTMLTextAreaElement
    act(() => result.current.handleSubmit())
    expect(onSubmit).toHaveBeenCalledWith({ text: longText, model: "spark" })
    expect(result.current.value).toBe("")
    expect(focus).toHaveBeenCalled()
  })

  it("cannot submit while analyzing even with enough text", () => {
    const { result, onSubmit } = setup(false, true)
    act(() => result.current.handleChange(changeEvent(longText)))
    expect(result.current.canSubmit).toBe(false)
    act(() => result.current.handleSubmit())
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it("Enter submits (preventing default); shift/IME/non-Enter and invalid submits do not", () => {
    const { result, onSubmit } = setup()
    const key = (overrides: Record<string, unknown>) =>
      ({
        key: "Enter",
        shiftKey: false,
        nativeEvent: { isComposing: false },
        preventDefault: vi.fn(),
        ...overrides,
      }) as never

    act(() => result.current.handleChange(changeEvent(longText)))

    const shiftEvent = key({ shiftKey: true }) as unknown as { preventDefault: ReturnType<typeof vi.fn> }
    act(() => result.current.handleKeyDown(shiftEvent as never))
    expect(shiftEvent.preventDefault).not.toHaveBeenCalled()

    const composingEvent = key({ nativeEvent: { isComposing: true } }) as unknown as {
      preventDefault: ReturnType<typeof vi.fn>
    }
    act(() => result.current.handleKeyDown(composingEvent as never))
    expect(composingEvent.preventDefault).not.toHaveBeenCalled()

    const letterEvent = key({ key: "a" }) as unknown as { preventDefault: ReturnType<typeof vi.fn> }
    act(() => result.current.handleKeyDown(letterEvent as never))
    expect(letterEvent.preventDefault).not.toHaveBeenCalled()
    expect(onSubmit).not.toHaveBeenCalled()

    const enterEvent = key({}) as unknown as { preventDefault: ReturnType<typeof vi.fn> }
    act(() => result.current.handleKeyDown(enterEvent as never))
    expect(enterEvent.preventDefault).toHaveBeenCalled()
    expect(onSubmit).toHaveBeenCalledTimes(1)

    // Value was cleared by the submit, so Enter no longer submits.
    const secondEnter = key({}) as unknown as { preventDefault: ReturnType<typeof vi.fn> }
    act(() => result.current.handleKeyDown(secondEnter as never))
    expect(secondEnter.preventDefault).not.toHaveBeenCalled()
    expect(onSubmit).toHaveBeenCalledTimes(1)
  })

  it("appends extracted document text to the draft and clears extraction errors on typing", async () => {
    mocks.extractDocument.mockResolvedValueOnce({ text: "from document", truncated: false })
    const { result } = setup()
    act(() => result.current.handleChange(changeEvent("draft")))
    act(() =>
      result.current.handleFileChange({
        target: { files: [new File(["x"], "doc.pdf")], value: "x" },
      } as never),
    )
    await waitFor(() => expect(result.current.value).toBe("draft\n\nfrom document"))

    mocks.extractDocument.mockRejectedValueOnce(new Error("bad doc"))
    act(() =>
      result.current.handleFileChange({
        target: { files: [new File(["x"], "doc.pdf")], value: "x" },
      } as never),
    )
    await waitFor(() => expect(result.current.extractionError).toBe("bad doc"))
    expect(result.current.isExtracting).toBe(false)

    act(() => result.current.handleChange(changeEvent("edited")))
    expect(result.current.extractionError).toBeNull()
  })

  it("toggling flare flows into the submitted model for premium users", () => {
    const { result, onSubmit } = setup(true)
    act(() => result.current.handleChange(changeEvent(longText)))
    act(() => result.current.toggleFlare())
    expect(result.current.canUseFlare).toBe(true)
    expect(result.current.isFlareSelected).toBe(true)
    act(() => result.current.handleSubmit())
    expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ model: "flare" }))
  })
})
