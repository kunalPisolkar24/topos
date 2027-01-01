import { useCallback, useEffect, useRef, useState } from "react"

import { streamAnalysis } from "@/features/chat/services/analysis/stream-analysis"
import type { UseAnalysisStreamReturn } from "@/features/chat/hooks/conversation/interfaces"

export function useAnalysisStream(): UseAnalysisStreamReturn {
  const controllerRef = useRef<AbortController | null>(null)
  const [isRunning, setIsRunning] = useState(false)

  const run: UseAnalysisStreamReturn["run"] = useCallback(async (submission, onEvent) => {
    if (controllerRef.current) return false

    const controller = new AbortController()
    controllerRef.current = controller
    setIsRunning(true)

    try {
      for await (const event of streamAnalysis(submission, controller.signal)) {
        onEvent(event)
      }
      return true
    } finally {
      if (controllerRef.current === controller) {
        controllerRef.current = null
      }
      setIsRunning(false)
    }
  }, [])

  const cancel = useCallback(() => {
    controllerRef.current?.abort()
  }, [])

  useEffect(() => {
    return () => {
      controllerRef.current?.abort()
    }
  }, [])

  return { isRunning, run, cancel }
}
