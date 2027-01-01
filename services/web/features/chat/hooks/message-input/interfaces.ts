import type { ChangeEvent, KeyboardEvent, RefObject } from "react"

import type { MessageSubmission } from "@/features/chat/interfaces"
import type { ChatModel } from "@/features/chat/types"

export interface UseMessageInputOptions {
  onSubmit?: (submission: MessageSubmission) => void
  isAnalyzing?: boolean
}

export interface UseMessageInputReturn {
  value: string
  canSubmit: boolean
  canUseFlare: boolean
  isFlareSelected: boolean
  toggleFlare: () => void
  textareaRef: RefObject<HTMLTextAreaElement | null>
  fileInputRef: RefObject<HTMLInputElement | null>
  isExtracting: boolean
  extractionError: string | null
  openFilePicker: () => void
  handleFileChange: (event: ChangeEvent<HTMLInputElement>) => void
  handleChange: (event: ChangeEvent<HTMLTextAreaElement>) => void
  handleKeyDown: (event: KeyboardEvent<HTMLTextAreaElement>) => void
  handleSubmit: () => void
}

export interface UseDocumentExtractionOptions {
  onTextExtracted: (text: string) => void
}

export interface UseDocumentExtractionReturn {
  fileInputRef: RefObject<HTMLInputElement | null>
  isExtracting: boolean
  error: string | null
  openFilePicker: () => void
  handleFileChange: (event: ChangeEvent<HTMLInputElement>) => void
  clearError: () => void
}

export interface UseModelSelectionReturn {
  isFlareSelected: boolean
  toggleFlare: () => void
  canUseFlare: boolean
  model: ChatModel
}
