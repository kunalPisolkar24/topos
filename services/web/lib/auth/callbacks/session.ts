import type { SessionCallback } from "@/lib/auth/types"

export const sessionCallback: SessionCallback = ({ session, token }) => {
  if (session.user && token.sub) {
    session.user.id = token.sub
  }
  return session
}
