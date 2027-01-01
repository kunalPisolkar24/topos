export type UsersServiceUser = {
  id: string
  email: string
  name?: string
  firstName?: string
  lastName?: string
  image?: string
  emailVerified?: boolean
  createdAt?: string
}

export type AuthSession = {
  sessionId: string
  user: UsersServiceUser
}

export type Usage = {
  dailyCount: number
  totalCount: number
  remaining: number
  dailyLimit: number
  premium: boolean
}

// proto3 JSON omits zero-valued scalars, and int64 fields arrive as strings,
// so the wire shape has absent or string counts where Usage has numbers.
export type UsageResponse = {
  dailyCount?: number | string
  totalCount?: number | string
  remaining?: number | string
  dailyLimit?: number | string
  premium?: boolean
}

export type Subscription = {
  id: string
  status: string
  priceId: string
  customerId: string
  environment: string
  currencyCode: string
  currentPeriodStart: string | null
  currentPeriodEnd: string | null
  nextBilledAt: string | null
  scheduledAction: string | null
  scheduledEffectiveAt: string | null
  scheduledResumeAt: string | null
  cancelRequestedAt: string | null
  canceledAt: string | null
  pausedAt: string | null
  startedAt: string | null
  address: BillingAddress | null
}

// proto3 JSON omits empty fields, so the wire shape has absent strings
// where Subscription has "" or null.
export type SubscriptionResponse = {
  id?: string
  status?: string
  priceId?: string
  customerId?: string
  environment?: string
  currencyCode?: string
  currentPeriodStart?: string
  currentPeriodEnd?: string
  nextBilledAt?: string
  scheduledAction?: string
  scheduledEffectiveAt?: string
  scheduledResumeAt?: string
  cancelRequestedAt?: string
  canceledAt?: string
  pausedAt?: string
  startedAt?: string
  address?: BillingAddressResponse
}

export type BillingAddress = {
  addressId: string
  countryCode: string
  firstLine: string
  secondLine: string
  region: string
  city: string
  postalCode: string
  description: string
  status: string
}

// proto3 JSON omits empty fields, so the wire shape has absent strings
// where BillingAddress has "".
export type BillingAddressResponse = {
  addressId?: string
  countryCode?: string
  firstLine?: string
  secondLine?: string
  region?: string
  city?: string
  postalCode?: string
  description?: string
  status?: string
}

export type PaymentMethod = {
  id: string
  customerId: string
  type: string
  brand: string
  last4: string
  expiryMonth: number
  expiryYear: number
  paypalEmail: string
  environment: string
  savedAt: string | null
}

// proto3 JSON omits empty fields, so the wire shape has absent strings
// and counts where PaymentMethod has "" or 0.
export type PaymentMethodResponse = {
  id?: string
  customerId?: string
  type?: string
  brand?: string
  last4?: string
  expiryMonth?: number | string
  expiryYear?: number | string
  paypalEmail?: string
  environment?: string
  savedAt?: string
}

export type ListPaymentMethodsResponse = {
  paymentMethods?: PaymentMethodResponse[]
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

export type ListLinkedAccountsResponse = {
  accounts?: LinkedAccountResponse[]
}

export type PaymentTransaction = {
  id: string
  status: string
  subscriptionId: string
  customerId: string
  addressId: string
  origin: string
  invoiceNumber: string
  currencyCode: string
  subtotalMinor: number
  discountMinor: number
  taxMinor: number
  totalMinor: number
  billedAt: string | null
  environment: string
  invoiceAvailable: boolean
}

// proto3 JSON omits empty fields, and int64 minor amounts arrive as strings,
// so the wire shape has absent strings and counts where PaymentTransaction
// has "" or 0.
export type PaymentTransactionResponse = {
  id?: string
  status?: string
  subscriptionId?: string
  customerId?: string
  addressId?: string
  origin?: string
  invoiceNumber?: string
  currencyCode?: string
  subtotalMinor?: number | string
  discountMinor?: number | string
  taxMinor?: number | string
  totalMinor?: number | string
  billedAt?: string
  environment?: string
  invoiceAvailable?: boolean
}

export type ListTransactionsResponse = {
  transactions?: PaymentTransactionResponse[]
  totalCount?: number | string
  offset?: number | string
  pageSize?: number | string
}

export type PaymentTransactionList = {
  transactions: PaymentTransaction[]
  totalCount: number
  offset: number
  pageSize: number
}

export type TransactionInvoiceURLResponse = {
  url?: string
  expiresAt?: string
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
