import type { UseChatActionsReturn } from "@/features/chat/hooks/actions/interfaces"
import type { ChatSummary } from "@/lib/users/types"

export interface ChatActionDialogsProps {
  actions: UseChatActionsReturn
}

export interface RenameChatDialogProps {
  chat: ChatSummary
  isPending: boolean
  errorMessage: string | null
  onClose: () => void
  onSubmit: (title: string) => void
}

export interface DeleteChatDialogProps {
  chat: ChatSummary
  isPending: boolean
  errorMessage: string | null
  onClose: () => void
  onConfirm: () => void
}

export interface DialogErrorProps {
  message: string | null
  isMobile: boolean
}
