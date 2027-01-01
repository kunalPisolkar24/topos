import { useState } from "react"

import type { UseModelSelectionReturn } from "@/features/chat/hooks/message-input/interfaces"
import type { ChatModel } from "@/features/chat/types"

export function useModelSelection(): UseModelSelectionReturn {
  const [isFlareSelected, setIsFlareSelected] = useState(false)

  const canUseFlare = false
  const model: ChatModel = isFlareSelected && canUseFlare ? "flare" : "spark"

  function toggleFlare() {
    setIsFlareSelected((current) => !current)
  }

  return { isFlareSelected, toggleFlare, canUseFlare, model }
}
