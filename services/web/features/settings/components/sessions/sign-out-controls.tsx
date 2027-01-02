"use client"

import { Button } from "@/components/ui/button"
import { ConfirmActionDialog } from "@/components/ui/confirm-action-dialog"
import { ErrorPill } from "@/components/ui/error-pill"

import type { SignOutControlsProps } from "./interfaces"

export function SignOutControls({ onSignOutAll, isPending, errorMessage }: SignOutControlsProps) {
  return (
    <div className="flex flex-col items-end gap-2">
      <ConfirmActionDialog
        trigger={
          <Button type="button" variant="destructive" disabled={isPending}>
            Sign out everywhere
          </Button>
        }
        title="Sign out everywhere?"
        description="All sessions on all devices, including this one, will be signed out immediately. This cannot be undone."
        actionLabel="Sign out everywhere"
        pendingLabel="Signing out..."
        isPending={isPending}
        onConfirm={onSignOutAll}
      />
      {errorMessage ? <ErrorPill className="mx-0">{errorMessage}</ErrorPill> : null}
    </div>
  )
}
