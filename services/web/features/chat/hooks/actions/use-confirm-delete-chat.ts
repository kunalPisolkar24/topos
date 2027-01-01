"use client"

import { useCallback } from "react"

import { usePathname, useRouter } from "next/navigation"

import { CHAT_ROUTE } from "@/features/chat/constants"
import type {
  UseConfirmDeleteChatOptions,
  UseConfirmDeleteChatReturn,
} from "@/features/chat/hooks/actions/interfaces"
import { isActiveChatRoute } from "@/features/chat/utils/chat/chat-route"

export function useConfirmDeleteChat({
  actionTarget,
  deleteChat,
  closeDialogs,
  onNavigate,
}: UseConfirmDeleteChatOptions): UseConfirmDeleteChatReturn {
  const pathname = usePathname()
  const router = useRouter()

  const confirmDelete = useCallback(() => {
    if (actionTarget?.kind !== "delete") return

    const chatId = actionTarget.chat.id
    const wasActive = isActiveChatRoute(pathname, chatId)

    void (async () => {
      try {
        await deleteChat(chatId)
      } catch {
        return
      }

      closeDialogs()
      if (wasActive) {
        onNavigate?.()
        router.replace(CHAT_ROUTE)
      }
    })()
  }, [actionTarget, deleteChat, closeDialogs, onNavigate, pathname, router])

  return { confirmDelete }
}
