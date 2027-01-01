import type { Dispatch, RefObject, SetStateAction } from "react"

import type { UseChatActionsReturn } from "@/features/chat/hooks/actions/interfaces"
import type { OpenNewChatHandler } from "@/features/chat/hooks/layout/sidebar/types"
import type { ChatSummary } from "@/lib/users/types"

export interface UseChatListReturn {
  chats: ChatSummary[]
  isPending: boolean
  loadError: Error | null
  hasOlder: boolean
  isLoadingOlder: boolean
  isLoadingOlderError: boolean
  loadOlder: () => void
  refetchChats: () => void
  isRefetchingChats: boolean
}

export interface UseOpenNewChatOptions {
  onNavigate?: () => void
}

export interface UseSidebarHistoryOptions {
  collapsed?: boolean
}

export interface UseSidebarHistoryReturn {
  chats: ChatSummary[]
  isPending: boolean
  loadError: Error | null
  isLoadingOlder: boolean
  isLoadingOlderError: boolean
  loadOlder: () => void
  refetchChats: () => void
  isRefetchingChats: boolean
  activeChatId: string | null
  sentinelRef: RefObject<HTMLDivElement | null>
}

export interface UseChatSidebarActionsOptions {
  onNavigate?: () => void
}

export interface UseChatSidebarActionsReturn {
  chatActions: UseChatActionsReturn
  openNewChat: OpenNewChatHandler
}

export interface UseSidebarReturn {
  isOpen: boolean
  collapsed: boolean
  toggle: () => void
  chatActions: UseChatActionsReturn
  openNewChat: OpenNewChatHandler
}

export interface UseMobileSidebarReturn {
  open: boolean
  setOpen: Dispatch<SetStateAction<boolean>>
  close: () => void
  chatActions: UseChatActionsReturn
  openNewChat: OpenNewChatHandler
  handleRenameRequest: (chat: ChatSummary) => void
}
