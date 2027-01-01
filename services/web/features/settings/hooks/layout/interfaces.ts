import type { Dispatch, SetStateAction } from "react"

import type { SettingsSectionId } from "@/features/settings/types"

export interface UseSettingsViewReturn {
  activeSection: SettingsSectionId
  onSectionChange: Dispatch<SetStateAction<SettingsSectionId>>
}
