import { env } from "@/lib/config/env"

import { UsersServiceError } from "../errors"

type GraphQLErrorItem = {
  message?: unknown
  extensions?: { code?: unknown; oauthCode?: unknown }
}

type GraphQLResponse<T> = {
  data?: T
  errors?: GraphQLErrorItem[]
}

type RestErrorBody = {
  code?: unknown
  message?: unknown
  oauth_code?: unknown
}

function normalizeCode(code: unknown): string {
  return typeof code === "string" && code ? code.toLowerCase() : "internal"
}

function asText(value: unknown): string | undefined {
  return typeof value === "string" && value ? value : undefined
}

function toUsersError(code: unknown, message: unknown, oauthCode?: unknown): UsersServiceError {
  return new UsersServiceError(
    normalizeCode(code),
    asText(message) ?? "users service error",
    asText(oauthCode),
  )
}

export async function gql<T>(
  query: string,
  variables: Record<string, unknown>,
  headers: Record<string, string> = {},
): Promise<T> {
  const response = await fetch(`${env.users.url}/graphql`, {
    method: "POST",
    headers: { "Content-Type": "application/json", "x-api-key": env.users.apiKey, ...headers },
    body: JSON.stringify({ query, variables }),
  })
  const payload = (await response.json().catch(() => null)) as GraphQLResponse<T> | null
  const firstError = payload?.errors?.[0]
  if (firstError) {
    throw toUsersError(firstError.extensions?.code, firstError.message, firstError.extensions?.oauthCode)
  }
  if (!response.ok || !payload?.data) {
    throw toUsersError(
      response.status === 503 ? "UNAVAILABLE" : "INTERNAL",
      `users service responded ${response.status}`,
    )
  }
  return payload.data
}

export async function restGet<T>(
  path: string,
  headers: Record<string, string> = {},
): Promise<T> {
  const response = await fetch(`${env.users.url}${path}`, {
    headers: { "x-api-key": env.users.apiKey, ...headers },
  })
  const payload: unknown = await response.json().catch(() => null)
  if (!response.ok) {
    const body = payload as RestErrorBody | null
    throw toUsersError(body?.code, body?.message, body?.oauth_code)
  }
  return payload as T
}
