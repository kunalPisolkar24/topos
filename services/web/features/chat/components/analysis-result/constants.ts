import { Flame, Zap } from "lucide-react"
import type { LucideIcon } from "lucide-react"

import type { AnalysisLabel, ChatModel } from "@/features/chat/types"

import type { VerdictPresentation } from "./interfaces"

export const MODEL_PRESENTATION: Record<
  ChatModel,
  { icon: LucideIcon; tone: "brand" | "purple" }
> = {
  spark: { icon: Zap, tone: "brand" },
  flare: { icon: Flame, tone: "purple" },
}

export const VERDICT_PRESENTATION: Record<AnalysisLabel, VerdictPresentation> = {
  AI: {
    borderClassName: "border-purple-500/30",
    dotClassName: "bg-purple-500",
    textClassName: "text-purple-600 dark:text-purple-300",
  },
  Human: {
    borderClassName: "border-emerald-500/30",
    dotClassName: "bg-emerald-500",
    textClassName: "text-emerald-600 dark:text-emerald-300",
  },
}
