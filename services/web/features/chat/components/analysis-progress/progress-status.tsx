import { memo } from "react"

import { progressStatusText } from "@/features/chat/utils/analysis/progress-status-text"

import type { ProgressStatusProps } from "./interfaces"

export const ProgressStatus = memo(function ProgressStatus({ progress }: ProgressStatusProps) {
  return (
    <p className="text-sm text-muted-foreground">
      {progressStatusText(progress.processedChunks, progress.totalChunks)}
    </p>
  )
})
