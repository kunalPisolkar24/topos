import type { NextRequest } from "next/server"

import { clientInfoFromRequest } from "@/features/auth/services/client-info"
import { authenticateOAuth } from "@/features/auth/services/oauth"
import type { JwtCallback, TokenUser } from "@/lib/auth/types"
import { validateUsersSessionIfDue } from "@/lib/auth/utils/validate-users-session-if-due"

export function createJwtCallback(request: NextRequest | undefined): JwtCallback {
  return async function jwt(params) {
    const { token, user, account, trigger, session: sessionUpdate } = params
    const requestFromParams = (params as { request?: unknown }).request
    const clientInfo = clientInfoFromRequest(requestFromParams ?? request)
    if (trigger === "update") {
      const name = (sessionUpdate as { name?: unknown } | undefined)?.name
      if (typeof name === "string" && name.trim()) {
        token.name = name
      }
    }
    if (account && (account.provider === "google" || account.provider === "github")) {
      const oauthUser = await authenticateOAuth(account, clientInfo)
      token.sessionId = oauthUser.sessionId
      token.usersCheckedAt = Math.floor(Date.now() / 1000)
      token.sub = oauthUser.id
      token.name = oauthUser.name
      token.email = oauthUser.email
      token.picture = oauthUser.image
      return token
    }

    const credentialUser = user as TokenUser | undefined
    if (credentialUser?.sessionId) {
      token.sessionId = credentialUser.sessionId
      token.usersCheckedAt = Math.floor(Date.now() / 1000)
      return token
    }

    if (await validateUsersSessionIfDue(token)) {
      return null as unknown as typeof token
    }
    return token
  }
}
