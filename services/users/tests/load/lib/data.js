const ALPHABET = "abcdefghijklmnopqrstuvwxyz0123456789";

export function randomString(length) {
  let out = "";
  while (out.length < length) {
    out += ALPHABET[Math.floor(Math.random() * ALPHABET.length)];
  }
  return out;
}

// One namespace per run: a repeated run never reads another run's rows.
// Callers generate this once (setup()) so every VU shares the namespace.
export function runSuffix() {
  return `${Date.now().toString(36)}${randomString(6)}`;
}

// Load accounts are tagged by run suffix so they stay findable — and purgable —
// in the shared local database. There is no delete-user RPC.
export function uniqueEmail(suffix, label) {
  return `load-${suffix}-${label}@example.com`;
}

export function chatTitle() {
  return `Load chat ${randomString(8)}`;
}

// A message body of roughly the requested size (ASCII only, so framed
// streaming payloads stay byte-accurate).
export function messageContent(bytes) {
  const filler = "load message payload ";
  const body = filler.repeat(Math.ceil(bytes / filler.length)).slice(0, bytes);
  return `${body}${randomString(8)}`;
}

// One character past the service's password bound: Register answers 400.
export function oversizedPassword() {
  return "x".repeat(1025);
}

// One character past the chats service's content bound: answers 400 downstream.
export function oversizedContent() {
  return "x".repeat(100001);
}

export function isoTime(ms) {
  return new Date(ms).toISOString();
}

// The Paddle-shaped payload the payments rules parse (data.* fields).
export function paddlePayload(fields) {
  return {
    data: {
      id: fields.id || "",
      subscription_id: fields.subscriptionId || "",
      customer_id: fields.customerId || "",
      status: fields.status || "",
      email: fields.email || "",
      currency_code: fields.currencyCode || "USD",
      details: {
        totals: {
          subtotal: fields.subtotal || "1000",
          discount: fields.discount || "0",
          tax: fields.tax || "0",
          total: fields.total || "1000",
        },
      },
      items: [{ price: { id: fields.priceId || "price_load" } }],
      current_billing_period: { ends_at: fields.endsAtIso || "" },
      custom_data: { user_id: fields.userId || "" },
    },
  };
}

// Weighted pick over [weight, value] pairs; the shares are normalized by the
// caller before they get here.
export function pickWeighted(pairs) {
  const roll = Math.random();
  let cumulative = 0;
  for (const [weight, value] of pairs) {
    cumulative += weight;
    if (roll < cumulative) {
      return value;
    }
  }
  return pairs[pairs.length - 1][1];
}
