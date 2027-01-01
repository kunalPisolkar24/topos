"use client"

import { useChatSession } from "@/features/chat/hooks/conversation/use-chat-session"
import { chatLoadErrorMessage } from "@/features/chat/components/chat-view/errors"

import { ChatEmptyState } from "../chat-empty-state"
import { MessageList } from "../message-list"
import { MessageInput } from "../message-input"
import { ChatLoadErrorState } from "./chat-load-error-state"
import { ChatLoadingState } from "./chat-loading-state"
import type { ChatViewProps } from "./interfaces"

export function ChatView({ chatId }: ChatViewProps) {
  const {
    messages,
    isPending,
    loadError,
    hasOlder,
    isLoadingOlder,
    loadOlder,
    isAnalyzing,
    submit,
    cancelAnalysis,
    retry,
  } = useChatSession({ chatId })

  return (
    <main className="flex min-h-0 flex-1 flex-col">
      {chatId && isPending ? (
        <ChatLoadingState />
      ) : chatId && loadError ? (
        <ChatLoadErrorState message={chatLoadErrorMessage(loadError)} />
      ) : messages.length === 0 ? (
        <ChatEmptyState />
      ) : (
        <div className="flex min-h-0 flex-1 flex-col">
          <MessageList
            messages={messages}
            onRetry={retry}
            isAnalyzing={isAnalyzing}
            hasOlder={hasOlder}
            isLoadingOlder={isLoadingOlder}
            onLoadOlder={loadOlder}
          />
        </div>
      )}
      <div className="shrink-0">
        <div className="ml-4 mr-2 max-w-3xl pb-4 sm:ml-6 sm:mr-4 sm:pb-6 lg:mx-auto lg:max-w-204">
          <MessageInput onSubmit={submit} isAnalyzing={isAnalyzing} onCancel={cancelAnalysis} />
        </div>
      </div>
    </main>
  )
}
