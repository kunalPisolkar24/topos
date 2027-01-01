import type { ChangeEvent, FocusEvent, FormEvent } from "react"

import type { ChatActionKind } from "@/features/chat/hooks/actions/types"
import type { ChatSummary } from "@/lib/users/types"

export interface RenameChatInput {
  chatId: string
  title: string
}

export interface UseRenameChatReturn {
  renameChat: (input: RenameChatInput) => Promise<ChatSummary>
  isPending: boolean
  errorMessage: string | null
  reset: () => void
}

export interface UseDeleteChatReturn {
  deleteChat: (chatId: string) => Promise<void>
  isPending: boolean
  errorMessage: string | null
  reset: () => void
}

export interface ChatActionTarget {
  chat: ChatSummary
  kind: ChatActionKind
}

export interface UseConfirmDeleteChatOptions {
  actionTarget: ChatActionTarget | null
  deleteChat: (chatId: string) => Promise<void>
  closeDialogs: () => void
  onNavigate?: () => void
}

export interface UseConfirmDeleteChatReturn {
  confirmDelete: () => void
}

export interface UseChatActionsOptions {
  onNavigate?: () => void
}

export interface UseChatActionsReturn {
  actionTarget: ChatActionTarget | null
  openRename: (chat: ChatSummary) => void
  openDelete: (chat: ChatSummary) => void
  closeDialogs: () => void
  submitRename: (title: string) => void
  confirmDelete: () => void
  renamePending: boolean
  renameErrorMessage: string | null
  deletePending: boolean
  deleteErrorMessage: string | null
}

export interface UseRenameChatDialogOptions {
  chat: ChatSummary
  isPending: boolean
  onClose: () => void
  onSubmit: (title: string) => void
}

export interface UseRenameChatDialogReturn {
  isMobile: boolean
  draftTitle: string
  titleCount: number
  canSubmit: boolean
  handleTitleChange: (event: ChangeEvent<HTMLInputElement>) => void
  handleTitleFocus: (event: FocusEvent<HTMLInputElement>) => void
  handleSubmit: (event: FormEvent<HTMLFormElement>) => void
  handleOpenChange: (open: boolean) => void
}

export interface UseDialogOpenChangeOptions {
  isPending: boolean
  onClose: () => void
}

export interface UseDialogOpenChangeReturn {
  handleOpenChange: (open: boolean) => void
}

export interface UseDeleteChatDialogOptions {
  isPending: boolean
  onClose: () => void
}

export interface UseDeleteChatDialogReturn {
  isMobile: boolean
  handleOpenChange: (open: boolean) => void
}
