import { CreditCard, MonitorSmartphone, User } from "lucide-react"

import type { SettingsNavItem } from "@/features/settings/components/layout/interfaces"

export const SECTIONS: SettingsNavItem[] = [
  { id: "profile", label: "Profile", icon: User },
  { id: "account", label: "Account", icon: MonitorSmartphone },
  { id: "billing", label: "Billing", icon: CreditCard },
]
