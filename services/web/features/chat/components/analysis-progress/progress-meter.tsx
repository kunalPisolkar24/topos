"use client"

import { memo } from "react"

import { m, useReducedMotion } from "framer-motion"

import { progressFraction } from "@/features/chat/utils/analysis/progress-fraction"

import type { ProgressMeterProps } from "./interfaces"

export const ProgressMeter = memo(function ProgressMeter({
  processedChunks,
  totalChunks,
}: ProgressMeterProps) {
  const prefersReducedMotion = useReducedMotion()
  const isDeterminate = totalChunks > 0
  const fraction = progressFraction(processedChunks, totalChunks)

  return (
    <div
      role="progressbar"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={isDeterminate ? Math.round(fraction * 100) : undefined}
      aria-label="Analysis progress"
      className="h-1.5 w-full overflow-hidden rounded-full bg-blue-500/15"
    >
      {isDeterminate ? (
        <m.div
          key="determinate"
          initial={{ scaleX: 0, x: 0 }}
          animate={{ scaleX: fraction, x: 0 }}
          transition={{ duration: 0.4, ease: "easeOut" }}
          className="h-full w-full origin-left rounded-full bg-gradient-to-r from-blue-500 via-cyan-500 to-blue-600"
        />
      ) : prefersReducedMotion ? (
        <div
          key="indeterminate-reduced"
          className="h-full w-full rounded-full bg-gradient-to-r from-blue-500 via-cyan-500 to-blue-600"
        />
      ) : (
        <m.div
          key="indeterminate"
          initial={{ x: "-100%" }}
          animate={{ x: "300%" }}
          transition={{ duration: 1.2, repeat: Infinity, ease: "linear" }}
          className="h-full w-1/3 rounded-full bg-gradient-to-r from-blue-500 via-cyan-500 to-blue-600"
        />
      )}
    </div>
  )
})
