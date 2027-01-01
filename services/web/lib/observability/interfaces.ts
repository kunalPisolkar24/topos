import type { AuthFailureReason, CallStatus, DownstreamTarget, SpanHandle } from "./types"

// Telemetry is the app-facing seam; no OTel import reaches it.
export interface Telemetry {
  startDownstreamSpan(name: string, attributes: Record<string, string>): SpanHandle

  recordDownstreamCall(
    target: DownstreamTarget,
    procedure: string,
    status: CallStatus,
    durationMs: number,
  ): void

  recordAuthFailure(reason: AuthFailureReason): void

  recordAnalysis(model: string, status: CallStatus, durationMs: number): void

  // Shutdown drains spans, metrics, and logs; export leftovers never fail the process.
  shutdown: () => Promise<void>
}
