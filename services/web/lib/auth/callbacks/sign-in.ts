import { getToken } from "next-auth/jwt"
import type { NextRequest } from "next/server"

import { linkOAuthAccount } from "@/features/auth/services/oauth"
import type { SignInCallback } from "@/lib/auth/types"
import { env } from "@/lib/config/env"
import { readLinkIntent } from "@/lib/users/link-intent"

export function createSignInCallback(request: NextRequest | undefined): SignInCallback {
  return async function signIn({ account }) {
    if (!account || (account.provider !== "google" && account.provider !== "github")) {
      return true
    }

    const intent = readLinkIntent(request?.headers.get("cookie"))
    if (!intent || intent !== account.provider) return true

    const existing = request ? await getToken({ req: request, secret: env.auth.secret }) : null
    const existingSessionId =
      typeof existing?.sessionId === "string" ? existing.sessionId : null
    if (!existingSessionId) return true

    const result = await linkOAuthAccount(account, existingSessionId)
    return result.ok
      ? `/settings?link=linked&provider=${account.provider}`
      : `/settings?link_error=${result.key}&provider=${account.provider}`
  }
}
