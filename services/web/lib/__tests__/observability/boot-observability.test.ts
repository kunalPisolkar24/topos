// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

const mocks = vi.hoisted(() => ({
  info: vi.fn(),
  warn: vi.fn(),
  error: vi.fn(),
  setLogLevel: vi.fn(),
  boot: vi.fn(),
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ info: mocks.info, warn: mocks.warn, error: mocks.error }),
  setLogLevel: mocks.setLogLevel,
}))

vi.mock("@/lib/observability/otel/boot", () => ({ boot: mocks.boot }))

const baseInputs = {
  serviceName: "web",
  serviceVersion: "1.2.3",
  environmentType: "dev",
  traceSampleRatio: 0.5,
  logLevel: "debug",
}

async function load() {
  vi.resetModules()
  return import("@/lib/observability/observability")
}

describe("bootObservability", () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
    process.removeAllListeners("SIGTERM")
    process.removeAllListeners("SIGINT")
  })

  it("no endpoint in dev logs info and installs NullTelemetry", async () => {
    const { bootObservability, getTelemetry } = await load()
    const telemetry = await bootObservability({ ...baseInputs })
    expect(telemetry.constructor.name).toBe("NullTelemetry")
    expect(getTelemetry()).toBe(telemetry)
    expect(mocks.info).toHaveBeenCalledWith(
      { realization: "null" },
      "observability disabled (null realization)",
    )
    expect(mocks.warn).not.toHaveBeenCalled()
    expect(mocks.setLogLevel).toHaveBeenCalledWith("debug")
    expect(mocks.boot).not.toHaveBeenCalled()
    await expect(telemetry.shutdown()).resolves.toBeUndefined()
  })

  it("no endpoint in prod logs warn instead of info", async () => {
    const { bootObservability } = await load()
    await bootObservability({ ...baseInputs, environmentType: "prod" })
    expect(mocks.warn).toHaveBeenCalledWith(
      { realization: "null" },
      expect.stringContaining("telemetry disabled"),
    )
    expect(mocks.info).not.toHaveBeenCalled()
  })

  it("endpoint with missing license throws, and a later call with a valid license retries the boot", async () => {
    const fake = { shutdown: vi.fn(async () => undefined) }
    mocks.boot.mockReturnValue(fake)
    const { bootObservability, getTelemetry } = await load()
    await expect(
      bootObservability({ ...baseInputs, endpoint: "https://otlp.example.com" }),
    ).rejects.toThrow(/NEW_RELIC_LICENSE_KEY must be at least 16 characters/)
    expect(mocks.boot).not.toHaveBeenCalled()
    expect(getTelemetry().constructor.name).toBe("NullTelemetry")

    const second = await bootObservability({
      ...baseInputs,
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
    })
    expect(second).toBe(fake)
    expect(getTelemetry()).toBe(fake)
    expect(mocks.boot).toHaveBeenCalledTimes(1)
  })

  it("a failed boot attempt does not poison later retries", async () => {
    const fake = { shutdown: vi.fn(async () => undefined) }
    mocks.boot
      .mockImplementationOnce(() => {
        throw new Error("boot exploded")
      })
      .mockReturnValue(fake)
    const { bootObservability } = await load()
    const inputs = {
      ...baseInputs,
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
    }
    await expect(bootObservability(inputs)).rejects.toThrow("boot exploded")
    await expect(bootObservability(inputs)).resolves.toBe(fake)
    expect(mocks.boot).toHaveBeenCalledTimes(2)
  })

  it("concurrent calls share a single in-flight boot", async () => {
    const fake = { shutdown: vi.fn(async () => undefined) }
    mocks.boot.mockReturnValue(fake)
    const { bootObservability } = await load()
    const inputs = {
      ...baseInputs,
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
    }
    const first = bootObservability(inputs)
    const second = bootObservability(inputs)
    expect(first).toBe(second)
    await expect(first).resolves.toBe(fake)
    await expect(second).resolves.toBe(fake)
    expect(mocks.boot).toHaveBeenCalledTimes(1)
  })

  it("endpoint with short license throws", async () => {
    const { bootObservability } = await load()
    await expect(
      bootObservability({
        ...baseInputs,
        endpoint: "https://otlp.example.com",
        licenseKey: "short",
      }),
    ).rejects.toThrow(/at least 16 characters/)
  })

  it("valid endpoint delegates to otel boot with mapped inputs and caches", async () => {
    const fake = { shutdown: vi.fn(async () => undefined) }
    mocks.boot.mockReturnValue(fake)
    const { bootObservability, getTelemetry } = await load()
    const telemetry = await bootObservability({
      ...baseInputs,
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
    })
    expect(mocks.boot).toHaveBeenCalledWith({
      ...baseInputs,
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
    })
    expect(telemetry).toBe(fake)
    expect(getTelemetry()).toBe(fake)

    const again = await bootObservability({
      ...baseInputs,
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
    })
    expect(again).toBe(fake)
    expect(mocks.boot).toHaveBeenCalledTimes(1)
  })

  it("registers SIGTERM/SIGINT handlers once and drain shutdown rejection logs warn", async () => {
    const fake = { shutdown: vi.fn(async () => undefined) }
    mocks.boot.mockReturnValue(fake)
    const onceSpy = vi.spyOn(process, "once")
    const { bootObservability } = await load()
    await bootObservability({
      ...baseInputs,
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
    })
    const signals = onceSpy.mock.calls.map((c) => c[0])
    expect(signals).toEqual(["SIGTERM", "SIGINT"])

    // second call returns cached; no re-registration
    await bootObservability({
      ...baseInputs,
      endpoint: "https://otlp.example.com",
      licenseKey: "1234567890abcdef",
    })
    expect(onceSpy.mock.calls.filter((c) => c[0] === "SIGTERM")).toHaveLength(1)

    const drain = onceSpy.mock.calls.find((c) => c[0] === "SIGTERM")?.[1] as () => void
    drain()
    expect(fake.shutdown).toHaveBeenCalledTimes(1)
    await vi.waitFor(() => expect(mocks.warn).not.toHaveBeenCalled())

    const failure = new Error("drain failed")
    fake.shutdown.mockRejectedValueOnce(failure)
    drain()
    await vi.waitFor(() =>
      expect(mocks.warn).toHaveBeenCalledWith(
        { err: failure },
        "observability shutdown drain failed",
      ),
    )
  })
})
