import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { MAX_TEXT_LENGTH, MIN_TEXT_LENGTH } from "@/features/chat/constants"
import type { AnalysisStreamEvent } from "@/features/chat/services/analysis/types"
import type { AnalysisErrorKind, ChatModel } from "@/features/chat/types"
import { getModelDisplayName } from "@/features/chat/utils/formatting"
import { toAnalysisResult, toSavedAnalysisResult } from "@/features/chat/utils/mappers/to-analysis-result"
import {
  analyzeDocument,
  createChat,
  getChatHistory,
  saveAnalysisMessage,
  saveUserMessage,
} from "@/lib/users/client"
import { getLogger } from "@/lib/observability/logger"
import { UsersServiceError } from "@/lib/users/errors"
import { withAuth } from "@/lib/users/session"

const log = getLogger({ module: "analyze" })

const UNAVAILABLE_MESSAGE = "Analysis is temporarily unavailable. Please try again later."
const PERSISTENCE_FAILED_MESSAGE = "Chat could not be saved. Please try again later."
const RATE_LIMITED_MESSAGE = "Too many requests. Please wait a moment and try again."
const CANCELLED_MESSAGE = "Analysis cancelled by user."

const RATE_LIMIT_RETRY_DELAYS_MS = [500, 1500, 3000, 4000] as const

const ANALYSIS_STATE = {
  running: "ANALYSIS_STATE_RUNNING",
  completed: "ANALYSIS_STATE_COMPLETED",
  failed: "ANALYSIS_STATE_FAILED",
  cancelled: "ANALYSIS_STATE_CANCELLED",
} as const

const ANALYSIS_MODEL: Record<ChatModel, string> = {
  spark: "MODEL_SPARK",
  flare: "MODEL_FLARE",
}

function isAbortError(error: unknown): boolean {
  return (
    (error instanceof DOMException && error.name === "AbortError") ||
    (typeof error === "object" &&
      error !== null &&
      "name" in error &&
      (error as { name?: unknown }).name === "AbortError")
  )
}

function isRateLimitedError(error: unknown): error is UsersServiceError {
  return error instanceof UsersServiceError && error.code === "resource_exhausted"
}

// The users service maps both the burst limiter and its daily usage gate to
// resource_exhausted; the exact message is the only distinction on the wire.
function isUsageLimitError(error: unknown): error is UsersServiceError {
  return isRateLimitedError(error) && error.message === "usage limit exceeded"
}

function sleep(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    if (signal.aborted) {
      resolve()
      return
    }
    const timer = setTimeout(() => {
      signal.removeEventListener("abort", onAbort)
      resolve()
    }, ms)
    const onAbort = () => {
      clearTimeout(timer)
      resolve()
    }
    signal.addEventListener("abort", onAbort, { once: true })
  })
}

// The users-service limiter refuses before the handler runs, so a
// resource_exhausted refusal has no side effects to undo, and the save
// RPCs are idempotent by message id. Retrying them after a short wait
// absorbs a momentary budget exhaustion instead of failing the request.
async function callWithRateLimitRetry<T>(
  signal: AbortSignal,
  operation: () => Promise<T>,
): Promise<T> {
  for (let attempt = 0; ; attempt++) {
    try {
      return await operation()
    } catch (error) {
      if (
        !isRateLimitedError(error) ||
        signal.aborted ||
        attempt >= RATE_LIMIT_RETRY_DELAYS_MS.length
      ) {
        throw error
      }
      await sleep(RATE_LIMIT_RETRY_DELAYS_MS[attempt], signal)
      if (signal.aborted) throw error
    }
  }
}

function isChatModel(value: unknown): value is "spark" | "flare" {
  return value === "spark" || value === "flare"
}

function readOptionalId(payload: object, field: string): string | undefined {
  if (!(field in payload)) return undefined
  const value = (payload as Record<string, unknown>)[field]
  return typeof value === "string" && value.length > 0 ? value : undefined
}

function hasInvalidOptionalId(payload: object, field: string): boolean {
  if (!(field in payload)) return false
  const value = (payload as Record<string, unknown>)[field]
  return typeof value !== "string" || value.length === 0
}

function toStreamError(
  error: unknown,
  model: ChatModel,
): { message: string; kind?: AnalysisErrorKind } {
  if (error instanceof UsersServiceError) {
    if (error.code === "failed_precondition") {
      return {
        message: `Model not available. The ${getModelDisplayName(model)} model is not serving requests right now.`,
      }
    }
    if (error.code === "invalid_argument") {
      return { message: "The text could not be analyzed. Please check your text and try again." }
    }
    if (isUsageLimitError(error)) {
      return {
        message: "Daily usage limit reached. Please try again later.",
        kind: "usage_limit_exceeded",
      }
    }
    if (isRateLimitedError(error)) {
      return { message: RATE_LIMITED_MESSAGE, kind: "rate_limited" }
    }
  }
  return { message: error instanceof Error ? error.message : UNAVAILABLE_MESSAGE }
}

export async function POST(request: NextRequest) {
  return withAuth(request, async (sessionId) => {
    const payload: unknown = await request.json().catch(() => null)
    if (
      payload === null ||
      typeof payload !== "object" ||
      !("text" in payload) ||
      typeof payload.text !== "string" ||
      !("model" in payload) ||
      !isChatModel(payload.model) ||
      hasInvalidOptionalId(payload, "chatId") ||
      hasInvalidOptionalId(payload, "userMessageId") ||
      hasInvalidOptionalId(payload, "assistantMessageId")
    ) {
      return NextResponse.json({ error: "A text and model payload is required." }, { status: 400 })
    }

    const { text, model } = payload
    if (text.trim().length < MIN_TEXT_LENGTH) {
      return NextResponse.json(
        { error: `Text is too short. Use at least ${MIN_TEXT_LENGTH} characters.` },
        { status: 400 },
      )
    }
    if (text.length > MAX_TEXT_LENGTH) {
      return NextResponse.json(
        { error: `Text is too large. Use at most ${MAX_TEXT_LENGTH} characters.` },
        { status: 413 },
      )
    }

    const chatId = readOptionalId(payload, "chatId")
    const userMessageId = readOptionalId(payload, "userMessageId") ?? crypto.randomUUID()
    const assistantMessageId =
      readOptionalId(payload, "assistantMessageId") ?? crypto.randomUUID()

    const encoder = new TextEncoder()
    let streamClosed = false
    const stream = new ReadableStream<Uint8Array>({
      start(controller) {
        const closeStream = () => {
          if (streamClosed) return
          streamClosed = true
          try {
            controller.close()
          } catch {
            // The runtime already closed the controller on client disconnect.
          }
        }

        const send = (event: AnalysisStreamEvent) => {
          if (streamClosed || request.signal.aborted) return
          try {
            controller.enqueue(encoder.encode(`${JSON.stringify(event)}\n`))
          } catch {
            streamClosed = true
          }
        }

        void (async () => {
          try {
            let resolvedChatId: string
            let effectiveUserMessageId = userMessageId
            try {
              if (chatId) {
                resolvedChatId = chatId
              } else {
                resolvedChatId = (
                  await callWithRateLimitRetry(request.signal, () =>
                    createChat(sessionId, text),
                  )
                ).id
                // CreateChat already stored the initial message (with a
                // server-generated id); adopt it instead of saving a copy.
                try {
                  const initial = (await getChatHistory(sessionId, resolvedChatId, { limit: 1 }))
                    .messages?.find((message) => message.role === "ROLE_USER")
                  if (initial?.id) {
                    effectiveUserMessageId = initial.id
                  }
                } catch (error) {
                  log.error(
                    { err: error, stage: "initial-lookup" },
                    "analysis initial message lookup failed",
                  )
                }
              }
              if (effectiveUserMessageId === userMessageId) {
                await callWithRateLimitRetry(request.signal, () =>
                  saveUserMessage(sessionId, {
                    chatId: resolvedChatId,
                    content: text,
                    messageId: userMessageId,
                  }),
                )
              }
              await callWithRateLimitRetry(request.signal, () =>
                saveAnalysisMessage(sessionId, {
                  chatId: resolvedChatId,
                  messageId: assistantMessageId,
                  state: ANALYSIS_STATE.running,
                  model: ANALYSIS_MODEL[model],
                  sourceMessageId: effectiveUserMessageId,
                }),
              )
            } catch (error) {
              if (request.signal.aborted || isAbortError(error)) {
                log.debug(
                  { stage: "persistence", reason: "aborted" },
                  "analysis persistence aborted by client",
                )
                return
              }
              if (isRateLimitedError(error)) {
                log.warn(
                  { code: error.code, stage: "persistence" },
                  "analysis persistence rate limited",
                )
                send({ type: "error", message: RATE_LIMITED_MESSAGE, kind: "rate_limited" })
                return
              }
              log.error({ err: error, stage: "persistence" }, "analysis persistence failed")
              send({ type: "error", message: PERSISTENCE_FAILED_MESSAGE })
              return
            }

            send({
              type: "accepted",
              chatId: resolvedChatId,
              userMessageId: effectiveUserMessageId,
            })

            const saveTerminal = async (
              state: string,
              terminal: { error?: string; result?: ReturnType<typeof toSavedAnalysisResult> },
            ) => {
              try {
                await callWithRateLimitRetry(request.signal, () =>
                  saveAnalysisMessage(sessionId, {
                    chatId: resolvedChatId,
                    messageId: assistantMessageId,
                    state,
                    model: ANALYSIS_MODEL[model],
                    sourceMessageId: effectiveUserMessageId,
                    error: terminal.error,
                    result: terminal.result,
                  }),
                )
              } catch (error) {
                if (isRateLimitedError(error)) {
                  log.warn(
                    { code: error.code, stage: "terminal-save" },
                    "analysis terminal save rate limited",
                  )
                } else {
                  log.error(
                    { err: error, stage: "terminal-save" },
                    "analysis terminal save failed",
                  )
                }
              }
            }

            let cancelled = false
            try {
              for await (const event of analyzeDocument(
                sessionId,
                { text, modelId: model },
                request.signal,
              )) {
                if (request.signal.aborted) {
                  cancelled = true
                  break
                }
                if ("started" in event) {
                  send({
                    type: "started",
                    totalChars: event.started.totalChars ?? text.length,
                    totalChunks: event.started.totalChunks ?? 0,
                  })
                } else if ("progress" in event) {
                  send({
                    type: "progress",
                    processedChunks: event.progress.processedChunks ?? 0,
                    totalChunks: event.progress.totalChunks ?? 0,
                  })
                } else {
                  const result = toAnalysisResult(event.result)
                  await saveTerminal(ANALYSIS_STATE.completed, {
                    result: toSavedAnalysisResult(result),
                  })
                  send({ type: "final", result })
                }
              }
            } catch (error) {
              if (request.signal.aborted || isAbortError(error)) {
                cancelled = true
              } else {
                if (isRateLimitedError(error)) {
                  log.warn({ code: error.code, stage: "stream" }, "analysis stream rate limited")
                } else {
                  log.error({ err: error, stage: "stream" }, "analysis stream failed")
                }
                const { message, kind } = toStreamError(error, model)
                await saveTerminal(ANALYSIS_STATE.failed, { error: message })
                send({ type: "error", message, kind })
                return
              }
            }

            if (cancelled) {
              log.warn({ stage: "stream", reason: "aborted" }, "analysis stream aborted by client")
              await saveTerminal(ANALYSIS_STATE.cancelled, { error: CANCELLED_MESSAGE })
            }
          } finally {
            closeStream()
          }
        })()
      },
      cancel() {
        streamClosed = true
      },
    })

    return new Response(stream, {
      headers: {
        "Content-Type": "application/x-ndjson",
        "Cache-Control": "no-cache",
      },
    })
  })
}
