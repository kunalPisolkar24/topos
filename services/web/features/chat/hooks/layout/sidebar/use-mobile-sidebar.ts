"use client"

import { useCallback, useState } from "react"

import type { UseMobileSidebarReturn } from "@/features/chat/hooks/layout/sidebar/interfaces"
import { useChatSidebarActions } from "@/features/chat/hooks/layout/sidebar/use-chat-sidebar-actions"
import type { ChatSummary } from "@/lib/users/types"

export function useMobileSidebar(): UseMobileSidebarReturn {
  const [open, setOpen] = useState(false)
  const close = useCallback(() => setOpen(false), [])
  const { chatActions, openNewChat } = useChatSidebarActions({ onNavigate: close })

  const { openRename } = chatActions
  const handleRenameRequest = useCallback(
    (chat: ChatSummary) => {
      close()
      openRename(chat)
    },
    [close, openRename],
  )

  return { open, setOpen, close, chatActions, openNewChat, handleRenameRequest }
}
