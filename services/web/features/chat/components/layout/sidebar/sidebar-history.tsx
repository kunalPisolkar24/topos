"use client"

import { ErrorPill } from "@/components/ui/error-pill"
import { CHAT_LIST_LOAD_ERROR_MESSAGE } from "@/features/chat/components/layout/constants"
import { useSidebarHistory } from "@/features/chat/hooks/layout/sidebar/use-sidebar-history"

import type { SidebarHistoryProps } from "./interfaces"
import { SidebarHistoryList } from "./sidebar-history-list"
import { SidebarHistorySkeleton } from "./sidebar-history-skeleton"

export function SidebarHistory({
  collapsed = false,
  onNavigate,
  onRenameRequest,
  onDeleteRequest,
}: SidebarHistoryProps) {
  const history = useSidebarHistory({ collapsed })

  if (collapsed) {
    return (
      <div className="scrollbar-subtle min-h-0 flex-1 overflow-y-auto overflow-x-hidden py-2">
        <div className="flex justify-center pt-2">
          <span className="h-px w-8 bg-border/60" />
        </div>
      </div>
    )
  }

  return (
    <div className="scrollbar-subtle min-h-0 flex-1 overflow-y-auto overflow-x-hidden py-2">
      <p className="whitespace-nowrap px-4 py-1 text-[11px] font-bold uppercase tracking-widest text-muted-foreground">
        Recent Chats
      </p>
      <nav aria-label="Recent chats" className="px-2 pt-1">
        {history.isPending ? (
          <SidebarHistorySkeleton />
        ) : history.loadError && history.chats.length === 0 ? (
          <ErrorPill onRetry={history.refetchChats} isRetrying={history.isRefetchingChats}>
            {CHAT_LIST_LOAD_ERROR_MESSAGE}
          </ErrorPill>
        ) : history.chats.length === 0 ? (
          <p className="px-3 py-1.5 text-sm text-muted-foreground">No chats yet</p>
        ) : (
          <SidebarHistoryList
            chats={history.chats}
            activeChatId={history.activeChatId}
            sentinelRef={history.sentinelRef}
            isLoadingOlder={history.isLoadingOlder}
            isLoadingOlderError={history.isLoadingOlderError}
            onLoadOlder={history.loadOlder}
            onNavigate={onNavigate}
            onRenameRequest={onRenameRequest}
            onDeleteRequest={onDeleteRequest}
          />
        )}
      </nav>
    </div>
  )
}
