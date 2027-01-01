import { toast } from "@/components/ui/toast"

export const ACTIVATION_TEXT = {
  startedTitle: "Activating your plan",
  startedDescription: "Confirming your payment…",
  successTitle: "Flare activated",
  successDescription: "Welcome to Flare. Unlimited scans are now unlocked.",
  slowTitle: "Still activating",
  slowDescription: "Payment received — refresh in a moment to see Flare applied.",
} as const

export const CHECKOUT_LOAD_ERROR_TEXT = {
  title: "Unable to load checkout",
  description: "The payment system could not be loaded. Please try again.",
} as const

export function notifyCheckoutLoadError(): void {
  toast.add({
    title: CHECKOUT_LOAD_ERROR_TEXT.title,
    description: CHECKOUT_LOAD_ERROR_TEXT.description,
    type: "error",
  })
}
