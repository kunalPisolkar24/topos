"use client"

import { useEffect } from "react"

import type { UseSidebarReturn } from "@/features/chat/hooks/layout/sidebar/interfaces"
import { useChatSidebarActions } from "@/features/chat/hooks/layout/sidebar/use-chat-sidebar-actions"
import { useSidebarStore } from "@/features/chat/stores/sidebar-store"

export function useSidebar(): UseSidebarReturn {
  const isOpen = useSidebarStore((state) => state.isOpen)
  const toggle = useSidebarStore((state) => state.toggle)
  const { chatActions, openNewChat } = useChatSidebarActions()

  useEffect(() => {
    void useSidebarStore.persist.rehydrate()
  }, [])

  return { isOpen, collapsed: !isOpen, toggle, chatActions, openNewChat }
}
