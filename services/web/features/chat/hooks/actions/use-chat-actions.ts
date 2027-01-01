"use client"

import { useCallback, useState } from "react"

import type {
  ChatActionTarget,
  UseChatActionsOptions,
  UseChatActionsReturn,
} from "@/features/chat/hooks/actions/interfaces"
import type { ChatSummary } from "@/lib/users/types"
import { useConfirmDeleteChat } from "./use-confirm-delete-chat"
import { useDeleteChat } from "./use-delete-chat"
import { useRenameChat } from "./use-rename-chat"

export function useChatActions(
  options?: UseChatActionsOptions,
): UseChatActionsReturn {
  const {
    renameChat,
    isPending: renamePending,
    errorMessage: renameErrorMessage,
    reset: resetRename,
  } = useRenameChat()
  const {
    deleteChat,
    isPending: deletePending,
    errorMessage: deleteErrorMessage,
    reset: resetDelete,
  } = useDeleteChat()
  const [actionTarget, setActionTarget] = useState<ChatActionTarget | null>(null)

  const closeDialogs = useCallback(() => {
    setActionTarget(null)
    resetRename()
    resetDelete()
  }, [resetRename, resetDelete])

  const openRename = useCallback((chat: ChatSummary) => {
    setActionTarget({ chat, kind: "rename" })
  }, [])

  const openDelete = useCallback((chat: ChatSummary) => {
    setActionTarget({ chat, kind: "delete" })
  }, [])

  const submitRename = useCallback(
    (title: string) => {
      if (actionTarget?.kind !== "rename") return

      void (async () => {
        try {
          await renameChat({ chatId: actionTarget.chat.id, title })
          closeDialogs()
        } catch {
          // The leaf hook owns the error message; the dialog stays open to show it.
        }
      })()
    },
    [actionTarget, renameChat, closeDialogs],
  )

  const { confirmDelete } = useConfirmDeleteChat({
    actionTarget,
    deleteChat,
    closeDialogs,
    onNavigate: options?.onNavigate,
  })

  return {
    actionTarget,
    openRename,
    openDelete,
    closeDialogs,
    submitRename,
    confirmDelete,
    renamePending,
    renameErrorMessage,
    deletePending,
    deleteErrorMessage,
  }
}
