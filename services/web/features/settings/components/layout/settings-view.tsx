"use client"

import { AccountSection } from "@/features/settings/components/account/account-section"
import { SettingsNav } from "@/features/settings/components/layout/settings-nav"
import { ProfileSection } from "@/features/settings/components/profile/profile-section"
import { useSettingsView } from "@/features/settings/hooks/layout/use-settings-view"

export function SettingsView() {
  const { activeSection, onSectionChange } = useSettingsView()

  return (
    <div className="w-full max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
      <h1 className="text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">Settings</h1>

      <div className="mt-8 flex flex-col gap-8 lg:flex-row">
        <SettingsNav
          active={activeSection}
          onChange={onSectionChange}
          orientation="vertical"
          className="hidden w-60 shrink-0 self-start lg:flex"
        />
        <SettingsNav
          active={activeSection}
          onChange={onSectionChange}
          orientation="horizontal"
          className="lg:hidden"
        />

        <div className="min-w-0 flex-1">
          {activeSection === "profile" ? <ProfileSection /> : null}
          {activeSection === "account" ? <AccountSection /> : null}
        </div>
      </div>
    </div>
  )
}
