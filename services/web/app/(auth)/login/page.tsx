import type { Metadata } from "next"

import { LoginForm } from "@/features/auth/components/login"
import { authErrorMessage } from "@/features/auth/errors"

export const instant = false

export const metadata: Metadata = {
  title: "Log in | Detect AI",
  description: "Sign in to your account",
}

type SearchParams = Promise<Record<string, string | string[] | undefined>>

function first(value: string | string[] | undefined): string | undefined {
  return Array.isArray(value) ? value[0] : value
}

export default async function LoginPage({ searchParams }: { searchParams: SearchParams }) {
  const params = await searchParams
  const code = first(params.code)
  const errorType = first(params.error)
  const messageCode =
    code ?? (errorType === "OAuthCallbackError" ? "service_unavailable" : errorType)

  return (
    <LoginForm
      callbackUrl={first(params.callbackUrl)}
      initialError={messageCode ? authErrorMessage(messageCode) : null}
    />
  )
}
