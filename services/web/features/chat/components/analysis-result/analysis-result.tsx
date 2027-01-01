"use client"

import { m, useReducedMotion } from "framer-motion"

import { AnalysisCard } from "./analysis-card"
import { AnalysisHighlightPanel } from "./analysis-highlight-panel"
import type { AnalysisResultViewProps } from "./interfaces"

export function AnalysisResultView({ result, sourceText }: AnalysisResultViewProps) {
  const prefersReducedMotion = useReducedMotion()

  return (
    <m.div
      initial={prefersReducedMotion ? false : { opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.3, ease: "easeOut" }}
      className="flex w-4/5 flex-col items-start gap-4 max-lg:ml-5"
    >
      <AnalysisCard result={result} />
      <AnalysisHighlightPanel sourceText={sourceText} highlights={result.highlights} />
    </m.div>
  )
}
