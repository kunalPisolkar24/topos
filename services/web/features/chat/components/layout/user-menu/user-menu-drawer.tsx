"use client"

import type { CSSProperties } from "react"

import { LogIn, LogOut, Moon, Settings, Sun } from "lucide-react"

import {
  Drawer,
  DrawerContent,
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
  DrawerTrigger,
} from "@/components/ui/drawer"

import type { UserMenuDrawerProps } from "./interfaces"
import { DrawerMenuRow } from "./drawer-menu-row"
import { UpgradePlanMenuItem } from "./upgrade-plan-menu-item"
import { UserMenuTrigger } from "./user-menu-trigger"

export function UserMenuDrawer({ menu }: UserMenuDrawerProps) {
  const trigger = (
    <UserMenuTrigger
      collapsed={false}
      isAuthenticated={menu.isAuthenticated}
      userName={menu.userName}
      userEmail={menu.userEmail}
      userImage={menu.userImage}
      avatarAltName={menu.avatarAltName}
      initials={menu.initials}
    />
  )

  return (
    <Drawer open={menu.drawerOpen} showSwipeHandle onOpenChange={menu.setDrawerOpen}>
      <DrawerTrigger render={trigger} />

      <DrawerContent style={{ "--drawer-inset": "12px" } as CSSProperties}>
        <DrawerHeader>
          <DrawerTitle>{menu.userName}</DrawerTitle>
          <DrawerDescription>{menu.userEmail}</DrawerDescription>
        </DrawerHeader>

        <div className="flex flex-col gap-1 px-3 pt-4 pb-6">
          {menu.isAuthenticated ? (
            <>
              <DrawerMenuRow onClick={menu.goToSettingsFromDrawer}>
                <Settings />
                Settings
              </DrawerMenuRow>
              <UpgradePlanMenuItem
                presentation="drawer"
                visible={menu.showUpgrade}
                onSelect={menu.selectUpgradeFromDrawer}
              />
            </>
          ) : (
            <DrawerMenuRow onClick={menu.goToLoginFromDrawer}>
              <LogIn />
              Sign in
            </DrawerMenuRow>
          )}

          <div className="my-2 h-px bg-border" />

          {/* Theme toggle keeps the drawer open so the change is visible immediately */}
          <DrawerMenuRow onClick={menu.toggleTheme}>
            {menu.isDark ? <Sun /> : <Moon />}
            {menu.themeToggleLabel}
          </DrawerMenuRow>

          {menu.isAuthenticated ? (
            <>
              <div className="my-2 h-px bg-border" />
              <DrawerMenuRow disabled={menu.logoutPending} onClick={menu.signOutFromDrawer}>
                <LogOut />
                Sign out
              </DrawerMenuRow>
            </>
          ) : null}
        </div>
      </DrawerContent>
    </Drawer>
  )
}
