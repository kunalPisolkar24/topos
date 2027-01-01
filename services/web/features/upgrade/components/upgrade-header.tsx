import { ArrowLeft } from "lucide-react"

import { Button } from "@/components/ui/button"
import type { UpgradeHeaderProps } from "@/features/upgrade/components/interfaces"
import { UPGRADE_TEXT } from "@/features/upgrade/constants"

export function UpgradeHeader({ onBack }: UpgradeHeaderProps) {
  return (
    <Button type="button" variant="ghost" size="sm" onClick={onBack}>
      <ArrowLeft aria-hidden="true" />
      {UPGRADE_TEXT.backLabel}
    </Button>
  )
}
