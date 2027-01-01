"use client"

import type { UseUpgradeEligibilityReturn } from "@/features/chat/hooks/layout/user-menu/interfaces"
import { useUsage } from "@/features/settings/hooks/use-usage"

export function useUpgradeEligibility(): UseUpgradeEligibilityReturn {
  const { usage } = useUsage()

  return { showUpgrade: Boolean(usage && !usage.premium) }
}
