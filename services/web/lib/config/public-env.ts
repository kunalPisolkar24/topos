import { PLACEHOLDER_TURNSTILE_SITE_KEYS } from "./constants"
import { parsePublicEnv } from "./schema"

const parsed = parsePublicEnv({
  envType: process.env.NEXT_PUBLIC_ENV_TYPE,
  siteKey: process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY,
  paddleClientToken: process.env.NEXT_PUBLIC_PADDLE_CLIENT_TOKEN,
  paddleMonthlyPriceId: process.env.NEXT_PUBLIC_PADDLE_MONTHLY_PRICE_ID,
  paddleYearlyPriceId: process.env.NEXT_PUBLIC_PADDLE_YEARLY_PRICE_ID,
})

const siteKey = parsed.siteKey.trim()
const paddleClientToken = parsed.paddleClientToken.trim()
const paddleMonthlyPriceId = parsed.paddleMonthlyPriceId.trim()
const paddleYearlyPriceId = parsed.paddleYearlyPriceId.trim()

export const publicEnv = {
  envType: parsed.envType,
  turnstile: {
    siteKey,
    isConfigured: !PLACEHOLDER_TURNSTILE_SITE_KEYS.has(siteKey),
  },
  paddle: {
    clientToken: paddleClientToken,
    priceIds: {
      monthly: paddleMonthlyPriceId,
      yearly: paddleYearlyPriceId,
    },
    environment: parsed.envType === "prod" ? ("production" as const) : ("sandbox" as const),
    isConfigured: Boolean(paddleClientToken && paddleMonthlyPriceId && paddleYearlyPriceId),
  },
}
