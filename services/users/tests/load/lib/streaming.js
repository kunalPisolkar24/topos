import { check } from "k6";

import { connectHeaders, procedureUrl } from "./transports/http.js";
import http from "k6/http";

// Connect streaming envelopes every message as [flags:1][length:4 BE][payload].
// The trailer frame (flags & 0x02) carries the end-stream error or metadata.
// Everything moves as bytes: k6's default string body is UTF-8 decoded, which
// mangles length bytes >= 0x80 (147 becomes U+FFFD), so both directions use
// binary bodies and frame parsing works on the raw Uint8Array.
function frameMessage(jsonText) {
  const bytes = new Uint8Array(5 + jsonText.length);
  bytes[0] = 0;
  bytes[1] = (jsonText.length >> 24) & 0xff;
  bytes[2] = (jsonText.length >> 16) & 0xff;
  bytes[3] = (jsonText.length >> 8) & 0xff;
  bytes[4] = jsonText.length & 0xff;
  for (let i = 0; i < jsonText.length; i += 1) {
    const code = jsonText.charCodeAt(i);
    if (code > 0x7f) {
      throw new Error("streaming payloads must be ASCII");
    }
    bytes[5 + i] = code;
  }
  return bytes.buffer;
}

function bytesToString(bytes) {
  let out = "";
  const chunk = 8192;
  for (let i = 0; i < bytes.length; i += chunk) {
    out += String.fromCharCode.apply(null, bytes.subarray(i, Math.min(bytes.length, i + chunk)));
  }
  return out;
}

export function parseFrames(bytes) {
  const events = [];
  let trailer = null;
  let offset = 0;
  const buf = bytes || new Uint8Array(0);
  while (offset < buf.length) {
    if (offset + 5 > buf.length) {
      return { events, trailer, parseError: "truncated frame header" };
    }
    const flags = buf[offset];
    const length =
      buf[offset + 1] * 16777216 + buf[offset + 2] * 65536 + buf[offset + 3] * 256 + buf[offset + 4];
    const start = offset + 5;
    if (start + length > buf.length) {
      return { events, trailer, parseError: "truncated frame payload" };
    }
    let parsed;
    try {
      parsed = JSON.parse(bytesToString(buf.subarray(start, start + length)));
    } catch (_e) {
      return { events, trailer, parseError: "invalid frame json" };
    }
    if (flags & 0x02) {
      trailer = parsed;
    } else {
      events.push(parsed);
    }
    offset = start + length;
  }
  return { events, trailer, parseError: "" };
}

function httpErrorCode(res, bytes) {
  try {
    const body = JSON.parse(bytesToString(bytes));
    if (body && typeof body.code === "string") {
      return body.code;
    }
  } catch (_e) {
    // Not a JSON error body; the status is all we have.
  }
  return "";
}

// One buffered server-streaming call (AnalyzeDocument) on the Connect-JSON
// wire. k6's http client cannot stream interactively, so the whole response
// is buffered and framed apart afterwards: total duration and event order are
// measured faithfully, per-event timing is not.
export function analyzeDocument({ baseUrl, apiKey, sessionId, text, modelId, timeout, timeoutMs, tags }) {
  const startedAt = Date.now();
  const payload = JSON.stringify({ text, model_id: modelId });
  const res = http.post(
    procedureUrl(baseUrl, "users.v1.InferenceService", "AnalyzeDocument"),
    frameMessage(payload),
    {
      headers: connectHeaders({ apiKey, sessionId, contentType: "application/connect+json" }),
      timeout,
      tags,
      responseType: "binary",
    },
  );
  const durationMs = Date.now() - startedAt;
  const bytes = res.body instanceof ArrayBuffer ? new Uint8Array(res.body) : new Uint8Array(0);

  let events = [];
  let trailer = null;
  let parseError = "";
  let errorCode = "";
  let errorMessage = "";
  if (res.status === 200) {
    const parsed = parseFrames(bytes);
    events = parsed.events;
    trailer = parsed.trailer;
    parseError = parsed.parseError;
    if (trailer && trailer.error) {
      errorCode = trailer.error.code || "";
      errorMessage = trailer.error.message || "";
    }
  } else {
    errorCode = httpErrorCode(res, bytes);
  }

  return {
    res,
    status: res.status,
    durationMs,
    timeoutMs,
    events,
    trailer,
    parseError,
    errorCode,
    errorMessage,
    timedOut: res.status === 0 || durationMs >= timeoutMs,
  };
}

export function readField(value, names) {
  for (const name of names) {
    if (value && value[name] !== undefined && value[name] !== null) {
      return value[name];
    }
  }
  return undefined;
}

// Absent numeric fields are proto3 zero values.
function numberField(value, names) {
  const found = readField(value, names);
  return found === undefined ? 0 : found;
}

function eventKind(event) {
  if (event && event.started) {
    return "started";
  }
  if (event && event.progress) {
    return "progress";
  }
  if (event && event.result) {
    return "result";
  }
  return "unknown";
}

// Summarize a buffered stream against self-derived expectations taken from
// the started event itself (the rig does not know the downstream chunking).
export function summarizeStream(result, requested) {
  const kinds = result.events.map(eventKind);
  const started = result.events.find((event) => eventKind(event) === "started");
  const progress = result.events.filter((event) => eventKind(event) === "progress");
  const results = result.events.filter((event) => eventKind(event) === "result");
  const resultEvent = results.length ? results[0] : null;

  const totalChars = started ? numberField(started.started, ["totalChars", "total_chars"]) : 0;
  const totalChunks = started ? numberField(started.started, ["totalChunks", "total_chunks"]) : 0;

  let previousProcessed = 0;
  let progressValid = true;
  for (const event of progress) {
    const processed = numberField(event.progress, ["processedChunks", "processed_chunks"]);
    const total = numberField(event.progress, ["totalChunks", "total_chunks"]);
    if (!Number.isInteger(processed) || processed <= previousProcessed || processed > totalChunks || total !== totalChunks) {
      progressValid = false;
      break;
    }
    previousProcessed = processed;
  }

  const spans = resultEvent ? readField(resultEvent.result, ["highlightSpans", "highlight_spans"]) || [] : [];
  const spansInBounds =
    Array.isArray(spans) &&
    spans.every((span) => {
      const start = numberField(span, ["charStart", "char_start"]);
      const end = numberField(span, ["charEnd", "char_end"]);
      return Number.isInteger(start) && Number.isInteger(end) && start >= 0 && end > start && end <= requested.textLength;
    });

  const modelEcho = resultEvent ? readField(resultEvent.result, ["modelId", "model_id"]) : undefined;
  const ai = resultEvent ? numberField(resultEvent.result, ["aiConfidence", "ai_confidence"]) : -1;
  const human = resultEvent ? numberField(resultEvent.result, ["humanConfidence", "human_confidence"]) : -1;
  const score = resultEvent ? numberField(resultEvent.result, ["confidenceScore", "confidence_score"]) : -1;
  const inRange = (value) => Number.isFinite(value) && value >= 0 && value <= 100;

  return {
    completed: result.status === 200 && !result.errorCode && !result.parseError && result.trailer !== null,
    errorCode: result.errorCode,
    parseError: result.parseError,
    startedFirst: kinds.length > 0 && kinds[0] === "started",
    startedValid: Boolean(started) && totalChars === requested.textLength && Number.isInteger(totalChunks) && totalChunks > 0,
    progressValid,
    progressComplete: progress.length === 0 || previousProcessed === totalChunks,
    resultLastSingle: kinds.length > 0 && kinds[kinds.length - 1] === "result" && results.length === 1,
    resultValid: Boolean(
      resultEvent && modelEcho === requested.modelId && inRange(ai) && inRange(human) && inRange(score) && spansInBounds,
    ),
    noUnknown: !kinds.includes("unknown"),
    eventCount: result.events.length,
    durationMs: result.durationMs,
  };
}

export const STREAM_CHECKS = {
  "stream completed": (summary) => summary.completed,
  "started first and matches request": (summary) => summary.startedFirst && summary.startedValid,
  "progress monotonic and complete": (summary) => summary.progressValid && summary.progressComplete,
  "single result last and well formed": (summary) => summary.resultLastSingle && summary.resultValid,
  "no unknown events": (summary) => summary.noUnknown,
};

// Record stream metrics and run the structural checks. Returns true when the
// stream is structurally sound and completed without an error.
export function evaluateStream(result, requested, metrics, tags) {
  const summary = summarizeStream(result, requested);
  metrics.duration.add(summary.durationMs, tags);
  metrics.eventCount.add(summary.eventCount, tags);
  const passed = check(summary, STREAM_CHECKS, tags);
  metrics.successRate.add(passed ? 1 : 0, tags);
  if (!passed) {
    metrics.failures.add(1, { ...tags, status: String(result.status), code: result.errorCode || result.parseError || "malformed" });
  }
  return { passed, summary };
}
