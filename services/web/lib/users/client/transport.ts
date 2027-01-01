import { env } from "@/lib/config/env"
import { createConnectClient } from "@/lib/connect/client"
import { ConnectError } from "@/lib/connect/errors"

import { UsersServiceError } from "../errors"

export const client = createConnectClient({
  baseUrl: env.users.url,
  headers: { "x-api-key": env.users.apiKey },
})

export function toUsersServiceError(error: unknown): unknown {
  if (error instanceof ConnectError) {
    return new UsersServiceError(error.code, error.message, error.oauthError)
  }
  return error
}

export async function call<T>(
  procedure: string,
  body: object,
  headers: Record<string, string> = {},
): Promise<T> {
  try {
    return await client.call<T>(procedure, body, headers)
  } catch (error) {
    throw toUsersServiceError(error)
  }
}
