"use client"

import {
  Ban,
  Pause,
  Play,
  Undo2,
  type LucideIcon,
} from "lucide-react"

import { Button } from "@/components/ui/button"
import { DialogFooter } from "@/components/ui/dialog"
import { DrawerFooter } from "@/components/ui/drawer"
import { ErrorPill } from "@/components/ui/error-pill"
import { Spinner } from "@/components/ui/spinner"
import type { ManageSubscriptionFormProps } from "@/features/settings/components/billing/subscription/interfaces"
import { OptionRow } from "@/features/settings/components/billing/subscription/option-row"
import { ResumeDateField } from "@/features/settings/components/billing/subscription/resume-date-field"
import { TimingOptions } from "@/features/settings/components/billing/subscription/timing-options"

const CONFIRM_LABELS = {
  pause: "Pause",
  resume: "Resume",
  cancel: "Cancel",
  removeScheduledChange: "Undo",
} as const

const PENDING_LABELS = {
  pause: "Pausing...",
  resume: "Resuming...",
  cancel: "Canceling...",
  removeScheduledChange: "Undoing...",
} as const

const ACTION_ICONS: Record<keyof typeof CONFIRM_LABELS, LucideIcon> = {
  pause: Pause,
  resume: Play,
  cancel: Ban,
  removeScheduledChange: Undo2,
}

export function ManageSubscriptionForm({
  isMobile,
  option,
  timing,
  onTimingChange,
  pauseResume,
  onPauseResumeChange,
  resumeWhen,
  onResumeWhenChange,
  resumeDateKey,
  onResumeDateChange,
  canSubmit,
  isSubmitting,
  errorMessage,
  onBack,
  onConfirm,
}: ManageSubscriptionFormProps) {
  const isCancel = option.kind === "cancel"
  const ConfirmIcon = ACTION_ICONS[option.kind]

  const body = (
    <>
      {option.kind === "pause" ? (
        <>
          <TimingOptions
            timing={timing}
            onTimingChange={onTimingChange}
            disabled={isSubmitting}
            immediateDescription="Premium access ends right away."
          />
          <div className="space-y-2">
            <p className="text-sm font-medium">Then resume…</p>
            <OptionRow
              title="When I resume manually"
              description="You can resume any time from this page."
              selected={pauseResume === "manual"}
              disabled={isSubmitting}
              onSelect={() => onPauseResumeChange("manual")}
            />
            <OptionRow
              title="Automatically on a date"
              description="Premium resumes on the date you pick."
              selected={pauseResume === "date"}
              disabled={isSubmitting}
              onSelect={() => onPauseResumeChange("date")}
            />
            {pauseResume === "date" ? (
              <ResumeDateField
                value={resumeDateKey}
                onChange={onResumeDateChange}
                disabled={isSubmitting}
              />
            ) : null}
          </div>
        </>
      ) : null}

      {option.kind === "cancel" && option.cancelTiming === "both" ? (
        <TimingOptions
          timing={timing}
          onTimingChange={onTimingChange}
          disabled={isSubmitting}
          immediateDescription="Premium access ends right away."
        />
      ) : null}

      {option.kind === "cancel" && option.cancelTiming === "immediate-only" ? (
        <p className="rounded-lg bg-secondary/50 p-3 text-xs text-muted-foreground">
          Canceling takes effect immediately — premium access ends right away.
        </p>
      ) : null}

      {option.kind === "resume" ? (
        <div className="space-y-2">
          <p className="text-sm font-medium">When should your subscription resume?</p>
          {option.resumeMode === "now-or-date" ? (
            <>
              <OptionRow
                title="Resume immediately"
                description="Premium access starts again right away."
                selected={resumeWhen === "now"}
                disabled={isSubmitting}
                onSelect={() => onResumeWhenChange("now")}
              />
              <OptionRow
                title="Resume on a date"
                description="Premium resumes on the date you pick."
                selected={resumeWhen === "date"}
                disabled={isSubmitting}
                onSelect={() => onResumeWhenChange("date")}
              />
            </>
          ) : null}
          {option.resumeMode === "date-only" || resumeWhen === "date" ? (
            <ResumeDateField
              value={resumeDateKey}
              onChange={onResumeDateChange}
              disabled={isSubmitting}
            />
          ) : null}
        </div>
      ) : null}

      {option.kind === "removeScheduledChange" ? (
        <p className="rounded-lg bg-secondary/50 p-3 text-sm text-muted-foreground">
          {option.description}
        </p>
      ) : null}

      {errorMessage ? <ErrorPill className="sm:w-fit">{errorMessage}</ErrorPill> : null}
    </>
  )

  const footerButtons = (
    <>
      <Button
        type="submit"
        variant={isCancel ? "destructive" : "brand"}
        size={isCancel ? "default" : "compact"}
        disabled={!canSubmit || isSubmitting}
      >
        <ConfirmIcon className={isCancel ? "size-4" : "size-5"} aria-hidden="true" />
        <span className={isCancel ? undefined : "inline-block translate-y-0.5"}>
          {isSubmitting ? PENDING_LABELS[option.kind] : CONFIRM_LABELS[option.kind]}
        </span>
        {isSubmitting ? <Spinner /> : null}
      </Button>
      <Button type="button" variant="outline" onClick={onBack} disabled={isSubmitting}>
        Back
      </Button>
    </>
  )

  return (
    <form
      className={isMobile ? "flex min-h-0 flex-1 flex-col" : "space-y-4"}
      onSubmit={(event) => {
        event.preventDefault()
        onConfirm()
      }}
    >
      {isMobile ? (
        <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 pt-4">{body}</div>
      ) : (
        body
      )}

      {isMobile ? (
        <DrawerFooter>{footerButtons}</DrawerFooter>
      ) : (
        <DialogFooter className="flex-row flex-wrap">{footerButtons}</DialogFooter>
      )}
    </form>
  )
}
