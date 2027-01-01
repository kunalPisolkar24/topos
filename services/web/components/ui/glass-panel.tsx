import type { ComponentProps } from "react";
import { cn } from "cn";

interface GlassPanelProps extends ComponentProps<"div"> {
  elevated?: boolean;
  brand?: boolean;
  tinted?: boolean;
  panel?: boolean;
}

export function GlassPanel({
  elevated = false,
  brand = false,
  tinted = false,
  panel = false,
  className,
  ...props
}: GlassPanelProps) {
  return (
    <div
      className={cn(
        panel ? "rounded-2xl" : "rounded-xl",
        "border bg-white/70 backdrop-blur-sm",
        brand
          ? "border-blue-500/60 dark:border-purple-400/60"
          : "border-black/10 dark:border-white/10",
        "dark:bg-black/40",
        elevated && "dark:bg-black/60",
        tinted &&
          "bg-white/60 bg-gradient-to-br from-white/40 via-transparent to-transparent backdrop-blur-lg backdrop-saturate-150 dark:border-white/20 dark:bg-white/5 dark:from-white/5 dark:via-transparent dark:to-transparent",
        className,
      )}
      {...props}
    />
  );
}
