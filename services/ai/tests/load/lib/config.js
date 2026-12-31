const DURATION_UNITS_MS = {
  ms: 1,
  s: 1000,
  m: 60 * 1000,
  h: 60 * 60 * 1000,
};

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

export function readFlag(names, fallback) {
  const setting = firstSetting(names);
  if (!setting) {
    return fallback;
  }
  const value = setting.raw.toLowerCase();
  if (["1", "true", "yes"].includes(value)) {
    return true;
  }
  if (["0", "false", "no"].includes(value)) {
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

function normalizeMix(weights) {
  const active = {
    search: weights.search,
    interact: weights.interact,
    generate: weights.generate,
    chat: weights.chat,
  };
  const total = active.search + active.interact + active.generate + active.chat;
  if (!(total > 0)) {
    throw new Error("the AI_LOAD_MIX_* weights must add up to more than zero");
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
    const apiUrl = (__ENV.API_URL || "http://ai:8000").trim().replace(/\/+$/, "");
    const requestTimeout = readDuration("AI_LOAD_REQUEST_TIMEOUT", "30s");

    cachedRuntimeConfig = {
      baseUrl: /^https?:\/\//i.test(apiUrl) ? apiUrl : `http://${apiUrl}`,
      apiKey,
      generationStub: readFlag("AI_LOAD_GENERATION_STUB", true),
      mix: normalizeMix({
        search: readRatio("AI_LOAD_MIX_SEARCH", 0.35),
        interact: readRatio("AI_LOAD_MIX_INTERACT", 0.25),
        generate: readRatio("AI_LOAD_MIX_GENERATE", 0.25),
        chat: readRatio("AI_LOAD_MIX_CHAT", 0.15),
      }),
      postBodyBytes: readPositiveInt("AI_LOAD_POST_BODY_BYTES", 2048),
      requestTimeout,
      requestTimeoutMs: parseDurationMs(requestTimeout, "AI_LOAD_REQUEST_TIMEOUT"),
    };
  }
  return cachedRuntimeConfig;
}
