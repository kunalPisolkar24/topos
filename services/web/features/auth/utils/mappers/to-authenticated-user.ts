import type { AuthenticatedUser } from "@/features/auth/services/interfaces"
import type { AuthSession } from "@/lib/users/types"

export function toAuthenticatedUser(
  session: AuthSession,
  fallbackEmail: string,
): AuthenticatedUser {
  const user = session.user
  const name =
    user.name?.trim() ||
    [user.firstName, user.lastName].filter(Boolean).join(" ").trim() ||
    fallbackEmail

  return {
    id: user.id,
    email: user.email,
    name,
    image: user.image ?? null,
    sessionId: session.sessionId,
  }
}
