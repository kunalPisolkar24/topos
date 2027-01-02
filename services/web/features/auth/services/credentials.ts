import { verifyTurnstileAction } from "@/features/auth/actions/verify-turnstile"
import { LoginSchema, SignupSchema } from "@/features/auth/schemas/auth"
import type { LoginValues, SignupValues } from "@/features/auth/schemas/types"
import { fail, serviceFailure } from "@/features/auth/services/errors"
import type { AuthCredentials, AuthenticatedUser } from "@/features/auth/services/interfaces"
import { asText } from "@/features/auth/utils/as-text"
import { toAuthenticatedUser } from "@/features/auth/utils/mappers/to-authenticated-user"
import { login, register } from "@/lib/users/client"
import type { ClientInfo } from "@/lib/users/types"

function parseCredentials(
  credentials: AuthCredentials,
  registration: boolean,
): SignupValues | LoginValues {
  if (registration) {
    const parsed = SignupSchema.safeParse({
      email: credentials.email,
      password: credentials.password,
      confirmPassword: credentials.confirmPassword,
      username: credentials.username,
      firstName: credentials.firstName,
      lastName: credentials.lastName,
    })
    if (!parsed.success) fail("invalid_credentials")
    return parsed.data
  }

  const parsed = LoginSchema.safeParse({
    email: credentials.email,
    password: credentials.password,
  })
  if (!parsed.success) fail("invalid_credentials")
  return parsed.data
}

async function exchange(
  values: SignupValues | LoginValues,
  registration: boolean,
  turnstileToken: string,
  clientInfo?: ClientInfo,
): Promise<AuthenticatedUser> {
  const { verified } = await verifyTurnstileAction(turnstileToken)
  if (!verified) fail("captcha_failed")

  const email = values.email.trim().toLowerCase()

  const session =
    registration && "username" in values && "firstName" in values && "lastName" in values
      ? await register(
          {
            email,
            password: values.password,
            username: values.username,
            firstName: values.firstName,
            lastName: values.lastName,
          },
          clientInfo,
        ).catch((error: unknown) => serviceFailure(error, true))
      : await login({ email, password: values.password }, clientInfo).catch((error: unknown) =>
          serviceFailure(error, false),
        )

  return toAuthenticatedUser(session, email)
}

export async function authenticate(
  credentials: AuthCredentials,
  clientInfo?: ClientInfo,
): Promise<AuthenticatedUser> {
  const registration = credentials.intent === "signup"
  const values = parseCredentials(credentials, registration)
  return exchange(values, registration, asText(credentials.turnstileToken), clientInfo)
}
