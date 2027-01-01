import { memo } from "react"

import { cn } from "@/lib/utils"

import { VERDICT_PRESENTATION } from "./constants"
import type { VerdictChipProps } from "./interfaces"

export const VerdictChip = memo(function VerdictChip({ label }: VerdictChipProps) {
  const presentation = VERDICT_PRESENTATION[label]

  return (
    <span
      className={cn(
        "inline-flex shrink-0 items-center gap-2.5 rounded-full border px-4 py-1.5",
        presentation.borderClassName
      )}
    >
      <span className={cn("size-3 rounded-xs", presentation.dotClassName)} />
      <span
        className={cn(
          "translate-y-px font-display text-lg leading-none font-medium tracking-wide uppercase",
          presentation.textClassName
        )}
      >
        {label}
      </span>
    </span>
  )
})
