import { CircleFadingArrowUp } from "lucide-react"

import { DropdownMenuItem } from "@/components/ui/dropdown-menu"

import type { UpgradePlanMenuItemProps } from "./interfaces"
import { DrawerMenuRow } from "./drawer-menu-row"

export function UpgradePlanMenuItem({
  presentation,
  visible,
  onSelect,
}: UpgradePlanMenuItemProps) {
  if (!visible) return null

  if (presentation === "drawer") {
    return (
      <DrawerMenuRow onClick={onSelect}>
        <CircleFadingArrowUp />
        Upgrade Plan
      </DrawerMenuRow>
    )
  }

  return (
    <DropdownMenuItem onSelect={onSelect}>
      <CircleFadingArrowUp />
      Upgrade Plan
    </DropdownMenuItem>
  )
}
