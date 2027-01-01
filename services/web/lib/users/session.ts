import { NextResponse } from "next/server"
import { getToken } from "next-auth/jwt"

import { env } from "@/lib/config/env"
import { getLogger } from "@/lib/observability/logger"

import { UsersServiceError } from "./errors"

const log = getLogger({ module: "session" })
import type { WithAuthOptions } from "./interfaces"
import { unauthorized } from "./utils/unauthorized"

async function readSessionId(request: Request): Promise<string | null> {
  const token = await getToken({ req: request, secret: env.auth.secret })
  return typeof token?.sessionId === "string" ? token.sessionId : null
}

export async function withAuth(
  request: Request,
  handler: (sessionId: string) => Promise<Response>,
  options?: WithAuthOptions,
): Promise<Response> {
  const sessionId = await readSessionId(request)
  if (!sessionId) return unauthorized()

  try {
    return await handler(sessionId)
  } catch (error) {
    if (error instanceof UsersServiceError) {
      // verification_failed also arrives as unauthenticated with an
      // oauth-error meta; only a bare unauthenticated means the users
      // session itself is gone.
      if (error.code === "unauthenticated" && !error.oauthError) return unauthorized()
      const mapped = options?.onUsersError?.(error)
      if (mapped) return mapped
      log.warn(
        { code: error.code, oauthError: error.oauthError },
        "users service call failed",
      )
      return NextResponse.json({ error: "Bad Gateway" }, { status: 502 })
    }
    if (error instanceof TypeError) {
      log.error({ err: error }, "users service unreachable")
      return NextResponse.json({ error: "Bad Gateway" }, { status: 502 })
    }
    throw error
  }
}
