import { BrandLogo } from "@/components/ui/brand-logo"
import { cn } from "@/lib/utils"

import { SidebarCollapseToggle } from "./sidebar-collapse-toggle"

import type { SidebarHeaderProps } from "./interfaces"

export function SidebarHeader({
  collapsed = false,
  onToggle,
}: SidebarHeaderProps) {
  return (
    <div className="flex h-14 shrink-0 items-center justify-between gap-2 px-3">
      <div
        className={cn(
          "flex min-w-0 flex-1 items-center overflow-hidden",
          collapsed && "justify-center",
        )}
      >
        <BrandLogo size="sm" showWordmark={!collapsed} />
      </div>
      {!collapsed && onToggle ? (
        <SidebarCollapseToggle collapsed={false} onToggle={onToggle} />
      ) : null}
    </div>
  )
}
