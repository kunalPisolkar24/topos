import type { PaymentMethod } from "@/lib/users/types"

const METHOD_LABELS: Record<string, string> = {
  upi: "UPI",
  paypal: "PayPal",
  card: "Card",
  apple_pay: "Apple Pay",
  google_pay: "Google Pay",
  wechat_pay: "WeChat Pay",
  alipay: "Alipay",
  pix: "Pix",
  blik: "BLIK",
  mb_way: "MB WAY",
  kakao_pay: "Kakao Pay",
  naver_pay: "Naver Pay",
  payco: "Payco",
  samsung_pay: "Samsung Pay",
  ideal: "iDEAL",
  wire_transfer: "Wire transfer",
  south_korea_local_card: "Korean Card",
  korea_local: "Korean Local",
}

function formatMethodType(type: string): string {
  const label = METHOD_LABELS[type]
  if (label) return label
  return (
    type
      .split("_")
      .filter(Boolean)
      .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
      .join(" ") || "Payment method"
  )
}

export function describeMethod(method: PaymentMethod): { title: string; subtitle: string | null } {
  if (method.type === "paypal" && method.paypalEmail) {
    return { title: "PayPal", subtitle: method.paypalEmail }
  }

  if (method.type === "upi") {
    return { title: "UPI", subtitle: "UPI Autopay" }
  }

  if (method.type === "card" || method.last4) {
    const brand = method.brand ? method.brand.charAt(0).toUpperCase() + method.brand.slice(1) : "Card"
    const title = method.last4 ? `${brand} •••• ${method.last4}` : brand
    const subtitle =
      method.expiryMonth > 0 && method.expiryYear > 0
        ? `Expires ${String(method.expiryMonth).padStart(2, "0")}/${method.expiryYear}`
        : null
    return { title, subtitle }
  }

  return {
    title: method.type ? formatMethodType(method.type) : "Payment method",
    subtitle: method.paypalEmail || null,
  }
}
