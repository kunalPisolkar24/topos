"use client"

import { memo } from "react"
import type { CSSProperties } from "react"
import { m, useReducedMotion } from "framer-motion"

import { clampScore, formatPercentage } from "../../utils/formatting"
import type { ScoreMeterProps } from "./interfaces"

export const ScoreMeter = memo(function ScoreMeter({ scores }: ScoreMeterProps) {
  const prefersReducedMotion = useReducedMotion()
  const humanScore = clampScore(scores.human)
  const aiScore = clampScore(scores.ai)

  return (
    <div className="flex flex-col gap-2">
      <div
        role="progressbar"
        aria-valuenow={Math.round(aiScore * 100)}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-label="AI likelihood"
        className="h-1.5 w-full overflow-hidden rounded-full bg-purple-500/25"
      >
        <m.div
          initial={prefersReducedMotion ? false : { scaleX: 0 }}
          animate={{ scaleX: 1 }}
          transition={{ duration: 0.8, ease: "easeOut" }}
          style={{ "--score-fill": humanScore } as CSSProperties}
          className="score-fill h-full origin-left rounded-full bg-emerald-500"
        />
      </div>
      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <span className="flex items-center gap-1.5">
          <span className="size-2 rounded-xs bg-emerald-500" />
          Human
          <span className="font-medium text-foreground">
            {formatPercentage(humanScore)}
          </span>
        </span>
        <span className="flex items-center gap-1.5">
          <span className="size-2 rounded-xs bg-purple-500" />
          AI
          <span className="font-medium text-foreground">{formatPercentage(aiScore)}</span>
        </span>
      </div>
    </div>
  )
})
