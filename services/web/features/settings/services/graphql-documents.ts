const userFields = "id email username name firstName lastName avatarUrl emailVerified createdAt"

export const meQuery = `query Me { me { ${userFields} } }`

export const updateProfileMutation = `mutation UpdateProfile($input: UpdateProfileInput!) { updateProfile(input: $input) { ${userFields} } }`

export const sessionsQuery =
  "query Sessions { sessions { id createdAt lastSeenAt expiresAt ipAddress browser browserVersion os deviceType countryCode city current } }"

export const revokeSessionMutation =
  "mutation RevokeSession($sessionId: ID!) { revokeSession(sessionId: $sessionId) }"

export const linkedAccountsQuery =
  "query LinkedAccounts { linkedAccounts { provider providerEmail connectedAt } }"

export const logoutMutation = "mutation Logout { logout }"

export const logoutAllMutation = "mutation LogoutAll { logoutAll }"
