import { getLogger, setLogLevel } from "./logger"
import type { Telemetry } from "./interfaces"
import { NullTelemetry } from "./null"
import type { ObservabilityInputs } from "./otel/inputs"

type BootObservabilityInputs = Omit<ObservabilityInputs, "endpoint" | "licenseKey"> & {
  endpoint?: string
  licenseKey?: string
}

let active: Telemetry = new NullTelemetry()
let bootPromise: Promise<Telemetry> | null = null
let signalsRegistered = false

export function getTelemetry(): Telemetry {
  return active
}

function registerSignalHandlers(telemetry: Telemetry): void {
  if (signalsRegistered) return
  signalsRegistered = true
  const log = getLogger({ module: "observability" })
  const drain = () => {
    void telemetry.shutdown().catch((error: unknown) => {
      log.warn({ err: error }, "observability shutdown drain failed")
    })
  }
  process.once("SIGTERM", drain)
  process.once("SIGINT", drain)
}

// One env var selects the realization: a blank endpoint means NullTelemetry
// with zero SDK objects and identical call sites. The wired build is loaded
// dynamically so the null path never touches the SDK.
async function doBoot(inputs: BootObservabilityInputs): Promise<Telemetry> {
  setLogLevel(inputs.logLevel)
  const log = getLogger({ module: "observability" })

  if (!inputs.endpoint) {
    if (inputs.environmentType === "prod") {
      log.warn(
        { realization: "null" },
        "observability endpoint not set; telemetry disabled (null realization) in prod",
      )
    } else {
      log.info({ realization: "null" }, "observability disabled (null realization)")
    }
    active = new NullTelemetry()
    return active
  }

  if (!inputs.licenseKey || inputs.licenseKey.length < 16) {
    throw new Error(
      "OTEL_EXPORTER_OTLP_ENDPOINT is set, so NEW_RELIC_LICENSE_KEY must be at least 16 characters (the ingest license key)",
    )
  }

  const { boot } = await import("./otel/boot")
  active = boot({ ...inputs, endpoint: inputs.endpoint, licenseKey: inputs.licenseKey })
  registerSignalHandlers(active)
  return active
}

export function bootObservability(inputs: BootObservabilityInputs): Promise<Telemetry> {
  if (!bootPromise) {
    bootPromise = doBoot(inputs).catch((error: unknown) => {
      bootPromise = null
      throw error
    })
  }
  return bootPromise
}
