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

// Mirrors the service username rule (^[a-z0-9_]{3,30}$) for load addresses.
export function usernameFromEmail(email) {
  return String(email || "")
    .toLowerCase()
    .split("@")[0]
    .replace(/[^a-z0-9_]/g, "_")
    .slice(0, 30);
}

// One character past the service's password bound: Register answers 400.
export function oversizedPassword() {
  return "x".repeat(1025);
}

export function isoTime(ms) {
  return new Date(ms).toISOString();
}
