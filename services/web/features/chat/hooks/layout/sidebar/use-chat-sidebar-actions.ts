"use client"

import { useChatActions } from "@/features/chat/hooks/actions/use-chat-actions"
import type {
  UseChatSidebarActionsOptions,
  UseChatSidebarActionsReturn,
} from "@/features/chat/hooks/layout/sidebar/interfaces"
import { useOpenNewChat } from "@/features/chat/hooks/layout/sidebar/use-open-new-chat"

export function useChatSidebarActions(
  options?: UseChatSidebarActionsOptions,
): UseChatSidebarActionsReturn {
  const chatActions = useChatActions({ onNavigate: options?.onNavigate })
  const openNewChat = useOpenNewChat({ onNavigate: options?.onNavigate })

  return { chatActions, openNewChat }
}
