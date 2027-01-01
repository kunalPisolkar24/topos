import type { Meter } from "@opentelemetry/api"
import type { Resource } from "@opentelemetry/resources"
import {
  MeterProvider,
  PeriodicExportingMetricReader,
  type PushMetricExporter,
} from "@opentelemetry/sdk-metrics"

import { EXPORT_INTERVAL_MS, FLUSH_TIMEOUT_MS, METER_NAME } from "./constants"

export class MetricsAdapter {
  private provider: MeterProvider | null = null

  constructor(private readonly exporter: PushMetricExporter) {}

  start(resource: Resource): void {
    if (this.provider) {
      throw new Error("metrics adapter already started")
    }
    this.provider = new MeterProvider({
      resource,
      readers: [
        new PeriodicExportingMetricReader({
          exporter: this.exporter,
          exportIntervalMillis: EXPORT_INTERVAL_MS,
          exportTimeoutMillis: FLUSH_TIMEOUT_MS,
        }),
      ],
    })
  }

  getMeter(): Meter {
    if (!this.provider) {
      throw new Error("metrics adapter not started")
    }
    return this.provider.getMeter(METER_NAME)
  }

  getProvider(): MeterProvider | null {
    return this.provider
  }

  async shutdown(): Promise<void> {
    const provider = this.provider
    if (!provider) return
    this.provider = null
    await provider.shutdown()
  }
}
