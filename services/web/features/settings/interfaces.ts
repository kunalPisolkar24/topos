export interface UserProfile {
  id: string
  name: string
  firstName: string
  lastName: string
  email: string
  image: string | null
  createdAt: string | null
  emailVerified: boolean
}

export interface UserSession {
  id: string
  createdAt: string | null
  lastSeenAt: string | null
  expiresAt: string | null
  ipAddress: string
  browser: string
  browserVersion: string
  os: string
  deviceType: string
  countryCode: string
  city: string
  current: boolean
}
