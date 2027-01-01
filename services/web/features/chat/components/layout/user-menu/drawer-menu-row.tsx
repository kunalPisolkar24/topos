import { Button } from "@/components/ui/button"

import type { DrawerMenuRowProps } from "./interfaces"

export function DrawerMenuRow({ disabled, onClick, children }: DrawerMenuRowProps) {
  return (
    <Button
      type="button"
      variant="ghost"
      size="account"
      disabled={disabled}
      onClick={onClick}
      className="w-full"
    >
      {children}
    </Button>
  )
}
