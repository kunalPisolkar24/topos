import * as React from "react"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"
import { Slot } from "radix-ui"

const buttonVariants = cva(
  "group/button inline-flex shrink-0 items-center justify-center rounded-none border border-transparent bg-clip-padding font-mono text-[0.75rem] font-medium uppercase tracking-[0.16em] whitespace-nowrap outline-none select-none focus-visible:border-primary focus-visible:ring-1 focus-visible:ring-primary-container active:translate-y-px disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-1 aria-invalid:ring-destructive/20 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground hover:bg-primary/90 [a]:hover:bg-primary/90",
        brand:
          "border-0 bg-gradient-to-r from-blue-600 to-purple-600 font-display tracking-wide text-white shadow-lg shadow-blue-500/20 hover:from-blue-700 hover:to-purple-700",
        blue:
          "border-0 bg-blue-600 font-sans text-white shadow-md shadow-blue-500/20 hover:bg-blue-700",
        outline:
          "interactive-hover-primary border-outline-variant/20 bg-surface-lowest text-foreground",
        secondary:
          "interactive-hover-primary border-outline-variant/20 bg-surface-low text-secondary-foreground",
        ghost:
          "interactive-hover-primary bg-transparent text-foreground",
        glass:
          "border-border/60 bg-white/50 font-sans text-foreground backdrop-blur-sm hover:bg-white/70 aria-expanded:bg-white/70 dark:border-white/15 dark:bg-white/5 dark:hover:bg-white/10 dark:aria-expanded:bg-white/10",
        destructive:
          "interactive-hover-destructive bg-destructive text-destructive-foreground focus-visible:border-destructive focus-visible:ring-destructive/20",
        link: "border-transparent bg-transparent p-0 text-primary underline-offset-4 hover:text-primary/80 hover:underline",
      },
      size: {
        default:
          "h-10 gap-2 px-4 has-data-[icon=inline-end]:pr-3 has-data-[icon=inline-start]:pl-3",
        compact: "h-8 gap-1.5 px-2.5 text-xl",
        xs: "h-8 gap-1.5 px-3 text-[0.6875rem] has-data-[icon=inline-end]:pr-2.5 has-data-[icon=inline-start]:pl-2.5 [&_svg:not([class*='size-'])]:size-3",
        sm: "h-9 gap-2 px-3.5 text-[0.6875rem] has-data-[icon=inline-end]:pr-2.5 has-data-[icon=inline-start]:pl-2.5 [&_svg:not([class*='size-'])]:size-3.5",
        lg: "h-12 gap-2 px-4",
        "lg-text": "h-12 gap-2 px-4 text-sm",
        account:
          "h-auto min-h-10 justify-start gap-3 rounded-lg px-2 py-1.5",
        "cta-sm": "h-9 gap-1.5 px-5 text-2xl",
        cta: "h-11 gap-1.5 px-2.5 text-2xl",
        model: "h-11 gap-1.5 px-2.5 text-2xl font-display",
        hero: "h-12 gap-2 px-8 text-3xl hover:scale-105 active:scale-95",
        nav: "h-9 gap-1.5 px-3 text-xl font-semibold",
        icon: "size-10",
        "icon-xs": "size-8 [&_svg:not([class*='size-'])]:size-3",
        "icon-sm": "size-9",
        "icon-lg": "size-12",
        "icon-circle": "size-9 rounded-full",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function Button({
  className,
  variant = "default",
  size = "default",
  asChild = false,
  ...props
}: React.ComponentProps<"button"> &
  VariantProps<typeof buttonVariants> & {
    asChild?: boolean
  }) {
  const Comp = asChild ? Slot.Root : "button"

  return (
    <Comp
      data-slot="button"
      data-variant={variant}
      data-size={size}
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  )
}

export { Button, buttonVariants }
