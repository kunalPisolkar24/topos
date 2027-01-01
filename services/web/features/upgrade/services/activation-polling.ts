import type { ActivationPollingOptions } from "@/features/upgrade/services/interfaces"

const ACTIVATION_POLL_INTERVAL_MS = 2_000
const ACTIVATION_POLL_TIMEOUT_MS = 60_000

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

export async function pollUntilEntitled(
  check: () => Promise<boolean>,
  options: ActivationPollingOptions = {},
): Promise<boolean> {
  const intervalMs = options.intervalMs ?? ACTIVATION_POLL_INTERVAL_MS
  const deadline = Date.now() + (options.timeoutMs ?? ACTIVATION_POLL_TIMEOUT_MS)

  for (;;) {
    let entitled = false
    try {
      entitled = await check()
    } catch {
      entitled = false
    }
    if (entitled) return true
    if (Date.now() + intervalMs >= deadline) return false
    await sleep(intervalMs)
  }
}
