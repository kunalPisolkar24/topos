import type { RefObject } from "react"

import type { ChatSummary } from "@/lib/users/types"

export interface SidebarHeaderProps {
  collapsed?: boolean
  onToggle?: () => void
}

export interface SidebarActionsProps {
  collapsed?: boolean
  onNewChat: () => void
}

export interface SidebarCollapseToggleProps {
  collapsed: boolean
  onToggle: () => void
}

export interface SidebarFooterProps {
  collapsed?: boolean
  onNavigate?: () => void
}

export interface SidebarHistoryProps {
  collapsed?: boolean
  onNavigate?: () => void
  onRenameRequest: (chat: ChatSummary) => void
  onDeleteRequest: (chat: ChatSummary) => void
}

export interface SidebarHistoryListProps {
  chats: ChatSummary[]
  activeChatId: string | null
  sentinelRef: RefObject<HTMLDivElement | null>
  isLoadingOlder: boolean
  isLoadingOlderError: boolean
  onLoadOlder: () => void
  onNavigate?: () => void
  onRenameRequest: (chat: ChatSummary) => void
  onDeleteRequest: (chat: ChatSummary) => void
}

export interface SidebarHistoryItemProps {
  chat: ChatSummary
  isActive: boolean
  onNavigate?: () => void
  onRenameRequest: (chat: ChatSummary) => void
  onDeleteRequest: (chat: ChatSummary) => void
}

export interface SidebarHistoryItemMenuProps {
  title: string
  isActive: boolean
  onRename: () => void
  onDelete: () => void
}
