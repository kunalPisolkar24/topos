import { Flame, Gauge, Highlighter, History, Zap } from "lucide-react"

import type { FeatureHighlight, ModelCard } from "./interfaces"

export const EMPTY_STATE_SUBTITLE =
  "Paste your text below for chunk-level analysis across our Spark and Flare models."

export const MODELS: ModelCard[] = [
  {
    name: "Spark",
    description: "Fast everyday checks",
    icon: Zap,
    tone: "brand",
  },
  {
    name: "Flare",
    description: "Deep multi-layer detection",
    icon: Flame,
    tone: "purple",
  },
]

export const FEATURES: FeatureHighlight[] = [
  {
    label: "Chunk-level highlights",
    icon: Highlighter,
    iconClassName: "text-purple-600 dark:text-purple-400",
  },
  {
    label: "AI vs human scores",
    icon: Gauge,
    iconClassName: "text-blue-600 dark:text-blue-400",
  },
  {
    label: "Full chat history",
    icon: History,
    iconClassName: "text-emerald-600 dark:text-emerald-400",
  },
]
