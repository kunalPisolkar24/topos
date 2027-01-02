"use client"

import { ErrorPill } from "@/components/ui/error-pill"
import { AccountDetails } from "@/features/settings/components/account/account-details"
import { LinkedAccounts } from "@/features/settings/components/account/linked-accounts"
import { SettingsSection } from "@/features/settings/components/layout/settings-section"
import { SessionList } from "@/features/settings/components/sessions/session-list"
import { SignOutControls } from "@/features/settings/components/sessions/sign-out-controls"
import { useAccountSection } from "@/features/settings/hooks/account/use-account-section"

export function AccountSection() {
  const { linkError, onSignOutAll, isSigningOutAll, signOutAllErrorMessage } = useAccountSection()

  return (
    <SettingsSection
      title="Account"
      description="Account details, linked accounts, active sessions, and sign-out."
    >
      <div className="space-y-8">
        <AccountDetails />

        <div className="space-y-3">
          <h3 className="font-mono text-[11px] font-medium tracking-widest text-muted-foreground uppercase">Linked accounts</h3>
          {linkError ? <ErrorPill className="mx-0">{linkError}</ErrorPill> : null}
          <LinkedAccounts />
        </div>

        <div className="space-y-3">
          <div className="flex flex-col items-start gap-3 sm:flex-row sm:items-center sm:justify-between">
            <h3 className="font-mono text-[11px] font-medium tracking-widest text-muted-foreground uppercase">Active sessions</h3>
            <SignOutControls
              onSignOutAll={onSignOutAll}
              isPending={isSigningOutAll}
              errorMessage={signOutAllErrorMessage}
            />
          </div>
          <SessionList />
        </div>
      </div>
    </SettingsSection>
  )
}
