"use client"

import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from "@/components/ui/message-scroller"
import { LoadingOlderRow } from "@/features/chat/components/loading-older-row"
import { useMessageList } from "@/features/chat/hooks/conversation/use-message-list"

import { SCROLL_PREVIOUS_ITEM_PEEK } from "./constants"
import type { MessageListProps } from "./interfaces"
import { MessageItem } from "./message-item"

export function MessageList({
  messages,
  onRetry,
  isAnalyzing = false,
  hasOlder = false,
  isLoadingOlder = false,
  onLoadOlder,
}: MessageListProps) {
  const { sentinelRef, sourceTextFor, retryHandlerFor } = useMessageList({
    messages,
    onRetry,
    isAnalyzing,
    hasOlder,
    isLoadingOlder,
    onLoadOlder,
  })
  return (
    <MessageScrollerProvider
      autoScroll
      defaultScrollPosition="last-anchor"
      scrollPreviousItemPeek={SCROLL_PREVIOUS_ITEM_PEEK}
    >
      <MessageScroller>
        <MessageScrollerViewport>
          <MessageScrollerContent className="mx-4 mt-4 mb-4 max-w-3xl sm:mx-6 sm:mt-6 sm:mb-6 lg:mx-auto">
            <div ref={sentinelRef} aria-hidden="true" className="h-1 shrink-0" />
            {isLoadingOlder ? <LoadingOlderRow label="Loading older messages…" /> : null}
            {messages.map((message) => (
              <MessageScrollerItem
                key={message.id}
                messageId={message.id}
                scrollAnchor={message.role === "user"}
              >
                <MessageItem
                  message={message}
                  sourceText={sourceTextFor(message.sourceMessageId)}
                  onRetry={retryHandlerFor(message)}
                  isRetryDisabled={isAnalyzing}
                />
              </MessageScrollerItem>
            ))}
          </MessageScrollerContent>
        </MessageScrollerViewport>
        <MessageScrollerButton />
      </MessageScroller>
    </MessageScrollerProvider>
  )
}
