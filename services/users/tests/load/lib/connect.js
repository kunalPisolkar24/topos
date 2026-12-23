import { b64encode } from "k6/encoding";
import { check } from "k6";

import { healthCheck, postRaw, procedureUrl, readinessCheck, request } from "./transports/http.js";

const AUTH = "users.v1.AuthService";
const USER = "users.v1.UserService";
const PAYMENT = "users.v1.PaymentService";
const PAYMENT_WORKER = "users.v1.PaymentWorkerService";
const CHAT = "users.v1.ChatService";
const INFERENCE = "users.v1.InferenceService";

export function bodyObject(res) {
  try {
    const value = res.json();
    return value && typeof value === "object" ? value : {};
  } catch (_e) {
    return {};
  }
}

export function errorCode(res) {
  if (res.status === 200) {
    return "ok";
  }
  const code = bodyObject(res).code;
  return typeof code === "string" ? code : "";
}

function jsonString(res, field) {
  const value = bodyObject(res)[field];
  return typeof value === "string" ? value : "";
}

function jsonNumber(res, field) {
  const value = bodyObject(res)[field];
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

// proto3 JSON drops zero-valued scalars: an absent count is a real zero, not
// a missing field. int64 fields arrive as JSON strings. Returns null only
// when the field is present but malformed.
function countField(res, field) {
  const value = bodyObject(res)[field];
  if (value === undefined) {
    return 0;
  }
  if (typeof value === "string") {
    const parsed = Number(value);
    return Number.isFinite(parsed) ? parsed : null;
  }
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function boolField(res, field) {
  const value = bodyObject(res)[field];
  if (value === undefined) {
    return false;
  }
  return typeof value === "boolean" ? value : null;
}

function objectField(res, field) {
  const value = bodyObject(res)[field];
  return value && typeof value === "object" && !Array.isArray(value) ? value : {};
}

function arrayField(res, field) {
  const value = bodyObject(res)[field];
  if (value === undefined) {
    return [];
  }
  return Array.isArray(value) ? value : null;
}

function recordHappy(metrics, op, res, passed, duration, timeoutMs, tags) {
  if (metrics.op && metrics.op[op]) {
    metrics.op[op].add(duration, tags);
  }
  if (metrics.duration) {
    metrics.duration.add(duration, tags);
  }
  metrics.successRate.add(passed ? 1 : 0, tags);
  if (!passed) {
    metrics.failures.add(1, { ...tags, status: String(res.status), code: errorCode(res) });
  }
  if (metrics.timeouts && (res.status === 0 || duration >= timeoutMs)) {
    metrics.timeouts.add(1, tags);
  }
  if (metrics.rateLimited && res.status === 429) {
    metrics.rateLimited.add(1, tags);
  }
}

function recordExpectation(metrics, res, passed, tags) {
  metrics.successRate.add(passed ? 1 : 0, tags);
  if (!passed) {
    metrics.failures.add(1, { ...tags, status: String(res.status), code: errorCode(res) });
  }
}

// One unary call on the happy path: the checks and the metric record.
function call({ baseUrl, service, method, body, apiKey, sessionId, timeout, timeoutMs, metrics, scenario, op, checks }) {
  const tags = { scenario, op };
  const startedAt = Date.now();
  const res = request({ baseUrl, service, method, body, apiKey, sessionId, timeout, tags });
  const duration = Date.now() - startedAt;
  const passed = check(res, checks, tags);
  recordHappy(metrics, op, res, passed, duration, timeoutMs, tags);
  return { res, passed, duration, status: res.status, code: errorCode(res) };
}

// One unary call on an expected-failure path: the verdict is the point, so
// the row scores against its own metric and never against the happy path.
function expect({ baseUrl, service, method, body, apiKey, sessionId, timeout, metrics, scenario, op, checks }) {
  const tags = { scenario, op };
  const res = request({ baseUrl, service, method, body, apiKey, sessionId, timeout, tags });
  const passed = check(res, checks, tags);
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res) };
}

export function expectRejection({ baseUrl, service, method, body, apiKey, sessionId, expectedStatus, expectedCode, timeout, metrics, scenario, op }) {
  const checks = {
    "rejected with the expected status": (r) => r.status === expectedStatus,
  };
  if (expectedCode) {
    checks["rejected with the expected code"] = (r) => errorCode(r) === expectedCode;
  }
  return expect({ baseUrl, service, method, body, apiKey, sessionId, timeout, metrics, scenario, op, checks });
}

// A raw malformed-JSON probe: the transport helpers always send valid JSON.
export function expectMalformedJson({ baseUrl, service, method, apiKey, sessionId, timeout, metrics, scenario, op }) {
  const tags = { scenario, op };
  const res = postRaw({
    url: procedureUrl(baseUrl, service, method),
    body: "{not-json",
    apiKey,
    sessionId,
    timeout,
    tags,
  });
  const passed = check(
    res,
    {
      "rejected with the expected status": (r) => r.status === 400,
      "rejected with the expected code": (r) => errorCode(r) === "invalid_argument",
    },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res) };
}

// --- AuthService -----------------------------------------------------------

export function registerUser({ baseUrl, apiKey, email, password, firstName, lastName, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: AUTH,
    method: "Register",
    body: { email, password, first_name: firstName || "", last_name: lastName || "" },
    apiKey,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "register",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a session id": (r) => jsonString(r, "sessionId") !== "",
      "carries the email": (r) => objectField(r, "user").email === email.toLowerCase(),
    },
  });
  result.sessionId = result.passed ? jsonString(result.res, "sessionId") : null;
  result.userId = result.passed ? objectField(result.res, "user").id || null : null;
  return result;
}

export function loginUser({ baseUrl, apiKey, email, password, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: AUTH,
    method: "Login",
    body: { email, password },
    apiKey,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "login",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a session id": (r) => jsonString(r, "sessionId") !== "",
    },
  });
  result.sessionId = result.passed ? jsonString(result.res, "sessionId") : null;
  result.userId = result.passed ? objectField(result.res, "user").id || null : null;
  return result;
}

// The burst-budget driver: malformed OAuthSignIn calls (no provider, no
// proof) are rejected by the handler before any external verifier, Argon2,
// or database work — but the rate limiter in front of the handler still
// burns write budget per call. Accepted (400) or refused (429) both pass;
// the row scores on the refusal it is looking for.
export function oauthBudgetProbe({ baseUrl, apiKey, timeout, metrics, scenario }) {
  const tags = { scenario, op: "oauth" };
  const res = request({
    baseUrl,
    service: AUTH,
    method: "OAuthSignIn",
    body: {},
    apiKey,
    timeout,
    tags,
  });
  const passed = check(
    res,
    { "the call is rejected or refused": (r) => r.status === 400 || r.status === 429 },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res), refused: res.status === 429 };
}

// --- UserService -----------------------------------------------------------

export function getMe({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: USER,
    method: "GetMe",
    body: {},
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "getme",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a user id": (r) => jsonString(r, "id") !== "",
    },
  });
  result.userId = result.passed ? jsonString(result.res, "id") : null;
  result.email = result.passed ? jsonString(result.res, "email") : "";
  return result;
}

// The read-budget driver: cached GetMe calls are cheap, and the row only
// cares that the per-user read scope eventually refuses.
export function getMeBudgetProbe({ baseUrl, apiKey, sessionId, timeout, metrics, scenario }) {
  const tags = { scenario, op: "getme" };
  const res = request({
    baseUrl,
    service: USER,
    method: "GetMe",
    body: {},
    apiKey,
    sessionId,
    timeout,
    tags,
  });
  const passed = check(
    res,
    { "the call is accepted or refused": (r) => r.status === 200 || r.status === 429 },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res), refused: res.status === 429 };
}

export function getUsage({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: USER,
    method: "GetUsage",
    body: {},
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "getusage",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a daily count": (r) => countField(r, "dailyCount") !== null,
      "carries a remaining allowance": (r) => countField(r, "remaining") !== null,
      "carries the premium flag": (r) => boolField(r, "premium") !== null,
    },
  });
  result.usage = result.passed
    ? {
        dailyCount: countField(result.res, "dailyCount"),
        totalCount: countField(result.res, "totalCount"),
        remaining: countField(result.res, "remaining"),
        dailyLimit: countField(result.res, "dailyLimit"),
        premium: boolField(result.res, "premium"),
      }
    : null;
  return result;
}

export function listSessions({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: USER,
    method: "ListSessions",
    body: {},
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "listsessions",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries sessions": (r) => arrayField(r, "sessions") !== null,
    },
  });
  result.sessions = result.passed ? arrayField(result.res, "sessions") || [] : [];
  return result;
}

export function revokeSession({ baseUrl, apiKey, sessionId, targetSessionId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    service: USER,
    method: "RevokeSession",
    body: { session_id: targetSessionId },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "revoke",
    checks: {
      "status is 200": (r) => r.status === 200,
    },
  });
}

export function logoutUser({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    service: USER,
    method: "Logout",
    body: {},
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "logout",
    checks: {
      "status is 200": (r) => r.status === 200,
    },
  });
}

export function logoutAll({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    service: USER,
    method: "LogoutAll",
    body: {},
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "logoutall",
    checks: {
      "status is 200": (r) => r.status === 200,
    },
  });
}

export function userCleanup({ baseUrl, apiKey, batchLimit, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: USER,
    method: "Cleanup",
    body: { batch_limit: batchLimit },
    apiKey,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "usercleanup",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a deleted count": (r) => countField(r, "deleted") !== null,
    },
  });
  result.deleted = result.passed ? countField(result.res, "deleted") : null;
  return result;
}

// --- PaymentWorkerService --------------------------------------------------

export function ingestEvent({ baseUrl, apiKey, event, timeout, timeoutMs, metrics, scenario }) {
  const payloadText = typeof event.payload === "string" ? event.payload : JSON.stringify(event.payload);
  const result = call({
    baseUrl,
    service: PAYMENT_WORKER,
    method: "IngestEvent",
    body: {
      event_id: event.eventId,
      environment: event.environment,
      event_type: event.eventType,
      occurred_at: event.occurredAtIso,
      user_id: event.userId || "",
      customer_id: event.customerId || "",
      subscription_id: event.subscriptionId || "",
      payload: b64encode(payloadText),
    },
    apiKey,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "ingest",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries an inserted flag": (r) => boolField(r, "inserted") !== null,
    },
  });
  result.inserted = result.passed ? boolField(result.res, "inserted") : null;
  return result;
}

// Ingest-side validation rejection: the event never reaches the store, so
// the row scores on the expectation metric like other expected refusals.
export function expectIngestRejection({ baseUrl, apiKey, event, timeout, metrics, scenario }) {
  const payloadText = typeof event.payload === "string" ? event.payload : JSON.stringify(event.payload);
  return expectRejection({
    baseUrl,
    service: PAYMENT_WORKER,
    method: "IngestEvent",
    body: {
      event_id: event.eventId,
      environment: event.environment,
      event_type: event.eventType,
      occurred_at: event.occurredAtIso,
      user_id: event.userId || "",
      customer_id: event.customerId || "",
      subscription_id: event.subscriptionId || "",
      payload: b64encode(payloadText),
    },
    apiKey,
    timeout,
    metrics,
    scenario,
    op: "ingest",
    expectedStatus: 400,
    expectedCode: "invalid_argument",
  });
}

export function processBatch({ baseUrl, apiKey, batchLimit, lease, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: PAYMENT_WORKER,
    method: "ProcessBatch",
    body: { batch_limit: batchLimit, lease },
    apiKey,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "process",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries outcome counts": (r) =>
        countField(r, "applied") !== null &&
        countField(r, "stale") !== null &&
        countField(r, "ignored") !== null &&
        countField(r, "retried") !== null &&
        countField(r, "orphaned") !== null,
    },
  });
  result.counts = result.passed
    ? {
        applied: countField(result.res, "applied"),
        stale: countField(result.res, "stale"),
        ignored: countField(result.res, "ignored"),
        retried: countField(result.res, "retried"),
        orphaned: countField(result.res, "orphaned"),
      }
    : null;
  return result;
}

export function sweepPayments({ baseUrl, apiKey, environment, batchLimit, sweepTimeIso, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: PAYMENT_WORKER,
    method: "Sweep",
    body: { environment, batch_limit: batchLimit, sweep_time: sweepTimeIso },
    apiKey,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "sweep",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a canceled count": (r) => countField(r, "canceled") !== null,
    },
  });
  result.canceled = result.passed ? countField(result.res, "canceled") : null;
  return result;
}

export function paymentCleanup({ baseUrl, apiKey, olderThan, batchLimit, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: PAYMENT_WORKER,
    method: "Cleanup",
    body: { older_than: olderThan, batch_limit: batchLimit },
    apiKey,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "paymentcleanup",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a deleted count": (r) => countField(r, "deleted") !== null,
    },
  });
  result.deleted = result.passed ? countField(result.res, "deleted") : null;
  return result;
}

// --- ChatService facade (downstream) ---------------------------------------

export function createChat({ baseUrl, apiKey, sessionId, content, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: CHAT,
    method: "CreateChat",
    body: { initial_message: content },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "createchat",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a chat id": (r) => jsonString(r, "id") !== "",
    },
  });
  result.chatId = result.passed ? jsonString(result.res, "id") : null;
  return result;
}

export function saveUserMessage({ baseUrl, apiKey, sessionId, chatId, content, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    service: CHAT,
    method: "SaveUserMessage",
    body: { chat_id: chatId, content },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "saveuser",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a message id": (r) => jsonString(r, "id") !== "",
    },
  });
  result.messageId = result.passed ? jsonString(result.res, "id") : null;
  return result;
}

export function getChat({ baseUrl, apiKey, sessionId, chatId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    service: CHAT,
    method: "GetChat",
    body: { chat_id: chatId },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "getchat",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries the chat id": (r) => jsonString(r, "id") === chatId,
    },
  });
}

export function getChatHistory({ baseUrl, apiKey, sessionId, chatId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    service: CHAT,
    method: "GetChatHistory",
    body: { chat_id: chatId, limit: 50 },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "history",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries messages": (r) => arrayField(r, "messages") !== null,
    },
  });
}

export function listChats({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    service: CHAT,
    method: "ListChats",
    body: { limit: 50 },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "listchats",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries chats": (r) => arrayField(r, "chats") !== null,
    },
  });
}

export function renameChat({ baseUrl, apiKey, sessionId, chatId, title, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    service: CHAT,
    method: "RenameChat",
    body: { chat_id: chatId, title },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "renamechat",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries the new title": (r) => jsonString(r, "title") === title,
    },
  });
}

export function deleteChat({ baseUrl, apiKey, sessionId, chatId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    service: CHAT,
    method: "DeleteChat",
    body: { chat_id: chatId },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "deletechat",
    checks: {
      "status is 200": (r) => r.status === 200,
    },
  });
}

// --- InferenceService facade (downstream) ----------------------------------

export function detect({ baseUrl, apiKey, sessionId, text, modelId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    service: INFERENCE,
    method: "Detect",
    body: { text, model_id: modelId },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "detect",
    checks: {
      "status is 200": (r) => r.status === 200,
      "echoes the model": (r) => jsonString(r, "modelId") === modelId,
      "carries a confidence score": (r) => jsonNumber(r, "confidenceScore") !== null,
    },
  });
}

// --- Probes ------------------------------------------------------------------

export function checkHealth({ baseUrl, timeout, scenario }) {
  const tags = { scenario };
  const res = healthCheck({ baseUrl, timeout, tags });
  return check(
    res,
    {
      "status is 200": (r) => r.status === 200,
      "status is ok": (r) => bodyObject(r).status === "ok",
    },
    tags,
  );
}

// Readiness samples backpressure during a run; a 503 is a not-ready tick, not
// a failure (users' ready body reads "ready", unlike health's "ok").
export function checkReadiness({ baseUrl, timeout, metrics, scenario }) {
  const tags = { scenario };
  const res = readinessCheck({ baseUrl, timeout, tags });
  metrics.checks.add(1, tags);
  const ready = res.status === 200;
  if (!ready) {
    metrics.notReady.add(1, { ...tags, status: String(res.status) });
  }
  check(res, { "readiness reachable": (r) => r.status === 200 || r.status === 503 }, tags);
  return { res, ready };
}

export function chatIds(res) {
  const chats = arrayField(res, "chats");
  return chats ? chats.map((chat) => chat && chat.id).filter(Boolean) : [];
}

export function messageIds(res) {
  const messages = arrayField(res, "messages");
  return messages ? messages.map((message) => message && message.id).filter(Boolean) : [];
}

// Service name constants for expectRejection rows.
export const SERVICES = { AUTH, USER, PAYMENT, PAYMENT_WORKER, CHAT, INFERENCE };
