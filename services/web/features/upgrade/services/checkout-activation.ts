import type { ActivateCheckoutInput } from "@/features/upgrade/services/interfaces"
import { pollUntilEntitled } from "@/features/upgrade/services/activation-polling"
import { isEntitled } from "@/features/upgrade/utils/is-entitled"

export async function activateCheckout(input: ActivateCheckoutInput): Promise<void> {
  const entitled = await pollUntilEntitled(async () => {
    const result = await input.refetchSubscription()
    return isEntitled(result.data ?? null)
  })
  if (!entitled) throw new Error("activation-timeout")

  await Promise.all([
    input.queryClient.invalidateQueries({ queryKey: ["usage"] }),
    input.queryClient.invalidateQueries({ queryKey: ["subscription"] }),
  ])
  input.onActivated()
}
