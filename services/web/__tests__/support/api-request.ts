import { NextRequest } from "next/server"

export function makeRequest(url: string, init: { method?: string; body?: unknown; headers?: Record<string, string>; signal?: AbortSignal } = {}): NextRequest {
  const hasBody = init.body !== undefined
  const requestInit: Record<string, unknown> = {
    method: init.method ?? (hasBody ? "POST" : "GET"),
    headers: {
      ...(hasBody ? { "content-type": "application/json" } : {}),
      ...(init.headers ?? {}),
    },
    body: hasBody ? (typeof init.body === "string" ? init.body : JSON.stringify(init.body)) : undefined,
    signal: init.signal,
  }
  if (hasBody) requestInit.duplex = "half"
  return new NextRequest(
    new URL(url, "http://localhost"),
    requestInit as ConstructorParameters<typeof NextRequest>[1],
  )
}

export function parseNdjson(text: string): Array<Record<string, unknown>> {
  return text
    .split("\n")
    .filter((line) => line.trim().length > 0)
    .map((line) => JSON.parse(line) as Record<string, unknown>)
}
