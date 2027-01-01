"use client"

import { useEffect, useState } from "react"
import { usePathname, useRouter, useSearchParams } from "next/navigation"

import type { UseSettingsViewReturn } from "@/features/settings/hooks/layout/interfaces"
import type { SettingsSectionId } from "@/features/settings/types"

export function useSettingsView(): UseSettingsViewReturn {
  const searchParams = useSearchParams()
  const pathname = usePathname()
  const router = useRouter()

  const linkParam = searchParams.get("link")
  const linkErrorParam = searchParams.get("link_error")
  const hasLinkOutcome = linkParam !== null || linkErrorParam !== null

  const [activeSection, setActiveSection] = useState<SettingsSectionId>(
    hasLinkOutcome ? "account" : "profile",
  )

  // The Account section captures link_error on its first render, before this strips it.
  useEffect(() => {
    if (!hasLinkOutcome) return
    const params = new URLSearchParams(searchParams.toString())
    params.delete("link")
    params.delete("link_error")
    params.delete("provider")
    const query = params.toString()
    router.replace(query ? `${pathname}?${query}` : pathname, { scroll: false })
  }, [hasLinkOutcome, pathname, router, searchParams])

  return { activeSection, onSectionChange: setActiveSection }
}
