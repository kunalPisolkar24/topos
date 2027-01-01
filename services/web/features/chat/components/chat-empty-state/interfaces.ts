import type { LucideIcon } from "lucide-react"
import type { ReactNode } from "react"

export interface RevealProps {
  children: ReactNode
  delay?: number
  className?: string
}

export interface ModelCard {
  name: string
  description: string
  icon: LucideIcon
  tone: "brand" | "purple"
}

export interface FeatureHighlight {
  label: string
  icon: LucideIcon
  iconClassName: string
}
