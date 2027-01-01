import { memo } from "react"

import { IconTile } from "@/components/ui/icon-tile"

import { MODEL_PRESENTATION } from "../analysis-result/constants"
import { getModelDisplayName } from "../../utils/formatting"
import type { ProgressHeaderProps } from "./interfaces"

export const ProgressHeader = memo(function ProgressHeader({ model }: ProgressHeaderProps) {
  const presentation = MODEL_PRESENTATION[model]

  return (
    <div className="flex items-center gap-3">
      <IconTile icon={presentation.icon} tone={presentation.tone} size="sm" bordered />
      <span className="font-display text-lg leading-none font-medium tracking-wide uppercase">
        {getModelDisplayName(model)}
      </span>
    </div>
  )
})
