import { SpanStatusCode, type Counter, type Histogram } from "@opentelemetry/api"

import { LogsAdapter } from "../adapters/logs"
import { MetricsAdapter } from "../adapters/metrics"
import { TracesAdapter } from "../adapters/traces"
import type { Telemetry } from "../interfaces"
import type { AuthFailureReason, CallStatus, DownstreamTarget, SpanHandle } from "../types"
import {
  ATTR_MODEL,
  ATTR_PROCEDURE,
  ATTR_REASON,
  ATTR_STATUS,
  INSTRUMENT_ANALYSIS_DURATION,
  INSTRUMENT_AUTH_FAILURES,
  INSTRUMENT_DOCUMENT_PARSER_CALLS,
  INSTRUMENT_DOCUMENT_PARSER_DURATION,
  INSTRUMENT_USERS_CALLS,
  INSTRUMENT_USERS_DURATION,
} from "./constants"

export class TelemetryService implements Telemetry {
  private readonly usersCalls: Counter
  private readonly usersDuration: Histogram
  private readonly documentParserCalls: Counter
  private readonly documentParserDuration: Histogram
  private readonly authFailures: Counter
  private readonly analysisDuration: Histogram

  constructor(
    private readonly traces: TracesAdapter,
    private readonly metrics: MetricsAdapter,
    private readonly logs: LogsAdapter,
  ) {
    const meter = metrics.getMeter()
    this.usersCalls = meter.createCounter(INSTRUMENT_USERS_CALLS)
    this.usersDuration = meter.createHistogram(INSTRUMENT_USERS_DURATION, { unit: "s" })
    this.documentParserCalls = meter.createCounter(INSTRUMENT_DOCUMENT_PARSER_CALLS)
    this.documentParserDuration = meter.createHistogram(INSTRUMENT_DOCUMENT_PARSER_DURATION, {
      unit: "s",
    })
    this.authFailures = meter.createCounter(INSTRUMENT_AUTH_FAILURES)
    this.analysisDuration = meter.createHistogram(INSTRUMENT_ANALYSIS_DURATION, { unit: "s" })
  }

  startDownstreamSpan(name: string, attributes: Record<string, string>): SpanHandle {
    const span = this.traces.getTracer().startSpan(name, { attributes })
    return {
      end: (status: CallStatus) => {
        try {
          span.setAttribute(ATTR_STATUS, status)
          span.setStatus({
            code: status === "error" ? SpanStatusCode.ERROR : SpanStatusCode.OK,
          })
        } finally {
          span.end()
        }
      },
    }
  }

  recordDownstreamCall(
    target: DownstreamTarget,
    procedure: string,
    status: CallStatus,
    durationMs: number,
  ): void {
    const durationSeconds = durationMs / 1000
    if (target === "users") {
      const attributes = { [ATTR_PROCEDURE]: procedure, [ATTR_STATUS]: status }
      this.usersCalls.add(1, attributes)
      this.usersDuration.record(durationSeconds, attributes)
    } else {
      const attributes = { [ATTR_STATUS]: status }
      this.documentParserCalls.add(1, attributes)
      this.documentParserDuration.record(durationSeconds, attributes)
    }
  }

  recordAuthFailure(reason: AuthFailureReason): void {
    this.authFailures.add(1, { [ATTR_REASON]: reason })
  }

  recordAnalysis(model: string, status: CallStatus, durationMs: number): void {
    this.analysisDuration.record(durationMs / 1000, {
      [ATTR_MODEL]: model,
      [ATTR_STATUS]: status,
    })
  }

  async shutdown(): Promise<void> {
    const errors: unknown[] = []
    for (const drain of [
      () => this.traces.shutdown(),
      () => this.metrics.shutdown(),
      () => this.logs.shutdown(),
    ]) {
      try {
        await drain()
      } catch (error) {
        errors.push(error)
      }
    }
    if (errors.length === 1) {
      throw errors[0]
    }
    if (errors.length > 1) {
      throw new AggregateError(errors, "observability drain failed")
    }
  }
}
