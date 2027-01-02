import type { ReactNode } from "react"

import { BrandLogo } from "@/components/ui/brand-logo"
import { ThemeToggle } from "@/components/ui/theme-toggle"

export default function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <main className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden px-4 py-12">
      <div aria-hidden="true" className="auth-bg-pattern pointer-events-none absolute inset-0" />
      <div className="absolute top-4 right-4">
        <ThemeToggle />
      </div>
      <div className="relative z-10 flex w-full max-w-md flex-col items-center gap-6">
        <BrandLogo />
        {children}
      </div>
    </main>
  )
}
