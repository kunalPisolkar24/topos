import type { Metadata } from "next"

import { UpgradeView } from "@/features/upgrade/components/upgrade-view"

export const metadata: Metadata = {
  title: "Upgrade | Topos",
  description: "Upgrade your Topos plan",
}

export default function UpgradePage() {
  return (
    <main className="min-h-0 flex-1 overflow-y-auto overscroll-contain">
      <UpgradeView />
    </main>
  )
}
