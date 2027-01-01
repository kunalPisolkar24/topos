import type { Instrumentation } from "next"

export async function register() {
  if (process.env.NEXT_RUNTIME !== "nodejs") return

  const [{ bootObservability }, { env }] = await Promise.all([
    import("@/lib/observability/observability"),
    import("@/lib/config/env"),
  ])

  await bootObservability({
    endpoint: env.observability.endpoint,
    licenseKey: env.observability.licenseKey,
    serviceName: env.observability.serviceName,
    serviceVersion: env.observability.serviceVersion,
    environmentType: env.envType,
    traceSampleRatio: env.observability.traceSampleRatio,
    logLevel: env.observability.logLevel,
  })
}

export const onRequestError: Instrumentation.onRequestError = async (err, request, context) => {
  if (process.env.NEXT_RUNTIME === "edge") return

  const { getLogger } = await import("@/lib/observability/logger")
  const digest =
    typeof err === "object" && err !== null && "digest" in err
      ? String((err as { digest: unknown }).digest)
      : undefined

  getLogger({ module: "server" }).error(
    {
      err,
      digest,
      path: request.path.split("?")[0],
      method: request.method,
      routePath: context.routePath,
      routeType: context.routeType,
      routerKind: context.routerKind,
    },
    "unhandled server error",
  )
}
