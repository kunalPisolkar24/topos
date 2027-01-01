import { CancelSquareIcon } from "@hugeicons/core-free-icons"
import { HugeiconsIcon } from "@hugeicons/react"
import { cn } from "cn"
import { RefreshCw } from "lucide-react"
import type { ComponentProps } from "react"

import { Button } from "@/components/ui/button"

type ErrorPillProps = ComponentProps<"span"> & {
  onRetry?: () => void
  isRetrying?: boolean
  retryLabel?: string
}

export function ErrorPill({
  className,
  children,
  onRetry,
  isRetrying = false,
  retryLabel = "Try again",
  ...props
}: ErrorPillProps) {
  return (
    <span
      role="alert"
      className={cn(
        "mx-auto flex w-full max-w-full items-center justify-center gap-2 rounded-md border border-destructive/20 bg-destructive/10 px-3 py-2 text-center text-sm font-medium text-destructive break-words sm:w-fit dark:border-red-400/30 dark:bg-red-400/10 dark:text-red-400",
        onRetry && "mx-0 w-full justify-between text-left sm:w-full",
        className,
      )}
      {...props}
    >
      <HugeiconsIcon
        icon={CancelSquareIcon}
        size={16}
        className="size-4 shrink-0 text-destructive dark:text-red-400"
        aria-hidden="true"
      />
      <span className={cn("whitespace-pre-line", onRetry && "flex-1")}>{children}</span>
      {onRetry ? (
        <Button
          type="button"
          size="icon-sm"
          disabled={isRetrying}
          onClick={onRetry}
          aria-label={isRetrying ? "Retrying..." : retryLabel}
          className="rounded-full border-transparent bg-destructive text-destructive-foreground shadow-sm hover:bg-destructive/90 dark:bg-red-500 dark:text-white dark:hover:bg-red-600"
        >
          <RefreshCw
            className={cn("size-4", isRetrying && "animate-spin")}
            aria-hidden="true"
          />
        </Button>
      ) : null}
    </span>
  )
}
