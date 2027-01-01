export const DEFAULT_TRANSACTION_PAGE_SIZE = 10

export const TRANSACTION_PAGE_SIZE_OPTIONS = [10, 20, 50] as const

export const TRANSACTION_SEARCH_DEBOUNCE_MS = 300

export const TRANSACTION_STATUSES = [
  "billed",
  "paid",
  "pending",
  "completed",
  "past_due",
  "canceled",
  "voided",
] as const
