import type { UpgradeShellProps } from "@/features/upgrade/components/interfaces"

const SHELL_CLASS = "mx-auto w-full max-w-7xl px-4 py-8 sm:px-6 lg:px-8"

export function UpgradeShell({ children }: UpgradeShellProps) {
  return <div className={SHELL_CLASS}>{children}</div>
}
