import { getMe } from "@/lib/users/client"

// Validates the users-service session via GetMe, which also slides its
// expiry forward server-side on activity. Throws UsersServiceError
// (code "unauthenticated") when the session is expired or revoked.
export async function validateUsersSession(sessionId: string): Promise<void> {
  await getMe(sessionId)
}
