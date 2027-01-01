import type { PaymentMethod } from "@/lib/users/types"

export function paymentMethodSignature(method: PaymentMethod): string {
  return `${method.id}|${method.savedAt ?? ""}`
}
