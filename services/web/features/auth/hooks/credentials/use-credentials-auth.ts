"use client"

import { useMutation } from "@tanstack/react-query"
import { signIn } from "next-auth/react"
import { useRouter } from "next/navigation"

import { authErrorMessage } from "@/features/auth/errors"
import type {
  CredentialsAuthValues,
  UseCredentialsAuthOptions,
  UseCredentialsAuthReturn,
} from "@/features/auth/hooks/credentials/interfaces"

export function useCredentialsAuth({
  intent,
}: UseCredentialsAuthOptions): UseCredentialsAuthReturn {
  const router = useRouter()

  const mutation = useMutation({
    mutationFn: async (values: CredentialsAuthValues) => {
      let result
      try {
        result = await signIn("credentials", {
          ...values,
          intent,
          redirect: false,
        })
      } catch {
        throw new Error(authErrorMessage("service_unavailable"))
      }

      if (result?.error) {
        const code =
          result.code ??
          (result.error === "CredentialsSignin" ? "invalid_credentials" : "unknown")
        throw new Error(authErrorMessage(code))
      }

      return result
    },
    retry: false,
    onSuccess: () => {
      router.replace("/chat")
    },
  })

  return {
    submit: mutation.mutate,
    isPending: mutation.isPending,
    errorMessage: mutation.error?.message ?? null,
  }
}
