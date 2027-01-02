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

async function signOutExpiredSession(queryClient: QueryClient): Promise<never> {
  queryClient.removeQueries()
  await signOut({ callbackUrl: "/login" })
  throw new AuthedFetchError("Unable to load data", "unauthenticated")
}

export async function fetchAuthedJson<T>(
  url: string,
  queryClient: QueryClient,
  init?: RequestInit,
): Promise<T> {
  const response = await fetch(url, init)
  if (response.status === 401) {
    return signOutExpiredSession(queryClient)
  }
  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { error?: unknown } | null
    const code = typeof body?.error === "string" ? body.error : undefined
    throw new AuthedFetchError("Unable to load data", code)
  }
  return (await response.json()) as T
}

type GraphQLProxyResponse<T> = {
  data?: Record<string, T>
  errors?: { message?: unknown; extensions?: { code?: unknown } }[]
}

export async function gqlFetch<T>(
  query: string,
  variables: Record<string, unknown>,
  queryClient: QueryClient,
): Promise<T> {
  const response = await fetch("/api/graphql", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ query, variables }),
  })
  if (response.status === 401) {
    return signOutExpiredSession(queryClient)
  }
  const payload = (await response.json().catch(() => null)) as GraphQLProxyResponse<T> | null
  const firstError = payload?.errors?.[0]
  if (firstError) {
    const code = firstError.extensions?.code
    throw new AuthedFetchError(
      "Unable to load data",
      typeof code === "string" ? code.toLowerCase() : undefined,
    )
  }
  if (!response.ok || !payload?.data) {
    throw new AuthedFetchError("Unable to load data")
  }
  const value = Object.values(payload.data)[0]
  if (value === undefined) {
    throw new AuthedFetchError("Unable to load data")
  }
  return value
}
