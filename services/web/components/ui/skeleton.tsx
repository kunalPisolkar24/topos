import type { ComponentProps } from "react"
import { cn } from "cn"

export function Skeleton({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="skeleton"
      className={cn("animate-pulse rounded-none bg-surface-low", className)}
      {...props}
    />
  )
}
