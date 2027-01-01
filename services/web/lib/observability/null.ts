import type { Telemetry } from "./interfaces"

export class NullTelemetry implements Telemetry {
  startDownstreamSpan() {
    return { end: () => undefined }
  }

  recordDownstreamCall() {}

  recordAuthFailure() {}

  recordAnalysis() {}

  async shutdown() {}
}
