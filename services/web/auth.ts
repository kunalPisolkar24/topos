import NextAuth from "next-auth"

import { createJwtCallback } from "@/lib/auth/callbacks/jwt"
import { createSignInCallback } from "@/lib/auth/callbacks/sign-in"
import { sessionCallback } from "@/lib/auth/callbacks/session"
import { authLogger } from "@/lib/auth/logger"
import { providers } from "@/lib/auth/providers"
import { env, isDev } from "@/lib/config/env"

// The lazy config form gives callbacks the current request. The OAuth
// linking flow needs it: the intent cookie set by the link start endpoint
// and the previous session token both arrive on the provider callback
// request, while the jwt/signIn callback params carry neither.
export const { handlers, auth, signIn, signOut } = NextAuth((request) => ({
  logger: authLogger,
  providers,
  session: { strategy: "jwt" },
  secret: env.auth.secret,
  trustHost: isDev,
  pages: { signIn: "/login", error: "/login" },
  callbacks: {
    signIn: createSignInCallback(request),
    jwt: createJwtCallback(request),
    session: sessionCallback,
  },
}))
