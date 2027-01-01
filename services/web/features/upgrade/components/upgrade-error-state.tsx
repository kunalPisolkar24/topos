import { Button } from "@/components/ui/button"
import type { UpgradeErrorStateProps } from "@/features/upgrade/components/interfaces"
import { UpgradeShell } from "@/features/upgrade/components/upgrade-shell"
import { UPGRADE_TEXT } from "@/features/upgrade/constants"

export function UpgradeErrorState({ onRetry }: UpgradeErrorStateProps) {
  return (
    <UpgradeShell>
      <div className="space-y-3">
        <p className="text-sm text-destructive">{UPGRADE_TEXT.error}</p>
        <Button type="button" variant="outline" size="sm" onClick={onRetry}>
          {UPGRADE_TEXT.retry}
        </Button>
      </div>
    </UpgradeShell>
  )
}
