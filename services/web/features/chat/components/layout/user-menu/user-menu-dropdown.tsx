"use client"

import { LogIn, LogOut, Moon, Settings, Sun } from "lucide-react"

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"

import type { UserMenuDropdownProps } from "./interfaces"
import { UpgradePlanMenuItem } from "./upgrade-plan-menu-item"
import { UserMenuIdentity } from "./user-menu-identity"
import { UserMenuTrigger } from "./user-menu-trigger"

export function UserMenuDropdown({ menu, collapsed }: UserMenuDropdownProps) {
  const trigger = (
    <DropdownMenuTrigger asChild>
      <UserMenuTrigger
        collapsed={collapsed}
        isAuthenticated={menu.isAuthenticated}
        userName={menu.userName}
        userEmail={menu.userEmail}
        userImage={menu.userImage}
        avatarAltName={menu.avatarAltName}
        initials={menu.initials}
      />
    </DropdownMenuTrigger>
  )

  return (
    <DropdownMenu>
      {collapsed ? (
        <Tooltip>
          <TooltipTrigger asChild>{trigger}</TooltipTrigger>
          <TooltipContent side="right">{menu.tooltipLabel}</TooltipContent>
        </Tooltip>
      ) : (
        trigger
      )}

      <DropdownMenuContent align="start" side="top" sideOffset={12} className="w-60">
        <DropdownMenuLabel>
          <UserMenuIdentity userName={menu.userName} userEmail={menu.userEmail} />
        </DropdownMenuLabel>

        <DropdownMenuSeparator />

        {menu.isAuthenticated ? (
          <>
            <DropdownMenuItem onSelect={menu.goToSettings}>
              <Settings />
              Settings
            </DropdownMenuItem>
            <UpgradePlanMenuItem
              presentation="dropdown"
              visible={menu.showUpgrade}
              onSelect={menu.selectUpgrade}
            />
          </>
        ) : (
          <DropdownMenuItem onSelect={menu.goToLogin}>
            <LogIn />
            Sign in
          </DropdownMenuItem>
        )}

        <DropdownMenuSeparator />

        <DropdownMenuItem onSelect={menu.toggleTheme}>
          {menu.isDark ? <Sun /> : <Moon />}
          {menu.themeToggleLabel}
        </DropdownMenuItem>

        {menu.isAuthenticated ? (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuItem disabled={menu.logoutPending} onSelect={menu.signOut}>
              <LogOut />
              Sign out
            </DropdownMenuItem>
          </>
        ) : null}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
