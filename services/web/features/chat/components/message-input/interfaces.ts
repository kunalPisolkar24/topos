import type { MessageSubmission } from "@/features/chat/interfaces"

export interface MessageInputProps {
  onSubmit?: (submission: MessageSubmission) => void
  isAnalyzing?: boolean
  onCancel?: () => void
}

export interface AttachmentButtonProps {
  isExtracting: boolean
  disabled: boolean
  onClick: () => void
}

export interface SubmitButtonProps {
  disabled: boolean
  onClick: () => void
}

export interface CancelButtonProps {
  onClick: () => void
}

export interface ModelToggleButtonProps {
  isFlareSelected: boolean
  onToggle: () => void
}
