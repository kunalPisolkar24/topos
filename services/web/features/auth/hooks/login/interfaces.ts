import type { FormEventHandler } from "react"
import type { UseFormReturn } from "react-hook-form"

import type { UseTurnstileReturn } from "@/features/auth/hooks/turnstile/interfaces"
import type { LoginValues } from "@/features/auth/schemas/types"

export interface UseLoginFormReturn {
  form: UseFormReturn<LoginValues>
  turnstile: UseTurnstileReturn
  handleSubmit: FormEventHandler<HTMLFormElement>
  canSubmit: boolean
  submitHint: string | null
  isSubmitting: boolean
  errorMessage: string | null
}
