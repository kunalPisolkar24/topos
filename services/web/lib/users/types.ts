export type UsersServiceUser = {
  id: string
  email: string
  username?: string
  name?: string
  firstName?: string
  lastName?: string
  image?: string
  emailVerified?: boolean
  createdAt?: string
}

export type UsersServiceUserWire = {
  id: string
  email: string
  username?: string | null
  name?: string | null
  firstName?: string | null
  lastName?: string | null
  avatarUrl?: string | null
  emailVerified?: boolean
  createdAt?: string
}

export type AuthSessionWire = {
  sessionId: string
  user: UsersServiceUserWire
}

export type AuthSession = {
  sessionId: string
  user: UsersServiceUser
}

export type SessionSummary = {
  id: string
  createdAt?: string
  lastSeenAt?: string
  expiresAt?: string
  ipAddress?: string
  browser?: string
  browserVersion?: string
  os?: string
  deviceType?: string
  countryCode?: string
  city?: string
  current?: boolean
}

// End-user metadata forwarded to the users service so sessions are recorded
// against the real client, not this BFF. The users service reads these as
// X-Client-IP / X-Client-User-Agent.
export type ClientInfo = {
  ipAddress?: string
  userAgent?: string
}

export type OAuthSignInInput =
  | { provider: "google"; idToken: string }
  | { provider: "github"; accessToken: string }

export type OAuthProvider = OAuthSignInInput["provider"]

export type LinkedAccount = {
  provider: OAuthProvider
  providerEmail: string
  connectedAt: string | null
}

export type LinkedAccountResponse = {
  provider?: string
  providerEmail?: string
  connectedAt?: string
}

export type AnalyzeDocumentInput = {
  text: string
  modelId: string
}

// Scores arrive as percentages (0-100) on the inference wire.
export type InferenceDetectionResult = {
  modelId?: string
  isAiGenerated?: boolean
  confidenceScore?: number
  aiConfidence?: number
  humanConfidence?: number
  highlightSpans?: {
    charStart?: number
    charEnd?: number
    aiConfidence?: number
  }[]
}

export type InferenceAnalyzeEvent =
  | { started: { totalChars?: number; totalChunks?: number } }
  | { progress: { processedChunks?: number; totalChunks?: number } }
  | { result: InferenceDetectionResult }

export type SaveUserMessageInput = {
  chatId: string
  content: string
  messageId: string
}

export type SavedAnalysisResult = {
  label: string
  confidence: number
  scores: { ai: number; human: number }
  highlights: {
    charStart: number
    charEnd: number
    aiConfidence: number
    label: string
  }[]
}

export type StoredAnalysisResult = {
  label?: string
  confidence?: number
  scores?: { ai?: number; human?: number }
  highlights?: {
    charStart?: number
    charEnd?: number
    aiConfidence?: number
    label?: string
  }[]
}

export type StoredAnalysis = {
  state?: string
  model?: string
  sourceMessageId?: string
  error?: string
  result?: StoredAnalysisResult
}

export type StoredMessage = {
  id?: string
  chatId?: string
  role?: string
  content?: string
  analysis?: StoredAnalysis
  createdAt?: string
}

export type GetChatHistoryResponse = {
  messages?: StoredMessage[]
  nextCursor?: string
}

export type ChatSummary = {
  id: string
  title: string
  updatedAt: string | null
}

// proto3 JSON omits empty fields, so the wire shape has absent strings
// where ChatSummary has "" or null.
export type ChatSummaryResponse = {
  id?: string
  title?: string
  updatedAt?: string
}

export type ListChatsResponse = {
  chats?: ChatSummaryResponse[]
  nextCursor?: string
}

export type SaveAnalysisMessageInput = {
  chatId: string
  messageId: string
  state: string
  model: string
  sourceMessageId: string
  error?: string
  result?: SavedAnalysisResult
}
