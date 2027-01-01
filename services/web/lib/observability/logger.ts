import { Writable } from "node:stream"

import pino from "pino"

const bridgeSlot: { stream: Writable | null } = { stream: null }

class BridgeForwarder extends Writable {
  override _write(
    chunk: Buffer | string,
    _encoding: BufferEncoding,
    callback: (error?: Error | null) => void,
  ) {
    try {
      bridgeSlot.stream?.write(chunk)
    } catch {
      // A broken bridge must never fail a log call; stdout still records.
    }
    callback()
  }
}

const destinations = pino.multistream([
  { stream: process.stdout },
  { stream: new BridgeForwarder() },
])

const logger = pino(
  {
    level: process.env.LOG_LEVEL ?? "info",
    timestamp: pino.stdTimeFunctions.isoTime,
    messageKey: "message",
    redact: {
      paths: [
        "req.headers.authorization",
        "req.headers.cookie",
        "headers.authorization",
        "headers.cookie",
        "headers.x-api-key",
        "password",
        "token",
        "secret",
        "apiKey",
        "*.password",
        "*.token",
        "*.secret",
        "*.apiKey",
        "*.*.password",
        "*.*.token",
        "*.*.secret",
        "*.*.apiKey",
      ],
      censor: "[redacted]",
    },
    serializers: {
      err: pino.stdSerializers.err,
    },
  },
  destinations,
)

export function getLogger(bindings?: Record<string, unknown>): pino.Logger {
  return bindings ? logger.child(bindings) : logger
}

export function attachLogBridge(stream: Writable): void {
  bridgeSlot.stream = stream
}

export function setLogLevel(level: string): void {
  logger.level = level
}
