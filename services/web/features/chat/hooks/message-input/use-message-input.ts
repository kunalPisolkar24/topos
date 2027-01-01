import { useCallback, useRef, useState } from "react"
import type { ChangeEvent, KeyboardEvent } from "react"

import { MAX_TEXT_LENGTH, MIN_TEXT_LENGTH } from "@/features/chat/constants"
import type {
  UseMessageInputOptions,
  UseMessageInputReturn,
} from "@/features/chat/hooks/message-input/interfaces"
import { appendTextWithLimit } from "@/features/chat/utils/chat/append-text"
import { useDocumentExtraction } from "./use-document-extraction"
import { useModelSelection } from "./use-model-selection"
import { useTextareaAutosize } from "./use-textarea-autosize"

export function useMessageInput(
  options?: UseMessageInputOptions
): UseMessageInputReturn {
  const [value, setValue] = useState("")
  const modelSelection = useModelSelection()
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  useTextareaAutosize(textareaRef, value)

  const appendExtractedText = useCallback((text: string) => {
    setValue((current) => appendTextWithLimit(current, text, MAX_TEXT_LENGTH))
  }, [])

  const extraction = useDocumentExtraction({ onTextExtracted: appendExtractedText })

  const canSubmit =
    value.length >= MIN_TEXT_LENGTH && !extraction.isExtracting && !options?.isAnalyzing

  function handleChange(event: ChangeEvent<HTMLTextAreaElement>) {
    extraction.clearError()
    setValue(event.target.value)
  }

  function handleSubmit() {
    if (!canSubmit) return

    options?.onSubmit?.({ text: value, model: modelSelection.model })

    setValue("")
    textareaRef.current?.focus()
  }

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key !== "Enter" || event.shiftKey || event.nativeEvent.isComposing) return
    if (!canSubmit) return

    event.preventDefault()
    handleSubmit()
  }

  return {
    value,
    canSubmit,
    canUseFlare: modelSelection.canUseFlare,
    isFlareSelected: modelSelection.isFlareSelected,
    toggleFlare: modelSelection.toggleFlare,
    textareaRef,
    fileInputRef: extraction.fileInputRef,
    isExtracting: extraction.isExtracting,
    extractionError: extraction.error,
    openFilePicker: extraction.openFilePicker,
    handleFileChange: extraction.handleFileChange,
    handleChange,
    handleKeyDown,
    handleSubmit,
  }
}
