import { Writable } from "node:stream"

import { context } from "@opentelemetry/api"
import { SeverityNumber, type Logger } from "@opentelemetry/api-logs"
import type { Resource } from "@opentelemetry/resources"
import {
  BatchLogRecordProcessor,
  LoggerProvider,
  type LogRecordExporter,
} from "@opentelemetry/sdk-logs"

import { FLUSH_TIMEOUT_MS, METER_NAME, SCHEDULE_DELAY_MS } from "./constants"

const SEVERITY_BY_PINO_LEVEL: Record<number, { number: SeverityNumber; text: string }> = {
  60: { number: SeverityNumber.FATAL, text: "FATAL" },
  50: { number: SeverityNumber.ERROR, text: "ERROR" },
  40: { number: SeverityNumber.WARN, text: "WARN" },
  30: { number: SeverityNumber.INFO, text: "INFO" },
  20: { number: SeverityNumber.DEBUG, text: "DEBUG" },
  10: { number: SeverityNumber.TRACE, text: "TRACE" },
}

type AttributeValue = string | number | boolean | Array<string | number | boolean>

function flattenAttributes(record: Record<string, unknown>): Record<string, AttributeValue> {
  const attributes: Record<string, AttributeValue> = {}
  for (const [key, value] of Object.entries(record)) {
    if (key === "level" || key === "time" || key === "message") continue
    if (
      typeof value === "string" ||
      typeof value === "number" ||
      typeof value === "boolean"
    ) {
      attributes[key] = value
    } else if (
      Array.isArray(value) &&
      value.every((item) => ["string", "number", "boolean"].includes(typeof item))
    ) {
      attributes[key] = value as Array<string | number | boolean>
    } else if (value !== null && typeof value === "object") {
      for (const [subKey, subValue] of Object.entries(value)) {
        if (
          typeof subValue === "string" ||
          typeof subValue === "number" ||
          typeof subValue === "boolean"
        ) {
          attributes[`${key}.${subKey}`] = subValue
        } else if (subValue !== undefined) {
          attributes[`${key}.${subKey}`] = JSON.stringify(subValue)
        }
      }
    } else if (value !== undefined) {
      attributes[key] = JSON.stringify(value)
    }
  }
  return attributes
}

class PinoBridgeStream extends Writable {
  private buffer = ""

  constructor(private readonly onRecord: (record: Record<string, unknown>) => void) {
    super()
  }

  override _write(
    chunk: Buffer | string,
    _encoding: BufferEncoding,
    callback: (error?: Error | null) => void,
  ) {
    this.buffer += chunk.toString()
    let newline = this.buffer.indexOf("\n")
    while (newline >= 0) {
      const line = this.buffer.slice(0, newline)
      this.buffer = this.buffer.slice(newline + 1)
      if (line.trim()) {
        try {
          this.onRecord(JSON.parse(line) as Record<string, unknown>)
        } catch {
          // A malformed redirected line must never break logging.
        }
      }
      newline = this.buffer.indexOf("\n")
    }
    callback()
  }
}

export class LogsAdapter {
  private provider: LoggerProvider | null = null
  private otelLogger: Logger | null = null

  constructor(private readonly exporter: LogRecordExporter) {}

  start(resource: Resource): void {
    if (this.provider) {
      throw new Error("logs adapter already started")
    }
    this.provider = new LoggerProvider({
      resource,
      processors: [
        new BatchLogRecordProcessor({
          exporter: this.exporter,
          scheduledDelayMillis: SCHEDULE_DELAY_MS,
          exportTimeoutMillis: FLUSH_TIMEOUT_MS,
        }),
      ],
    })
    this.otelLogger = this.provider.getLogger(METER_NAME)
  }

  getBridgeStream(): Writable {
    return new PinoBridgeStream((record) => this.emit(record))
  }

  private emit(record: Record<string, unknown>): void {
    if (!this.otelLogger) return
    const level = typeof record.level === "number" ? record.level : 30
    const severity = SEVERITY_BY_PINO_LEVEL[level] ?? SEVERITY_BY_PINO_LEVEL[30]
    this.otelLogger.emit({
      severityNumber: severity.number,
      severityText: severity.text,
      body: typeof record.message === "string" ? record.message : "",
      attributes: flattenAttributes(record),
      context: context.active(),
    })
  }

  async shutdown(): Promise<void> {
    const provider = this.provider
    if (!provider) return
    this.provider = null
    this.otelLogger = null
    await provider.shutdown()
  }
}
