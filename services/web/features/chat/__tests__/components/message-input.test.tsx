import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { createTestQueryClient, deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  premium: false,
  extract: vi.fn(),
}))

vi.mock("@/features/settings/hooks/use-usage", () => ({
  useUsage: () => ({
    usage: { premium: mocks.premium },
    isPending: false,
    error: null,
    refetch: vi.fn(),
  }),
}))

vi.mock("@/features/chat/services/analysis/extract-document", () => ({
  extractDocument: mocks.extract,
}))

import { TooltipProvider } from "@/components/ui/tooltip"
import { AttachmentButton } from "@/features/chat/components/message-input/attachment-button"
import { CancelButton } from "@/features/chat/components/message-input/cancel-button"
import { MessageInput } from "@/features/chat/components/message-input/message-input"
import { ModelToggleButton } from "@/features/chat/components/message-input/model-toggle-button"
import { SubmitButton } from "@/features/chat/components/message-input/submit-button"
import { MAX_TEXT_LENGTH, MIN_TEXT_LENGTH } from "@/features/chat/constants"

function renderInput(props: React.ComponentProps<typeof MessageInput> = {}) {
  const qc = queryClientWrapper(createTestQueryClient())
  return render(<MessageInput {...props} />, {
    wrapper: ({ children }) => qc({ children: <TooltipProvider>{children}</TooltipProvider> }),
  })
}

const longText = "a".repeat(MIN_TEXT_LENGTH)

beforeEach(() => {
  mocks.premium = false
  mocks.extract.mockReset()
})

describe("message input buttons (presentational)", () => {
  it("AttachmentButton click, disabled, and extracting spinner states", async () => {
    const onClick = vi.fn()
    const { rerender } = render(
      <TooltipProvider>
        <AttachmentButton isExtracting={false} disabled={false} onClick={onClick} />
      </TooltipProvider>,
    )
    await userEvent.click(screen.getByRole("button", { name: "Attach a document" }))
    expect(onClick).toHaveBeenCalledTimes(1)
    rerender(
      <TooltipProvider>
        <AttachmentButton isExtracting disabled onClick={onClick} />
      </TooltipProvider>,
    )
    expect(screen.getByRole("button", { name: "Attach a document" })).toBeDisabled()
  })

  it("CancelButton and SubmitButton wire clicks and disabled state", async () => {
    const onCancel = vi.fn()
    const onSubmitClick = vi.fn()
    const { rerender } = render(<CancelButton onClick={onCancel} />)
    await userEvent.click(screen.getByRole("button", { name: "Stop analysis" }))
    expect(onCancel).toHaveBeenCalledTimes(1)
    rerender(<SubmitButton disabled onClick={onSubmitClick} />)
    const submit = screen.getByRole("button", { name: "Send message" })
    expect(submit).toBeDisabled()
    await userEvent.click(submit)
    expect(onSubmitClick).not.toHaveBeenCalled()
    rerender(<SubmitButton disabled={false} onClick={onSubmitClick} />)
    await userEvent.click(screen.getByRole("button", { name: "Send message" }))
    expect(onSubmitClick).toHaveBeenCalledTimes(1)
  })

  it("ModelToggleButton pressed state and toggle click", async () => {
    const onToggle = vi.fn()
    const { rerender } = render(<ModelToggleButton isFlareSelected={false} onToggle={onToggle} />)
    const button = screen.getByRole("button", { name: "Flare" })
    expect(button).toHaveAttribute("aria-pressed", "false")
    await userEvent.click(button)
    expect(onToggle).toHaveBeenCalledTimes(1)
    rerender(<ModelToggleButton isFlareSelected onToggle={onToggle} />)
    expect(screen.getByRole("button", { name: "Flare" })).toHaveAttribute("aria-pressed", "true")
  })
})

describe("MessageInput with real hook", () => {
  it("submit disabled below minimum length and enabled at it; click submits and clears", async () => {
    const onSubmit = vi.fn()
    renderInput({ onSubmit })
    const textarea = screen.getByLabelText("Text to analyze")
    const send = screen.getByRole("button", { name: "Send message" })
    expect(send).toBeDisabled()
    fireEvent.change(textarea, { target: { value: "a".repeat(MIN_TEXT_LENGTH - 1) } })
    expect(send).toBeDisabled()
    fireEvent.change(textarea, { target: { value: longText } })
    expect(send).toBeEnabled()
    await userEvent.click(send)
    expect(onSubmit).toHaveBeenCalledWith({ text: longText, model: "spark" })
    await waitFor(() => expect(textarea).toHaveValue(""))
    expect(MAX_TEXT_LENGTH).toBeGreaterThan(MIN_TEXT_LENGTH)
  })

  it("Enter submits, Shift+Enter does not, Enter below minimum does not", async () => {
    const onSubmit = vi.fn()
    renderInput({ onSubmit })
    const textarea = screen.getByLabelText("Text to analyze")
    fireEvent.change(textarea, { target: { value: "short" } })
    fireEvent.keyDown(textarea, { key: "Enter" })
    expect(onSubmit).not.toHaveBeenCalled()
    fireEvent.change(textarea, { target: { value: longText } })
    fireEvent.keyDown(textarea, { key: "Enter", shiftKey: true })
    expect(onSubmit).not.toHaveBeenCalled()
    fireEvent.keyDown(textarea, { key: "Enter" })
    expect(onSubmit).toHaveBeenCalledWith({ text: longText, model: "spark" })
  })

  it("while analyzing shows cancel instead of submit and blocks keyboard submit", async () => {
    const onSubmit = vi.fn()
    const onCancel = vi.fn()
    renderInput({ onSubmit, isAnalyzing: true, onCancel })
    const textarea = screen.getByLabelText("Text to analyze")
    fireEvent.change(textarea, { target: { value: longText } })
    fireEvent.keyDown(textarea, { key: "Enter" })
    expect(onSubmit).not.toHaveBeenCalled()
    expect(screen.queryByRole("button", { name: "Send message" })).toBeNull()
    await userEvent.click(screen.getByRole("button", { name: "Stop analysis" }))
    expect(onCancel).toHaveBeenCalledTimes(1)
  })

  it("analyzing without onCancel still renders submit (disabled)", () => {
    renderInput({ isAnalyzing: true })
    expect(screen.getByRole("button", { name: "Send message" })).toBeDisabled()
  })

  it("premium gating: Flare toggle only for premium usage and submits flare model when selected", async () => {
    mocks.premium = true
    const onSubmit = vi.fn()
    renderInput({ onSubmit })
    const toggle = screen.getByRole("button", { name: "Flare" })
    expect(toggle).toHaveAttribute("aria-pressed", "false")
    await userEvent.click(toggle)
    expect(toggle).toHaveAttribute("aria-pressed", "true")
    const textarea = screen.getByLabelText("Text to analyze")
    fireEvent.change(textarea, { target: { value: longText } })
    await userEvent.click(screen.getByRole("button", { name: "Send message" }))
    expect(onSubmit).toHaveBeenCalledWith({ text: longText, model: "flare" })
  })

  it("non-premium usage hides the Flare toggle entirely", () => {
    mocks.premium = false
    renderInput()
    expect(screen.queryByRole("button", { name: "Flare" })).toBeNull()
  })

  it("file upload extracts text into the textarea; pending disables attach", async () => {
    const gate = deferred<{ text: string }>()
    mocks.extract.mockReturnValue(gate.promise)
    const { container } = renderInput()
    const fileInput = container.querySelector<HTMLInputElement>('input[type="file"]')
    expect(fileInput).not.toBeNull()
    const file = new File(["hello"], "notes.txt", { type: "text/plain" })
    await userEvent.upload(fileInput as HTMLInputElement, file)
    expect(mocks.extract).toHaveBeenCalledWith(file, expect.anything())
    expect(screen.getByRole("button", { name: "Attach a document" })).toBeDisabled()
    gate.resolve({ text: "extracted-body " })
    const textarea = screen.getByLabelText("Text to analyze")
    await waitFor(() => expect(textarea).toHaveValue("extracted-body "))
  })

  it("extraction failure shows alert and typing clears it", async () => {
    mocks.extract.mockRejectedValue(new Error("extraction exploded"))
    const { container } = renderInput()
    const fileInput = container.querySelector<HTMLInputElement>('input[type="file"]') as HTMLInputElement
    await userEvent.upload(fileInput, new File(["x"], "bad.pdf", { type: "application/pdf" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("extraction exploded")
    await userEvent.type(screen.getByLabelText("Text to analyze"), "z")
    await waitFor(() => expect(screen.queryByRole("alert")).toBeNull())
  })

  it("uploading no file is a no-op", async () => {
    const { container } = renderInput()
    const fileInput = container.querySelector<HTMLInputElement>('input[type="file"]') as HTMLInputElement
    fireEvent.change(fileInput, { target: { files: null } })
    expect(mocks.extract).not.toHaveBeenCalled()
  })
})
