import { cookies } from "next/headers"
import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"
import { getToken } from "next-auth/jwt"

import { signIn } from "@/auth"
import { isRedirectError } from "@/app/api/utils/is-redirect-error"
import { env } from "@/lib/config/env"
import { getLogger } from "@/lib/observability/logger"
import { LINK_INTENT_COOKIE, LINK_INTENT_MAX_AGE_SECONDS } from "@/lib/users/constants"

const log = getLogger({ module: "oauth-link" })
import { encodeLinkIntent, isProvider } from "@/lib/users/link-intent"

// Entry point for linking from Settings. Records the linking intent in a
// short-lived cookie, then hands off to the NextAuth OAuth flow (provider
// initiation is POST-only in Auth.js, so the server signIn helper drives
// it); auth.ts intercepts that flow's signIn callback and links instead of
// signing in. Requires an existing session — linking is never a sign-in.
export async function GET(request: NextRequest) {
  const provider = request.nextUrl.searchParams.get("provider")
  if (!isProvider(provider)) {
    return NextResponse.redirect(new URL("/settings?link_error=invalid_argument", request.url))
  }

  const token = await getToken({ req: request, secret: env.auth.secret })
  if (typeof token?.sessionId !== "string") {
    const login = new URL("/login", request.url)
    login.searchParams.set("callbackUrl", "/settings")
    return NextResponse.redirect(login)
  }

  const jar = await cookies()
  jar.set(LINK_INTENT_COOKIE, encodeLinkIntent(provider, Math.floor(Date.now() / 1000)), {
    httpOnly: true,
    sameSite: "lax",
    path: "/api/auth",
    maxAge: LINK_INTENT_MAX_AGE_SECONDS,
    secure: request.nextUrl.protocol === "https:",
  })

  try {
    await signIn(provider, { redirectTo: "/settings" })
  } catch (error) {
    if (isRedirectError(error)) throw error
    log.error({ err: error }, "failed to start oauth link flow")
    return NextResponse.redirect(
      new URL("/settings?link_error=service_unavailable", request.url),
    )
  }
}
