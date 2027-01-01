"use client"

import { memo } from "react"
import {
  ChevronsLeftRightIcon,
  ChevronsRightLeftIcon,
  HighlighterIcon,
} from "lucide-react"

import { Button } from "@/components/ui/button"
import { GlassPanel } from "@/components/ui/glass-panel"
import { IconTile } from "@/components/ui/icon-tile"
import { cn } from "@/lib/utils"

import { PanelHairline } from "@/features/chat/components/panel-hairline"
import { useAnalysisHighlightPanel } from "@/features/chat/hooks/conversation/use-analysis-highlight-panel"

import { HighlightedSegment } from "./highlighted-segment"
import type { AnalysisHighlightPanelProps } from "./interfaces"

export const AnalysisHighlightPanel = memo(function AnalysisHighlightPanel({
  sourceText,
  highlights,
}: AnalysisHighlightPanelProps) {
  const { segments, isEmpty, canCollapse, isExpanded, isCollapsed, toggleExpanded } =
    useAnalysisHighlightPanel({ sourceText, highlights })

  if (isEmpty) {
    return null
  }

  return (
    <GlassPanel
      elevated
      tinted
      panel
      className="relative w-full max-w-188 overflow-hidden"
    >
      <PanelHairline />
      <div className="flex flex-col gap-4 px-2 py-4">
        <div className="flex items-center gap-3">
          <IconTile icon={HighlighterIcon} tone="purple" size="sm" bordered />
          <h3 className="text-xl leading-none font-medium tracking-normal">
            Passage Breakdown
          </h3>
        </div>

        <div
          className={cn(
            "relative rounded-xl border border-black/5 bg-muted/50 p-4 dark:border-white/10",
            isCollapsed && "max-h-64 overflow-hidden"
          )}
        >
          <p
            className={cn(
              "font-editorial text-[15px] leading-7 break-words whitespace-pre-wrap text-foreground",
              isCollapsed && "text-fade-bottom"
            )}
          >
            {segments.map((segment, index) => (
              <HighlightedSegment key={index} segment={segment} />
            ))}
          </p>
        </div>

        {canCollapse ? (
          <Button
            type="button"
            variant="glass"
            size="sm"
            aria-expanded={isExpanded}
            onClick={toggleExpanded}
            className="w-fit"
          >
            {isExpanded ? (
              <ChevronsRightLeftIcon className="size-4 rotate-90" aria-hidden="true" />
            ) : (
              <ChevronsLeftRightIcon className="size-4 rotate-90" aria-hidden="true" />
            )}
            {isExpanded ? "Collapse" : "Expand"}
          </Button>
        ) : null}
      </div>
    </GlassPanel>
  )
})
