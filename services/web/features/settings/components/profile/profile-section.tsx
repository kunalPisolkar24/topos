"use client"

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { ErrorPill } from "@/components/ui/error-pill"
import { Skeleton } from "@/components/ui/skeleton"
import { ProfileDialog } from "@/features/settings/components/profile/profile-dialog"
import { ProfileSummary } from "@/features/settings/components/profile/profile-summary"
import { SettingsSection } from "@/features/settings/components/layout/settings-section"
import { useProfileSection } from "@/features/settings/hooks/profile/use-profile-section"
import { initialsFor } from "@/features/settings/utils/profile/initials-for"

function ProfileCardSkeleton() {
  return (
    <div className="bg-surface-lowest p-6 ring-1 ring-outline-variant/20">
      <div className="flex flex-col gap-6 sm:flex-row sm:items-start">
        <Skeleton className="size-20 shrink-0" />
        <div className="min-w-0 flex-1 space-y-4">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="min-w-0 flex-1 space-y-2">
              <Skeleton className="h-6 w-40 max-w-full" />
              <Skeleton className="h-4 w-64 max-w-full" />
            </div>
            <Skeleton className="h-9 w-28" />
          </div>
          <Skeleton className="h-4 w-44 max-w-full" />
        </div>
      </div>
    </div>
  )
}

export function ProfileSection() {
  const {
    user,
    isPending,
    error,
    refetch,
    isFetching,
    isEditing,
    isSaving,
    errorMessage,
    onSave,
    onStartEditing,
    onCancelEditing,
  } = useProfileSection()

  if (isPending) {
    return (
      <SettingsSection title="Profile" description="Your public account information.">
        <p role="status" className="sr-only">
          Loading profile...
        </p>
        <div aria-hidden="true">
          <ProfileCardSkeleton />
        </div>
      </SettingsSection>
    )
  }

  if (error || !user) {
    return (
      <SettingsSection title="Profile" description="Your public account information.">
        <ErrorPill onRetry={refetch} isRetrying={isFetching}>
          Unable to load profile.
        </ErrorPill>
      </SettingsSection>
    )
  }

  return (
    <SettingsSection title="Profile" description="Your public account information.">
      <div className="bg-surface-lowest p-6 ring-1 ring-outline-variant/20">
        <div className="flex flex-col gap-6 sm:flex-row sm:items-start">
          <Avatar size="lg" className="size-20 shrink-0">
            <AvatarImage src={user.image ?? undefined} alt={user.name} />
            <AvatarFallback>{initialsFor(user.name)}</AvatarFallback>
          </Avatar>

          <div className="min-w-0 flex-1 space-y-4">
            <ProfileSummary user={user} onEdit={onStartEditing} />
          </div>
        </div>
      </div>

      {isEditing ? (
        <ProfileDialog
          open={isEditing}
          onOpenChange={(next) => {
            if (!next) onCancelEditing()
          }}
          initialValues={{ firstName: user.firstName, lastName: user.lastName }}
          onSubmit={onSave}
          isPending={isSaving}
          errorMessage={errorMessage}
        />
      ) : null}
    </SettingsSection>
  )
}
