import type { PaymentMethod, Subscription } from "@/lib/users/types"

export interface PaymentMethodsResponse {
  paymentMethods: PaymentMethod[]
}

export interface UpdatePaymentAddressResponse {
  subscription: Subscription
}

export interface SubscriptionManagementResponse {
  subscription: Subscription
}
