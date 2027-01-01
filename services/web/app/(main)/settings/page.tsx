import { Suspense } from "react"
import type { Metadata } from "next"

import { SettingsView } from "@/features/settings/components/layout/settings-view"

export const metadata: Metadata = {
  title: "Settings | Topos",
  description: "Manage your Topos profile and account",
}

export default function SettingsPage() {
  return (
    <main className="min-h-0 flex-1 overflow-y-auto overscroll-contain">
      <Suspense>
        <SettingsView />
      </Suspense>
    </main>
  )
}
