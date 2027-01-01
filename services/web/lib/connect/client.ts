import { CALL_ERROR, CALL_SUCCESS } from "../observability/constants"
import { getLogger } from "../observability/logger"
import { getTelemetry } from "../observability/observability"
import { ConnectError } from "./errors"
import type { CreateConnectClientOptions } from "./interfaces"
import type { ConnectClient, ConnectErrorPayload } from "./types"
import type { CallStatus } from "../observability/types"

const log = getLogger({ module: "connect" })

const FRAME_HEADER_BYTES = 5
const TRAILER_FLAG = 0x02

type TrailerFrame = {
  error?: { code?: string; message?: string }
}

function frameRequest(body: object): Uint8Array {
  const payload = new TextEncoder().encode(JSON.stringify(body))
  const framed = new Uint8Array(FRAME_HEADER_BYTES + payload.length)
  new DataView(framed.buffer).setUint32(1, payload.length, false)
  framed.set(payload, FRAME_HEADER_BYTES)
  return framed
}

function concatBytes(left: Uint8Array, right: Uint8Array): Uint8Array {
  const combined = new Uint8Array(left.length + right.length)
  combined.set(left)
  combined.set(right, left.length)
  return combined
}

export function createConnectClient({
  baseUrl,
  headers = {},
}: CreateConnectClientOptions): ConnectClient {
  const root = baseUrl.replace(/\/$/, "")

  return {
    async call<T>(
      procedure: string,
      body: object,
      extraHeaders: Record<string, string> = {},
    ): Promise<T> {
      const telemetry = getTelemetry()
      const span = telemetry.startDownstreamSpan(`users ${procedure}`, {
        procedure,
        target: "users",
      })
      const startedAt = performance.now()
      let status: CallStatus = CALL_SUCCESS
      try {
        const response = await fetch(`${root}${procedure}`, {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            "Connect-Protocol-Version": "1",
            ...headers,
            ...extraHeaders,
          },
          body: JSON.stringify(body),
          cache: "no-store",
        })

        if (!response.ok) {
          const payload = (await response.json().catch(() => null)) as ConnectErrorPayload | null
          throw new ConnectError(
            payload?.code ?? "unknown",
            payload?.message ?? `service returned ${response.status}`,
            response.status,
            response.headers.get("oauth-error") ?? undefined,
          )
        }

        return (await response.json()) as T
      } catch (error) {
        status = CALL_ERROR
        if (error instanceof ConnectError) {
          if (error.status >= 500) {
            log.error(
              { procedure, status: error.status, code: error.code },
              "downstream users service call failed",
            )
          }
        } else {
          log.error({ err: error, procedure }, "downstream users service call failed")
        }
        throw error
      } finally {
        telemetry.recordDownstreamCall("users", procedure, status, performance.now() - startedAt)
        span.end(status)
      }
    },

    async *stream<T>(
      procedure: string,
      body: object,
      extraHeaders: Record<string, string> = {},
      signal?: AbortSignal,
    ): AsyncGenerator<T> {
      const telemetry = getTelemetry()
      const span = telemetry.startDownstreamSpan(`users ${procedure}`, {
        procedure,
        target: "users",
      })
      const startedAt = performance.now()
      let status: CallStatus = CALL_SUCCESS
      try {
        const response = await fetch(`${root}${procedure}`, {
          method: "POST",
          headers: {
            "Content-Type": "application/connect+json",
            "Connect-Protocol-Version": "1",
            ...headers,
            ...extraHeaders,
          },
          body: frameRequest(body) as BodyInit,
          signal,
          cache: "no-store",
        })

        if (!response.ok) {
          const payload = (await response.json().catch(() => null)) as ConnectErrorPayload | null
          throw new ConnectError(
            payload?.code ?? "unknown",
            payload?.message ?? `service returned ${response.status}`,
            response.status,
            response.headers.get("oauth-error") ?? undefined,
          )
        }

        if (!response.body) {
          throw new ConnectError("unknown", "service returned an empty stream", response.status)
        }

        const reader = response.body.getReader()
        const decoder = new TextDecoder()
        let buffer: Uint8Array = new Uint8Array(0)

        try {
          for (;;) {
            const { done, value } = await reader.read()
            if (done) break
            if (!value) continue

            buffer = concatBytes(buffer, value)

            while (buffer.length >= FRAME_HEADER_BYTES) {
              const flags = buffer[0]
              const length = new DataView(
                buffer.buffer,
                buffer.byteOffset + 1,
                4,
              ).getUint32(0, false)

              if (buffer.length < FRAME_HEADER_BYTES + length) break

              const payload = buffer.subarray(
                FRAME_HEADER_BYTES,
                FRAME_HEADER_BYTES + length,
              )
              buffer = buffer.subarray(FRAME_HEADER_BYTES + length)

              const parsed: unknown = JSON.parse(decoder.decode(payload))
              if (flags & TRAILER_FLAG) {
                const trailer = parsed as TrailerFrame
                if (trailer.error) {
                  throw new ConnectError(
                    trailer.error.code ?? "unknown",
                    trailer.error.message ?? "stream failed",
                    response.status,
                  )
                }
                return
              }

              yield parsed as T
            }
          }
        } finally {
          reader.releaseLock()
        }

        if (buffer.length > 0) {
          throw new ConnectError("unknown", "stream ended mid-frame", response.status)
        }
      } catch (error) {
        status = CALL_ERROR
        throw error
      } finally {
        telemetry.recordDownstreamCall("users", procedure, status, performance.now() - startedAt)
        span.end(status)
      }
    },
  }
}
