import type { ChatMessage } from "@/features/chat/interfaces"

export interface MessageListProps {
  messages: ChatMessage[]
  onRetry?: (messageId: string) => void
  isAnalyzing?: boolean
  hasOlder?: boolean
  isLoadingOlder?: boolean
  onLoadOlder?: () => void
}

export interface MessageItemProps {
  message: ChatMessage
  sourceText?: string
  onRetry?: () => void
  isRetryDisabled?: boolean
}

export interface UserMessageBubbleProps {
  content: string
}
