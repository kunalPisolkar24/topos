import { Github01Icon, GoogleIcon } from "@hugeicons/core-free-icons"

import type { LinkedAccountProvider } from "@/features/settings/components/account/interfaces"

export const PROVIDERS: LinkedAccountProvider[] = [
  { id: "google", label: "Google", icon: GoogleIcon },
  { id: "github", label: "GitHub", icon: Github01Icon },
]
