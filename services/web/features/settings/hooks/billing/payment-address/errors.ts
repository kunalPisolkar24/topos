import { AuthedFetchError } from "@/features/settings/services/query-fetcher"

export const PAYMENT_ADDRESS_UPDATE_TEXT = {
  successTitle: "Payment address updated",
  successDescription: "Your new payment address will be used for future renewals.",
  invalidDescription: "Please check the address fields and try again.",
  failedDescription: "Unable to save your payment address. Please try again.",
} as const


export function paymentAddressUpdateErrorMessage(error: unknown): string | null {
  if (!error) return null
  if (error instanceof AuthedFetchError && error.code === "invalid_argument") {
    return PAYMENT_ADDRESS_UPDATE_TEXT.invalidDescription
  }
  return PAYMENT_ADDRESS_UPDATE_TEXT.failedDescription
}
