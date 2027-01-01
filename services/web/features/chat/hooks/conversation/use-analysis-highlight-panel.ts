"use client"

import { useMemo, useState } from "react"

import { COLLAPSE_THRESHOLD } from "@/features/chat/hooks/constants"
import type {
  UseAnalysisHighlightPanelOptions,
  UseAnalysisHighlightPanelReturn,
} from "@/features/chat/hooks/conversation/interfaces"
import { buildHighlightedTextSegments } from "@/features/chat/utils/analysis/highlighted-text"

export function useAnalysisHighlightPanel({
  sourceText,
  highlights,
}: UseAnalysisHighlightPanelOptions): UseAnalysisHighlightPanelReturn {
  const canCollapse = sourceText.length > COLLAPSE_THRESHOLD
  const [isExpanded, setIsExpanded] = useState(!canCollapse)

  const segments = useMemo(
    () => buildHighlightedTextSegments(sourceText, highlights),
    [sourceText, highlights],
  )

  function toggleExpanded() {
    setIsExpanded((current) => !current)
  }

  return {
    segments,
    isEmpty: !sourceText || highlights.length === 0 || segments.length === 0,
    canCollapse,
    isExpanded,
    isCollapsed: canCollapse && !isExpanded,
    toggleExpanded,
  }
}
