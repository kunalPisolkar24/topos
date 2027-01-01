import { Loader2 } from "lucide-react"
import { cn } from "cn"
import type { ComponentProps } from "react"

export function Spinner({ className, ...props }: ComponentProps<typeof Loader2>) {
  return (
    <Loader2
      aria-hidden="true"
      className={cn("size-4 animate-spin", className)}
      {...props}
    />
  )
}
