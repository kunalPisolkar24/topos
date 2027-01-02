import * as React from "react"
import { HugeiconsIcon, type IconSvgElement } from "@hugeicons/react"
import { cn } from "cn"

interface InputProps extends React.ComponentProps<"input"> {
  icon?: IconSvgElement
}

function Input({ className, type, icon, ...props }: InputProps) {
  const input = (
    <input
      type={type}
      data-slot="input"
      className={cn(
        "h-12 w-full min-w-0 rounded-none border border-outline-variant/20 bg-surface-lowest px-4 py-2 text-base text-foreground transition-colors outline-none file:inline-flex file:h-6 file:border-0 file:bg-transparent file:text-sm file:font-medium file:text-foreground placeholder:text-muted-foreground focus-visible:border-primary focus-visible:ring-1 focus-visible:ring-primary-container disabled:pointer-events-none disabled:cursor-not-allowed disabled:bg-surface-low disabled:text-muted-foreground disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-1 aria-invalid:ring-destructive/20 md:text-sm dark:aria-invalid:ring-destructive/40",
        icon && "pl-11",
        className
      )}
      {...props}
    />
  )

  if (!icon) return input

  return (
    <div className="relative">
      <HugeiconsIcon
        icon={icon}
        size={18}
        aria-hidden="true"
        className="absolute top-1/2 left-3 -translate-y-1/2 size-[18px] text-muted-foreground"
      />
      {input}
    </div>
  )
}

export { Input }
