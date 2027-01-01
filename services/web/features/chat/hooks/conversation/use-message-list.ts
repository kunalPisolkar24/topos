"use client"

import { useCallback, useMemo } from "react"

import type { ChatMessage } from "@/features/chat/interfaces"
import type {
  UseMessageListOptions,
  UseMessageListReturn,
} from "@/features/chat/hooks/conversation/interfaces"
import { useLoadOlderSentinel } from "@/features/chat/hooks/use-load-older-sentinel"
import { buildMessageContentById } from "@/features/chat/utils/chat/message-content-by-id"

export function useMessageList({
  messages,
  onRetry,
  hasOlder = false,
  isLoadingOlder = false,
  onLoadOlder,
}: UseMessageListOptions): UseMessageListReturn {
  const sentinelRef = useLoadOlderSentinel({
    enabled: hasOlder && !isLoadingOlder,
    onLoadOlder,
  })
  const contentById = useMemo(() => buildMessageContentById(messages), [messages])

  const sourceTextFor = useCallback(
    (sourceMessageId?: string) =>
      sourceMessageId ? contentById.get(sourceMessageId) : undefined,
    [contentById],
  )

  const retryHandlerFor = useCallback(
    (message: ChatMessage) =>
      onRetry && (message.status === "failed" || message.status === "cancelled")
        ? () => onRetry(message.id)
        : undefined,
    [onRetry],
  )

  return { sentinelRef, sourceTextFor, retryHandlerFor }
}
