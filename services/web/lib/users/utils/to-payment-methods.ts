import type {
  ListPaymentMethodsResponse,
  PaymentMethod,
  PaymentMethodResponse,
} from "../types"
import { toCount } from "./to-count"

function toPaymentMethod(response: PaymentMethodResponse): PaymentMethod {
  return {
    id: response.id ?? "",
    customerId: response.customerId ?? "",
    type: response.type ?? "",
    brand: response.brand ?? "",
    last4: response.last4 ?? "",
    expiryMonth: toCount(response.expiryMonth),
    expiryYear: toCount(response.expiryYear),
    paypalEmail: response.paypalEmail ?? "",
    environment: response.environment ?? "",
    savedAt: response.savedAt ? response.savedAt : null,
  }
}

export function toPaymentMethods(response: ListPaymentMethodsResponse): PaymentMethod[] {
  return (response.paymentMethods ?? []).map(toPaymentMethod)
}
