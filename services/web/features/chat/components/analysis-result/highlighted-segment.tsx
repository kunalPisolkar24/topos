import { memo } from "react"

import { cn } from "@/lib/utils"

import { formatPercentage } from "@/features/chat/utils/formatting"

import type { HighlightedSegmentProps } from "./interfaces"

export const HighlightedSegment = memo(function HighlightedSegment({
  segment,
}: HighlightedSegmentProps) {
  if (segment.tone === "plain") {
    return <span>{segment.text}</span>
  }

  const isAI = segment.tone === "AI"

  return (
    <span
      title={`AI confidence ${formatPercentage(segment.aiConfidence ?? 0)}`}
      className={cn(
        "box-decoration-clone rounded-md py-0.5",
        isAI
          ? "bg-purple-500/20 text-purple-700 dark:text-purple-300"
          : "bg-emerald-500/20 text-emerald-700 dark:text-emerald-300"
      )}
    >
      {segment.text}
    </span>
  )
})
