import type { SidebarFooterProps } from "./interfaces"
import { UserMenu } from "../user-menu"

export function SidebarFooter({ collapsed = false, onNavigate }: SidebarFooterProps) {
  return (
    <div className="mt-auto shrink-0 border-t border-sidebar-border p-3">
      <UserMenu collapsed={collapsed} onNavigate={onNavigate} />
    </div>
  )
}
