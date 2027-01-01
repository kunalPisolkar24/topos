import { getLogger } from "@/lib/observability/logger"

const log = getLogger({ module: "authjs" })

export const authLogger = {
  error(error: Error) {
    log.error({ err: error }, "auth.js error")
  },
  warn(code: string) {
    log.warn({ authCode: code }, "auth.js warning")
  },
  debug(message: string, metadata?: unknown) {
    log.debug({ authCode: message, metadata }, "auth.js debug")
  },
}
