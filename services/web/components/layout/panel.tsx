import type { ComponentProps } from "react";
import { cn } from "cn";

export type PanelProps = ComponentProps<"div">;

export function Panel({ className, ...props }: PanelProps) {
  return (
    <div
      className={cn("bg-surface-lowest ring-1 ring-outline-variant/20", className)}
      {...props}
    />
  );
}

export function SurfacePanel({ className, ...props }: PanelProps) {
  return (
    <div
      className={cn("bg-surface-low p-3 ring-1 ring-outline-variant/20 sm:p-5", className)}
      {...props}
    />
  );
}
