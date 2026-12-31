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

export function postId(suffix, label) {
  return `load-${suffix}-${label}`;
}

export function userId(suffix, label) {
  return `load-${suffix}-${label}`;
}

export function idempotencyKey(suffix, label) {
  return `load-${suffix}-${label}`;
}

export function bodyOfBytes(suffix, bytes) {
  const sentence = `loadtoken${suffix} vector search indexing reliability notes. `;
  const repeats = Math.max(1, Math.ceil(bytes / sentence.length));
  return sentence.repeat(repeats).slice(0, Math.max(bytes, sentence.length));
}

export function searchQuery(suffix) {
  return `loadtoken${suffix} vector search indexing`;
}

export function oversizedTitle() {
  return "x".repeat(501);
}

export function oversizedTag() {
  return "x".repeat(101);
}

export function oversizedIdempotencyKey() {
  return "x".repeat(256);
}

export function pickWeighted(pairs) {
  let total = 0;
  for (const [weight] of pairs) {
    total += weight;
  }
  let roll = Math.random() * total;
  for (const [weight, label] of pairs) {
    roll -= weight;
    if (roll < 0) {
      return label;
    }
  }
  return pairs[pairs.length - 1][1];
}
