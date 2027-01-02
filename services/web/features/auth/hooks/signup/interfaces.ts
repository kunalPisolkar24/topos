import type { FormEventHandler } from "react"
import type { UseFormReturn } from "react-hook-form"

import type { UseTurnstileReturn } from "@/features/auth/hooks/turnstile/interfaces"
import type { SignupValues } from "@/features/auth/schemas/types"

export interface UseSignupFormReturn {
  form: UseFormReturn<SignupValues>
  turnstile: UseTurnstileReturn
  handleSubmit: FormEventHandler<HTMLFormElement>
  canSubmit: boolean
  submitHint: string | null
  isSubmitting: boolean
  errorMessage: string | null
}
