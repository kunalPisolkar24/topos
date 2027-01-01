import { memo } from "react"

import { GlassPanel } from "@/components/ui/glass-panel"

import { PanelHairline } from "@/features/chat/components/panel-hairline"

import type { AnalysisProgressCardProps } from "./interfaces"
import { ProgressHeader } from "./progress-header"
import { ProgressMeter } from "./progress-meter"
import { ProgressStatus } from "./progress-status"

export const AnalysisProgressCard = memo(function AnalysisProgressCard({
  progress,
}: AnalysisProgressCardProps) {
  return (
    <div className="flex w-4/5 flex-col items-start gap-4 max-lg:ml-5">
      <GlassPanel
        elevated
        tinted
        panel
        role="status"
        aria-live="polite"
        aria-label="Analysis in progress"
        className="relative w-full max-w-sm overflow-hidden"
      >
        <PanelHairline />
        <div className="flex flex-col gap-4 px-4 py-4 sm:px-5">
          <ProgressHeader model={progress.model} />
          <ProgressMeter
            processedChunks={progress.processedChunks}
            totalChunks={progress.totalChunks}
          />
          <ProgressStatus progress={progress} />
        </div>
      </GlassPanel>
    </div>
  )
})
