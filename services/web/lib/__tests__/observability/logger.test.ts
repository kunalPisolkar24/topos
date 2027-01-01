// @vitest-environment node
import { Writable } from "node:stream"

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { attachLogBridge, getLogger, setLogLevel } from "@/lib/observability/logger"

let captured = ""
let stdoutSpy: ReturnType<typeof vi.spyOn>

function noopBridge() {
  return new Writable({
    write(_chunk, _enc, cb) {
      cb()
    },
  })
}

beforeEach(() => {
  captured = ""
  stdoutSpy = vi.spyOn(process.stdout, "write").mockImplementation((chunk: unknown) => {
    captured += String(chunk)
    return true
  })
  setLogLevel("info")
  attachLogBridge(noopBridge())
})

afterEach(() => {
  setLogLevel("info")
  attachLogBridge(noopBridge())
  stdoutSpy.mockRestore()
})

describe("logger", () => {
  it("child bindings appear in output", () => {
    getLogger({ module: "test-mod", requestId: "r-1" }).info("hello")
    expect(captured).toContain('"module":"test-mod"')
    expect(captured).toContain('"requestId":"r-1"')
    expect(captured).toContain("hello")
  })

  it("redacts secret fields and sensitive headers", () => {
    getLogger({ module: "t" }).info(
      {
        password: "root-pw-secret-0",
        token: "root-tok-secret-0",
        secret: "root-sec-secret-0",
        apiKey: "root-key-secret-0",
        deep: { inner: { password: "deep-pw-secret-10", apiKey: "deep-key-secret-11" } },
        user: {
          password: "pw-secret-1",
          token: "tok-secret-2",
          secret: "sec-secret-3",
          apiKey: "key-secret-4",
        },
        headers: {
          authorization: "Bearer auth-secret-5",
          cookie: "session=cookie-secret-6",
          "x-api-key": "xkey-secret-7",
        },
        req: { headers: { authorization: "Bearer req-secret-8", cookie: "c=req-secret-9" } },
      },
      "redact-me",
    )
    for (const secret of [
      "root-pw-secret-0",
      "root-tok-secret-0",
      "root-sec-secret-0",
      "root-key-secret-0",
      "deep-pw-secret-10",
      "deep-key-secret-11",
      "pw-secret-1",
      "tok-secret-2",
      "sec-secret-3",
      "key-secret-4",
      "auth-secret-5",
      "cookie-secret-6",
      "xkey-secret-7",
      "req-secret-8",
      "req-secret-9",
    ]) {
      expect(captured).not.toContain(secret)
    }
    expect(captured).toContain("[redacted]")
  })

  it("attachLogBridge forwards JSON lines to the bridge stream", async () => {
    const lines: string[] = []
    const fake = new Writable({
      write(chunk, _enc, cb) {
        lines.push(String(chunk))
        cb()
      },
    })
    attachLogBridge(fake)
    getLogger({ module: "bridge-mod" }).info("via-bridge")
    await vi.waitFor(() => expect(lines.join("")).toContain("via-bridge"))
    expect(lines.join("")).toContain('"module":"bridge-mod"')
  })

  it("a throwing bridge stream does not break logging and stdout still records", () => {
    const throwing = new Writable({
      write() {
        throw new Error("bridge exploded")
      },
    })
    attachLogBridge(throwing)
    expect(() => getLogger({ module: "t2" }).info("still-logged")).not.toThrow()
    expect(captured).toContain("still-logged")
  })

  it("setLogLevel filters lower-severity output", () => {
    setLogLevel("warn")
    getLogger({ module: "t3" }).info("filtered-info")
    getLogger({ module: "t3" }).warn("kept-warn")
    expect(captured).not.toContain("filtered-info")
    expect(captured).toContain("kept-warn")
  })
})
