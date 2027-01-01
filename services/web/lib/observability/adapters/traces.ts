import type { Tracer } from "@opentelemetry/api"
import type { Resource } from "@opentelemetry/resources"
import {
  BasicTracerProvider,
  BatchSpanProcessor,
  ParentBasedSampler,
  TraceIdRatioBasedSampler,
  type SpanExporter,
} from "@opentelemetry/sdk-trace-base"

import { FLUSH_TIMEOUT_MS, METER_NAME, SCHEDULE_DELAY_MS } from "./constants"

export class TracesAdapter {
  private provider: BasicTracerProvider | null = null

  constructor(private readonly exporter: SpanExporter) {}

  start(resource: Resource, traceSampleRatio: number): void {
    if (this.provider) {
      throw new Error("traces adapter already started")
    }
    this.provider = new BasicTracerProvider({
      resource,
      sampler: new ParentBasedSampler({
        root: new TraceIdRatioBasedSampler(traceSampleRatio),
      }),
      spanProcessors: [
        new BatchSpanProcessor(this.exporter, {
          scheduledDelayMillis: SCHEDULE_DELAY_MS,
          exportTimeoutMillis: FLUSH_TIMEOUT_MS,
        }),
      ],
    })
  }

  getTracer(): Tracer {
    if (!this.provider) {
      throw new Error("traces adapter not started")
    }
    return this.provider.getTracer(METER_NAME)
  }

  getProvider(): BasicTracerProvider | null {
    return this.provider
  }

  async shutdown(): Promise<void> {
    const provider = this.provider
    if (!provider) return
    this.provider = null
    await provider.shutdown()
  }
}
