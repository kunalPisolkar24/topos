import { memo } from "react"

import { AnalysisErrorCard, AnalysisProgressCard } from "../analysis-progress"
import { AnalysisResultView } from "../analysis-result"
import type { MessageItemProps } from "./interfaces"
import { UserMessageBubble } from "./user-message-bubble"

export const MessageItem = memo(function MessageItem({
  message,
  sourceText,
  onRetry,
  isRetryDisabled = false,
}: MessageItemProps) {
  if (message.role === "user") {
    return <UserMessageBubble content={message.content} />
  }

  if (message.status === "running" && message.progress) {
    return <AnalysisProgressCard progress={message.progress} />
  }

  if (message.status === "failed" || message.status === "cancelled") {
    return (
      <AnalysisErrorCard
        status={message.status}
        error={message.error}
        errorKind={message.errorKind}
        onRetry={onRetry}
        isRetryDisabled={isRetryDisabled}
      />
    )
  }

  if (!message.analysis) return null

  return <AnalysisResultView result={message.analysis} sourceText={sourceText ?? ""} />
})
