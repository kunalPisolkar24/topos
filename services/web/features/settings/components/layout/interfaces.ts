import type { ReactNode } from "react"
import type { LucideIcon } from "lucide-react"

import type { SettingsSectionId } from "@/features/settings/types"

export interface SettingsNavItem {
  id: SettingsSectionId
  label: string
  icon: LucideIcon
}

export interface SettingsNavProps {
  active: SettingsSectionId
  onChange: (section: SettingsSectionId) => void
  orientation?: "vertical" | "horizontal"
  className?: string
}

export interface SettingsSectionProps {
  title: string
  description: string
  children: ReactNode
}
