import { useState } from "react"

import { useUsage } from "@/features/settings/hooks/use-usage"

import type { UseModelSelectionReturn } from "@/features/chat/hooks/message-input/interfaces"
import type { ChatModel } from "@/features/chat/types"

export function useModelSelection(): UseModelSelectionReturn {
  const [isFlareSelected, setIsFlareSelected] = useState(false)
  const { usage } = useUsage()

  const canUseFlare = usage?.premium ?? false
  const model: ChatModel = isFlareSelected && canUseFlare ? "flare" : "spark"

  function toggleFlare() {
    setIsFlareSelected((current) => !current)
  }

  return { isFlareSelected, toggleFlare, canUseFlare, model }
}
