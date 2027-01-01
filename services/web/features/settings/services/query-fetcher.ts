import type { QueryClient } from "@tanstack/react-query"
import { signOut } from "next-auth/react"

export class AuthedFetchError extends Error {
  constructor(
    message: string,
    readonly code?: string,
  ) {
    super(message)
    this.name = "AuthedFetchError"
  }
}

export async function fetchAuthedJson<T>(
  url: string,
  queryClient: QueryClient,
  init?: RequestInit,
): Promise<T> {
  const response = await fetch(url, init)
  if (response.status === 401) {
    // The users-service session is expired or revoked while the local
    // JWT is still valid; end the local session instead of dead-ending.
    queryClient.removeQueries()
    await signOut({ callbackUrl: "/login" })
    throw new AuthedFetchError("Unable to load data")
  }
  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { error?: unknown } | null
    const code = typeof body?.error === "string" ? body.error : undefined
    throw new AuthedFetchError("Unable to load data", code)
  }
  return (await response.json()) as T
}
