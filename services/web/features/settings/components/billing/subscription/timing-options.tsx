"use client"

import { OptionRow } from "./option-row"
import type { TimingOptionsProps } from "./interfaces"

export function TimingOptions({
  timing,
  onTimingChange,
  disabled,
  immediateDescription,
}: TimingOptionsProps) {
  return (
    <div className="space-y-2">
      <p className="text-sm font-medium">When should this take effect?</p>
      <OptionRow
        title="At end of current period"
        description="Premium continues until then."
        selected={timing === "next_billing_period"}
        disabled={disabled}
        onSelect={() => onTimingChange("next_billing_period")}
      />
      <OptionRow
        title="Immediately"
        description={immediateDescription}
        selected={timing === "immediately"}
        disabled={disabled}
        onSelect={() => onTimingChange("immediately")}
      />
    </div>
  )
}
