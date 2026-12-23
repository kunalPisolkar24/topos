// Load knobs: each reader names its env keys and default; empty values count as
// unset, since compose interpolates ${VAR:-} into empty entries rather than dropping them.

const DURATION_UNITS_MS = {
  ms: 1,
  s: 1000,
  m: 60 * 1000,
  h: 60 * 60 * 1000,
};

// The first non-empty setting across the given env names, as { name, raw }.
function firstSetting(names) {
  for (const name of Array.isArray(names) ? names : [names]) {
    const raw = (__ENV[name] || "").trim();
    if (raw) {
      return { name, raw };
    }
  }
  return undefined;
}

export function readPositiveInt(names, fallback) {
  const setting = firstSetting(names);
  if (!setting) {
    return fallback;
  }
  const value = Number.parseInt(setting.raw, 10);
  if (!Number.isInteger(value) || value <= 0) {
    throw new Error(`${setting.name} must be a positive integer`);
  }
  return value;
}

export function readRatio(names, fallback) {
  const setting = firstSetting(names);
  if (!setting) {
    return fallback;
  }
  const value = Number.parseFloat(setting.raw);
  if (!Number.isFinite(value) || value < 0 || value > 1) {
    throw new Error(`${setting.name} must be between 0 and 1`);
  }
  return value;
}

export function readBoolean(names, fallback) {
  const setting = firstSetting(names);
  if (!setting) {
    return fallback;
  }
  const value = setting.raw.toLowerCase();
  if (value === "true") {
    return true;
  }
  if (value === "false") {
    return false;
  }
  throw new Error(`${setting.name} must be true or false`);
}

export function readDuration(names, fallback) {
  const raw = (firstSetting(names) || { raw: fallback || "" }).raw.trim();
  if (!raw) {
    throw new Error(`${[].concat(names)[0]} must be a duration`);
  }
  return raw;
}

export function readStages(names, fallback) {
  const setting = firstSetting(names);
  const raw = setting ? setting.raw : fallback;
  if (!raw) {
    throw new Error(`${[].concat(names)[0]} must include at least one stage`);
  }
  return raw.split(",").map((entry) => {
    const [duration, targetValue] = entry.split(":").map((value) => value.trim());
    const target = Number.parseInt(targetValue, 10);
    if (!duration || !Number.isInteger(target) || target < 0) {
      throw new Error(`${(setting || { name: [].concat(names)[0] }).name} must use duration:target entries`);
    }
    return { duration, target };
  });
}

export function parseDurationMs(value, name = "duration") {
  const raw = `${value || ""}`.trim();
  if (!raw) {
    throw new Error(`${name} must be a duration`);
  }
  const matcher = /(\d+(?:\.\d+)?)(ms|h|m|s)/g;
  let totalMs = 0;
  let lastIndex = 0;
  let match;
  while ((match = matcher.exec(raw)) !== null) {
    if (match.index !== lastIndex) {
      throw new Error(`${name} must be a valid duration`);
    }
    totalMs += Number.parseFloat(match[1]) * DURATION_UNITS_MS[match[2]];
    lastIndex = matcher.lastIndex;
  }
  if (lastIndex !== raw.length || totalMs <= 0) {
    throw new Error(`${name} must be a valid duration`);
  }
  return Math.round(totalMs);
}

// The workload shares. The downstream workflow only joins the normalization
// when DOWNSTREAM_SERVICES is on, so its weight never dilutes the local mix.
function normalizeMix(weights, downstreamServices) {
  const active = {
    read: weights.read,
    auth: weights.auth,
    session: weights.session,
    ingest: weights.ingest,
    batch: weights.batch,
    downstream: downstreamServices ? weights.downstream : 0,
  };
  const total = active.read + active.auth + active.session + active.ingest + active.batch + active.downstream;
  if (!(total > 0)) {
    throw new Error("the USERS_LOAD_MIX_* weights must add up to more than zero");
  }
  const normalized = {};
  for (const key of Object.keys(active)) {
    normalized[key] = active[key] / total;
  }
  return normalized;
}

let cachedRuntimeConfig;

export function getRuntimeConfig() {
  if (!cachedRuntimeConfig) {
    const apiKey = (__ENV.API_KEY || "").trim();
    if (!apiKey) {
      throw new Error("API_KEY must name the key the target booted with");
    }
    const downstreamServices = readBoolean("DOWNSTREAM_SERVICES", false);
    const apiUrl = (__ENV.API_URL || "http://users:8090").trim().replace(/\/+$/, "");

    const paymentEnvironment = (__ENV.USERS_LOAD_PAYMENT_ENV || "sandbox").trim().toLowerCase();
    if (paymentEnvironment !== "sandbox") {
      throw new Error("USERS_LOAD_PAYMENT_ENV must be sandbox: the load rig never touches production payments data");
    }

    const analyzeChars = readPositiveInt("USERS_LOAD_ANALYZE_CHARS", 1024);
    if (analyzeChars > 20000) {
      throw new Error("USERS_LOAD_ANALYZE_CHARS must be at most 20000 on a local rig");
    }

    const password = (__ENV.USERS_LOAD_PASSWORD || "correct-horse-battery-staple-load-1").trim();
    if (!password) {
      throw new Error("USERS_LOAD_PASSWORD must not be empty");
    }

    const requestTimeout = readDuration("USERS_LOAD_REQUEST_TIMEOUT", "10s");
    const streamTimeout = readDuration("USERS_LOAD_STREAM_TIMEOUT", "120s");

    cachedRuntimeConfig = {
      downstreamServices,
      baseUrl: /^https?:\/\//i.test(apiUrl) ? apiUrl : `http://${apiUrl}`,
      apiKey,
      password,
      paymentEnvironment,
      mix: normalizeMix(
        {
          read: readRatio("USERS_LOAD_MIX_READ", 0.3),
          auth: readRatio("USERS_LOAD_MIX_AUTH", 0.2),
          session: readRatio("USERS_LOAD_MIX_SESSION", 0.15),
          ingest: readRatio("USERS_LOAD_MIX_INGEST", 0.15),
          batch: readRatio("USERS_LOAD_MIX_BATCH", 0.05),
          downstream: readRatio("USERS_LOAD_MIX_DOWNSTREAM", 0.15),
        },
        downstreamServices,
      ),
      streamShare: readRatio("USERS_LOAD_MIX_STREAM", 0.5),
      // Mirrors the rig's RATE_LIMIT_WRITE_MAX override in compose.load.yml.
      writeLimit: readPositiveInt("USERS_LOAD_WRITE_LIMIT", 120),
      readBudgetAttempts: readPositiveInt("USERS_LOAD_READ_BUDGET_ATTEMPTS", 400),
      paymentBatchLimit: readPositiveInt("USERS_LOAD_PAYMENT_BATCH_LIMIT", 5),
      smokeAttempts: readPositiveInt("USERS_LOAD_SMOKE_ATTEMPTS", 5),
      contentBytes: readPositiveInt("USERS_LOAD_CONTENT_BYTES", 1024),
      analyzeChars,
      modelId: (__ENV.USERS_LOAD_MODEL_ID || "spark").trim() || "spark",
      requestTimeout,
      requestTimeoutMs: parseDurationMs(requestTimeout, "USERS_LOAD_REQUEST_TIMEOUT"),
      streamTimeout,
      streamTimeoutMs: parseDurationMs(streamTimeout, "USERS_LOAD_STREAM_TIMEOUT"),
    };
  }
  return cachedRuntimeConfig;
}
