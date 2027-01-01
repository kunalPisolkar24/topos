import Credentials from "next-auth/providers/credentials"
import GitHub from "next-auth/providers/github"
import Google from "next-auth/providers/google"

import { clientInfoFromRequest } from "@/features/auth/services/client-info"
import { authenticate } from "@/features/auth/services/credentials"
import { env } from "@/lib/config/env"

const credentials = Credentials({
  credentials: {
    email: { label: "Email", type: "email" },
    password: { label: "Password", type: "password" },
    confirmPassword: { label: "Confirm Password", type: "password" },
    firstName: { label: "First Name" },
    lastName: { label: "Last Name" },
    intent: { label: "Intent" },
    turnstileToken: { label: "Turnstile token" },
  },
  authorize: (credentials, request) => authenticate(credentials, clientInfoFromRequest(request)),
})

export const providers = [
  GitHub({ clientId: env.auth.github.id, clientSecret: env.auth.github.secret }),
  Google({ clientId: env.auth.google.id, clientSecret: env.auth.google.secret }),
  credentials,
]
