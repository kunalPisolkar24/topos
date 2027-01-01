import { fail, linkErrorKey, oauthServiceFailure } from "@/features/auth/services/errors"
import type { AuthenticatedUser, OAuthAccount } from "@/features/auth/services/interfaces"
import type { LinkOAuthResult } from "@/features/auth/services/types"
import { oauthInputFromAccount } from "@/features/auth/utils/mappers/oauth-input-from-account"
import { toAuthenticatedUser } from "@/features/auth/utils/mappers/to-authenticated-user"
import { linkOAuthAccount as linkOAuthAccountRpc, oauthSignIn } from "@/lib/users/client"
import type { ClientInfo } from "@/lib/users/types"

// Links the provider account to the already signed-in users session. Unlike
// authenticateOAuth this never creates a new users session.
export async function linkOAuthAccount(
  account: OAuthAccount,
  sessionId: string,
): Promise<LinkOAuthResult> {
  const input = oauthInputFromAccount(account)
  if (!input) return { ok: false, key: "verification_failed" }

  try {
    const accounts = await linkOAuthAccountRpc(sessionId, input)
    return { ok: true, accounts }
  } catch (error) {
    return { ok: false, key: linkErrorKey(error) }
  }
}

export async function authenticateOAuth(
  account: OAuthAccount,
  clientInfo?: ClientInfo,
): Promise<AuthenticatedUser> {
  const input = oauthInputFromAccount(account)
  if (!input) fail("verification_failed")

  const session = await oauthSignIn(input, clientInfo).catch(oauthServiceFailure)
  return toAuthenticatedUser(session, session.user.email)
}
