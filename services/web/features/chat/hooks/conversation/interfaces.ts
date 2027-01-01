import type { RefObject } from "react"

import type {
  AnalysisHighlightSpan,
  ChatMessage,
  HighlightedTextSegment,
  MessageSubmission,
} from "@/features/chat/interfaces"
import type { RunAnalysisFor, UpdateChatMessage } from "@/features/chat/hooks/conversation/types"
import type { AnalysisStreamEvent, StreamAnalysisInput } from "@/features/chat/services/analysis/types"

export interface UseAnalysisStreamReturn {
  isRunning: boolean
  run: (
    submission: StreamAnalysisInput,
    onEvent: (event: AnalysisStreamEvent) => void
  ) => Promise<boolean>
  cancel: () => void
}

export interface UseConversationMessagesReturn {
  messages: ChatMessage[]
  localMessagesRef: RefObject<ChatMessage[]>
  appendMessages: (newMessages: ChatMessage[]) => void
  updateMessage: UpdateChatMessage
  seedChat: (chatId: string, messages: ChatMessage[]) => void
  resetLocalMessages: () => void
  isPending: boolean
  loadError: Error | null
  hasOlder: boolean
  isLoadingOlder: boolean
  loadOlder: () => void
}

export interface UseRunAnalysisOptions {
  run: UseAnalysisStreamReturn["run"]
  updateMessage: UpdateChatMessage
  acceptChatId: (chatId: string) => void
}

export interface UseRunAnalysisReturn {
  runFor: RunAnalysisFor
}

export interface UseSubmitMessageOptions {
  isRunning: boolean
  effectiveChatId?: string
  acceptedChatIdRef: RefObject<string | undefined>
  localMessagesRef: RefObject<ChatMessage[]>
  appendMessages: (newMessages: ChatMessage[]) => void
  seedChat: (chatId: string, messages: ChatMessage[]) => void
  runFor: RunAnalysisFor
}

export interface UseSubmitMessageReturn {
  submit: (submission: MessageSubmission) => void
}

export interface UseRetryMessageOptions {
  isRunning: boolean
  messages: ChatMessage[]
  effectiveChatId?: string
  updateMessage: UpdateChatMessage
  runFor: RunAnalysisFor
}

export interface UseRetryMessageReturn {
  retry: (messageId: string) => void
}

export interface UseChatSessionOptions {
  chatId?: string
}

export interface UseLocalMessagesReturn {
  messages: ChatMessage[]
  messagesRef: RefObject<ChatMessage[]>
  appendMessages: (newMessages: ChatMessage[]) => void
  updateMessage: (messageId: string, update: (message: ChatMessage) => ChatMessage) => void
  reset: () => void
}

export interface UseAcceptedChatIdReturn {
  acceptedChatId?: string
  acceptedChatIdRef: RefObject<string | undefined>
  effectiveChatId?: string
  accept: (chatId: string) => void
  reset: () => void
}

export interface UseChatHistoryCacheReturn {
  appendMessages: (chatId: string, newMessages: ChatMessage[]) => void
  updateMessage: (
    chatId: string,
    messageId: string,
    update: (message: ChatMessage) => ChatMessage,
  ) => void
  seedChat: (chatId: string, messages: ChatMessage[]) => void
}

export interface UseChatHistoryReturn {
  messages: ChatMessage[]
  isPending: boolean
  loadError: Error | null
  hasOlder: boolean
  isLoadingOlder: boolean
  loadOlder: () => void
}

export interface UseChatSessionReturn {
  messages: ChatMessage[]
  chatId?: string
  isPending: boolean
  loadError: Error | null
  hasOlder: boolean
  isLoadingOlder: boolean
  loadOlder: () => void
  isAnalyzing: boolean
  submit: (submission: MessageSubmission) => void
  cancelAnalysis: () => void
  retry: (messageId: string) => void
}

export interface UseMessageListOptions {
  messages: ChatMessage[]
  onRetry?: (messageId: string) => void
  isAnalyzing?: boolean
  hasOlder?: boolean
  isLoadingOlder?: boolean
  onLoadOlder?: () => void
}

export interface UseMessageListReturn {
  sentinelRef: RefObject<HTMLDivElement | null>
  sourceTextFor: (sourceMessageId?: string) => string | undefined
  retryHandlerFor: (message: ChatMessage) => (() => void) | undefined
}

export interface UseAnalysisHighlightPanelOptions {
  sourceText: string
  highlights: AnalysisHighlightSpan[]
}

export interface UseAnalysisHighlightPanelReturn {
  segments: HighlightedTextSegment[]
  isEmpty: boolean
  canCollapse: boolean
  isExpanded: boolean
  isCollapsed: boolean
  toggleExpanded: () => void
}
