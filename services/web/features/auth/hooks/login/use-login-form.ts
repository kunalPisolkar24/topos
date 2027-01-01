"use client"

import { zodResolver } from "@hookform/resolvers/zod"
import { useForm } from "react-hook-form"

import { useCredentialsAuth } from "@/features/auth/hooks/credentials/use-credentials-auth"
import { useTurnstile } from "@/features/auth/hooks/turnstile/use-turnstile"
import { LoginSchema } from "@/features/auth/schemas/auth"
import type { LoginValues } from "@/features/auth/schemas/types"

import type { UseLoginFormReturn } from "./interfaces"

export function useLoginForm(): UseLoginFormReturn {
  const turnstile = useTurnstile()
  const auth = useCredentialsAuth({ intent: "login" })
  const form = useForm<LoginValues>({
    resolver: zodResolver(LoginSchema),
    defaultValues: { email: "", password: "" },
    mode: "onBlur",
  })

  const { isValid, isSubmitting: isFormSubmitting } = form.formState
  const isSubmitting = isFormSubmitting || auth.isPending

  const handleSubmit = form.handleSubmit((values) => {
    if (!turnstile.token) return

    auth.submit({
      email: values.email,
      password: values.password,
      turnstileToken: turnstile.token,
    })
  })

  return {
    form,
    turnstile,
    handleSubmit,
    canSubmit: !isSubmitting && isValid && turnstile.token !== null,
    isSubmitting,
    errorMessage: turnstile.errorMessage ?? auth.errorMessage,
  }
}
