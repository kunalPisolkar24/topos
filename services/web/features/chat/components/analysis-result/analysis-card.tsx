import { memo } from "react"

import { GlassPanel } from "@/components/ui/glass-panel"
import { IconTile } from "@/components/ui/icon-tile"

import { PanelHairline } from "@/features/chat/components/panel-hairline"
import { getModelDisplayName } from "../../utils/formatting"
import { MODEL_PRESENTATION } from "./constants"
import type { AnalysisCardProps } from "./interfaces"
import { ScoreMeter } from "./score-meter"
import { VerdictChip } from "./verdict-chip"

export const AnalysisCard = memo(function AnalysisCard({ result }: AnalysisCardProps) {
  const presentation = MODEL_PRESENTATION[result.model]

  return (
    <GlassPanel
      elevated
      tinted
      panel
      className="relative w-full max-w-sm overflow-hidden"
    >
      <PanelHairline />
      <div className="flex flex-col gap-4 px-4 py-4 sm:px-5">
        <div className="flex items-center justify-between gap-3">
          <div className="flex min-w-0 items-center gap-3">
            <IconTile
              icon={presentation.icon}
              tone={presentation.tone}
              size="sm"
              bordered
            />
            <span className="truncate font-display text-lg leading-none font-medium tracking-wide uppercase">
              {getModelDisplayName(result.model)}
            </span>
          </div>
          <VerdictChip label={result.label} />
        </div>
        <ScoreMeter scores={result.scores} />
      </div>
    </GlassPanel>
  )
})
