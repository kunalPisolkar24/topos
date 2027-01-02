"use client"

import { zodResolver } from "@hookform/resolvers/zod"
import { useEffect } from "react"
import { useForm } from "react-hook-form"

import { AUTH_COPY } from "@/features/auth/constants"
import { useCredentialsAuth } from "@/features/auth/hooks/credentials/use-credentials-auth"
import { useTurnstile } from "@/features/auth/hooks/turnstile/use-turnstile"
import { SignupSchema } from "@/features/auth/schemas/auth"
import type { SignupValues } from "@/features/auth/schemas/types"

import type { UseSignupFormReturn } from "./interfaces"

export function useSignupForm(): UseSignupFormReturn {
  const turnstile = useTurnstile()
  const auth = useCredentialsAuth({ intent: "signup" })
  const form = useForm<SignupValues>({
    resolver: zodResolver(SignupSchema),
    defaultValues: {
      email: "",
      username: "",
      firstName: "",
      lastName: "",
      password: "",
      confirmPassword: "",
    },
    mode: "onBlur",
  })

  const { isValid, isSubmitting: isFormSubmitting } = form.formState
  const isSubmitting = isFormSubmitting || auth.isPending

  const authErrorMessage = auth.errorMessage
  const resetTurnstile = turnstile.reset
  useEffect(() => {
    if (authErrorMessage) resetTurnstile()
  }, [authErrorMessage, resetTurnstile])

  const handleSubmit = form.handleSubmit((values) => {
    if (!turnstile.token) return

    auth.submit({
      email: values.email,
      password: values.password,
      confirmPassword: values.confirmPassword,
      username: values.username,
      firstName: values.firstName,
      lastName: values.lastName,
      turnstileToken: turnstile.token,
    })
  })

  const needsVerification =
    !isSubmitting &&
    isValid &&
    turnstile.token === null &&
    turnstile.isConfigured &&
    turnstile.errorMessage === null

  return {
    form,
    turnstile,
    handleSubmit,
    canSubmit: !isSubmitting && isValid && turnstile.token !== null,
    submitHint: needsVerification ? AUTH_COPY.turnstile.pending : null,
    isSubmitting,
    errorMessage: authErrorMessage,
  }
}
