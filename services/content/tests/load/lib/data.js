const ALPHABET = "abcdefghijklmnopqrstuvwxyz0123456789";

export function randomString(length) {
  let out = "";
  while (out.length < length) {
    out += ALPHABET[Math.floor(Math.random() * ALPHABET.length)];
  }
  return out;
}

export function runSuffix() {
  return `${Date.now().toString(36)}${randomString(6)}`;
}

export function ownerId(namespace, index = 0) {
  return `${namespace}_${String(index).padStart(6, "0")}`;
}

export function chatTitle() {
  return `Load chat ${randomString(8)}`;
}

export function messageContent(bytes) {
  const filler = "load message payload ";
  const body = filler.repeat(Math.ceil(bytes / filler.length)).slice(0, bytes);
  return `${body}${randomString(8)}`;
}

export function oversizedContent() {
  return "x".repeat(100001);
}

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
