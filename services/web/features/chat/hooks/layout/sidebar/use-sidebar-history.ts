"use client"

import { usePathname } from "next/navigation"

import type {
  UseSidebarHistoryOptions,
  UseSidebarHistoryReturn,
} from "@/features/chat/hooks/layout/sidebar/interfaces"
import { useChatList } from "@/features/chat/hooks/layout/sidebar/use-chat-list"
import { useLoadOlderSentinel } from "@/features/chat/hooks/use-load-older-sentinel"
import { isActiveChatRoute } from "@/features/chat/utils/chat/chat-route"

export function useSidebarHistory(
  options?: UseSidebarHistoryOptions,
): UseSidebarHistoryReturn {
  const collapsed = options?.collapsed ?? false
  const pathname = usePathname()
  const {
    chats,
    isPending,
    loadError,
    hasOlder,
    isLoadingOlder,
    isLoadingOlderError,
    loadOlder,
    refetchChats,
    isRefetchingChats,
  } = useChatList()

  const sentinelRef = useLoadOlderSentinel({
    enabled: !collapsed && hasOlder && !isLoadingOlder && !isLoadingOlderError,
    onLoadOlder: loadOlder,
  })

  const activeChatId =
    chats.find((chat) => isActiveChatRoute(pathname, chat.id))?.id ?? null

  return {
    chats,
    isPending,
    loadError,
    isLoadingOlder,
    isLoadingOlderError,
    loadOlder,
    refetchChats,
    isRefetchingChats,
    activeChatId,
    sentinelRef,
  }
}
