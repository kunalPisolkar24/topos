"use client"

import { useUserMenu } from "@/features/chat/hooks/layout/user-menu/use-user-menu"

import type { UserMenuProps } from "./interfaces"
import { UserMenuDrawer } from "./user-menu-drawer"
import { UserMenuDropdown } from "./user-menu-dropdown"

export function UserMenu({ collapsed = false, onNavigate }: UserMenuProps) {
  const menu = useUserMenu({ onNavigate })

  if (menu.isMobile && !collapsed) {
    return <UserMenuDrawer menu={menu} />
  }

  return <UserMenuDropdown menu={menu} collapsed={collapsed} />
}
