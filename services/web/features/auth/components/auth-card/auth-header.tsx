import type { AuthHeaderProps } from "./interfaces"

export function AuthHeader({ label, title }: AuthHeaderProps) {
  return (
    <div className="space-y-2 text-center">
      <span className="font-mono text-[11px] font-medium uppercase tracking-widest text-muted-foreground">
        {label}
      </span>
      <h1 className="text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
        {title}
      </h1>
    </div>
  )
}
