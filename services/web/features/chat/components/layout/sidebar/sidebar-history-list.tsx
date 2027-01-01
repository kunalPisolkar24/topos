"use client"

import { ErrorPill } from "@/components/ui/error-pill"
import { OLDER_CHATS_LOAD_ERROR_MESSAGE } from "@/features/chat/components/layout/constants"
import { LoadingOlderRow } from "@/features/chat/components/loading-older-row"

import type { SidebarHistoryListProps } from "./interfaces"
import { SidebarHistoryItem } from "./sidebar-history-item"

export function SidebarHistoryList({
  chats,
  activeChatId,
  sentinelRef,
  isLoadingOlder,
  isLoadingOlderError,
  onLoadOlder,
  onNavigate,
  onRenameRequest,
  onDeleteRequest,
}: SidebarHistoryListProps) {
  return (
    <>
      <ul className="flex flex-col gap-0.5">
        {chats.map((chat) => (
          <li key={chat.id}>
            <SidebarHistoryItem
              chat={chat}
              isActive={chat.id === activeChatId}
              onNavigate={onNavigate}
              onRenameRequest={onRenameRequest}
              onDeleteRequest={onDeleteRequest}
            />
          </li>
        ))}
      </ul>
      <div ref={sentinelRef} aria-hidden="true" className="h-1 shrink-0" />
      {isLoadingOlder ? <LoadingOlderRow label="Loading older chats…" /> : null}
      {isLoadingOlderError && !isLoadingOlder ? (
        <ErrorPill className="mt-2" onRetry={onLoadOlder} isRetrying={isLoadingOlder}>
          {OLDER_CHATS_LOAD_ERROR_MESSAGE}
        </ErrorPill>
      ) : null}
    </>
  )
}
