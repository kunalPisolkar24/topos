import type { NextAuthConfig } from "next-auth"

export type TokenUser = {
  id?: string
  sessionId?: string
}

export type SessionToken = {
  sessionId?: unknown
  usersCheckedAt?: unknown
  exp?: number
}

export type SignInCallback = NonNullable<NonNullable<NextAuthConfig["callbacks"]>["signIn"]>

export type JwtCallback = NonNullable<NonNullable<NextAuthConfig["callbacks"]>["jwt"]>

export type SessionCallback = NonNullable<NonNullable<NextAuthConfig["callbacks"]>["session"]>
