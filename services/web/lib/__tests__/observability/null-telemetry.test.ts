// @vitest-environment node
import { describe, expect, it } from "vitest"

import type { Telemetry } from "@/lib/observability/interfaces"
import { NullTelemetry } from "@/lib/observability/null"

describe("NullTelemetry", () => {
  it("all recording methods are no-ops and span handle end is safe", async () => {
    const telemetry: Telemetry = new NullTelemetry()
    expect(() => {
      telemetry.recordDownstreamCall("users", "P", "success", 1)
      telemetry.recordDownstreamCall("document-parser", "P", "error", 2)
      telemetry.recordAuthFailure("invalid_credentials")
      telemetry.recordAnalysis("m", "success", 3)
    }).not.toThrow()
    const handle = telemetry.startDownstreamSpan("x", { a: "b" })
    expect(() => handle.end("success")).not.toThrow()
    expect(() => handle.end("error")).not.toThrow()
    await expect(telemetry.shutdown()).resolves.toBeUndefined()
  })
})
