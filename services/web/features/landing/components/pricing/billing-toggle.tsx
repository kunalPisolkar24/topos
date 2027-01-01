import { PRICING_TEXT } from "../../constants";
import type { BillingCycle } from "../../types";
import type { BillingToggleProps } from "./interfaces";
import { SegmentedControl } from "./segmented-control";

export function BillingToggle({ value, onChange }: BillingToggleProps) {
  return (
    <SegmentedControl<BillingCycle>
      value={value}
      onChange={onChange}
      options={[
        { value: "monthly", label: "Monthly" },
        { value: "yearly", label: "Yearly", badge: PRICING_TEXT.yearlySavings },
      ]}
    />
  );
}
