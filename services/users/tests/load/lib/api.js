import { check } from "k6";

import { usernameFromEmail } from "./data.js";
import { cleanup as cleanupRequest, getMe as getMeRequest, graphql, graphqlUrl, healthCheck, postRaw, readinessCheck } from "./transports/http.js";

export function bodyObject(res) {
  try {
    const value = res.json();
    return value && typeof value === "object" ? value : {};
  } catch (_e) {
    return {};
  }
}

function gqlErrors(res) {
  const errors = bodyObject(res).errors;
  return Array.isArray(errors) ? errors : [];
}

function hasGraphQLErrors(res) {
  return gqlErrors(res).length > 0;
}

// Wire code, lowercased: GraphQL extensions.code on field errors, the
// REST body's code field otherwise.
export function errorCode(res) {
  const errors = gqlErrors(res);
  if (errors.length > 0) {
    const code = errors[0].extensions && errors[0].extensions.code;
    return typeof code === "string" ? code.toLowerCase() : "";
  }
  if (res.status === 200) {
    return "ok";
  }
  const code = bodyObject(res).code;
  return typeof code === "string" ? code.toLowerCase() : "";
}

function dataField(res, field) {
  const data = bodyObject(res).data;
  if (!data || typeof data !== "object") {
    return {};
  }
  const value = data[field];
  return value && typeof value === "object" && !Array.isArray(value) ? value : {};
}

function fieldValue(res, field) {
  const data = bodyObject(res).data;
  return data && typeof data === "object" ? data[field] : undefined;
}

function numberField(obj, field) {
  const value = obj[field];
  return typeof value === "number" && Number.isFinite(value) ? value : null;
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
  if (metrics.rateLimited && isRateLimited(res)) {
    metrics.rateLimited.add(1, tags);
  }
}

function recordExpectation(metrics, res, passed, tags) {
  metrics.successRate.add(passed ? 1 : 0, tags);
  if (!passed) {
    metrics.failures.add(1, { ...tags, status: String(res.status), code: errorCode(res) });
  }
}

function isRateLimited(res) {
  return res.status === 429 || errorCode(res) === "rate_limited";
}

// One GraphQL operation on the happy path.
function callGraphQL({ baseUrl, query, variables, apiKey, sessionId, timeout, timeoutMs, metrics, scenario, op, checks }) {
  const tags = { scenario, op };
  const startedAt = Date.now();
  const res = graphql({ baseUrl, query, variables, apiKey, sessionId, timeout, tags });
  const duration = Date.now() - startedAt;
  const passed = check(res, checks, tags);
  recordHappy(metrics, op, res, passed, duration, timeoutMs, tags);
  return { res, passed, duration, status: res.status, code: errorCode(res) };
}

// One REST call on the happy path.
function callREST({ send, timeoutMs, metrics, scenario, op, checks }) {
  const tags = { scenario, op };
  const startedAt = Date.now();
  const res = send(tags);
  const duration = Date.now() - startedAt;
  const passed = check(res, checks, tags);
  recordHappy(metrics, op, res, passed, duration, timeoutMs, tags);
  return { res, passed, duration, status: res.status, code: errorCode(res) };
}

// A GraphQL field error is the expected answer: HTTP 200, errors[0]
// carries the wire code.
export function expectGraphQLRejection({ baseUrl, apiKey, sessionId, query, variables, expectedCode, timeout, metrics, scenario, op }) {
  const tags = { scenario, op };
  const res = graphql({ baseUrl, query, variables, apiKey, sessionId, timeout, tags });
  const passed = check(
    res,
    {
      "rejected with the expected code": (r) => errorCode(r) === expectedCode,
    },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res) };
}

// A REST rejection carries a real HTTP status plus the body's code.
export function expectRESTRejection({ send, expectedStatus, expectedCode, metrics, scenario, op }) {
  const tags = { scenario, op };
  const res = send(tags);
  const checks = {
    "rejected with the expected status": (r) => r.status === expectedStatus,
  };
  if (expectedCode) {
    checks["rejected with the expected code"] = (r) => errorCode(r) === expectedCode;
  }
  const passed = check(res, checks, tags);
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res) };
}

// A raw malformed-JSON probe against the GraphQL endpoint: the
// transport helpers always send valid JSON.
export function expectMalformedJson({ baseUrl, apiKey, timeout, metrics, scenario, op }) {
  const tags = { scenario, op };
  const res = postRaw({
    url: graphqlUrl(baseUrl),
    body: "{not-json",
    apiKey,
    timeout,
    tags,
  });
  const passed = check(
    res,
    {
      "rejected with the expected status": (r) => r.status === 400,
    },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res) };
}

const REGISTER = `mutation Register($input: RegisterInput!) { register(input: $input) { sessionId user { id email } } }`;
const LOGIN = `mutation Login($email: String!, $password: String!) { login(email: $email, password: $password) { sessionId user { id email } } }`;
const OAUTH_SIGN_IN = `mutation OAuthSignIn($provider: OAuthProvider!, $idToken: String, $accessToken: String) { oauthSignIn(provider: $provider, idToken: $idToken, accessToken: $accessToken) { sessionId user { id email } } }`;

// --- Mutations ---------------------------------------------------------------

export function registerUser({ baseUrl, apiKey, email, password, username, firstName, lastName, timeout, timeoutMs, metrics, scenario }) {
  const result = callGraphQL({
    baseUrl,
    query: REGISTER,
    variables: {
      input: {
        email,
        password,
        username: username || usernameFromEmail(email),
        firstName: firstName || null,
        lastName: lastName || null,
      },
    },
    apiKey,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "register",
    checks: {
      "status is 200": (r) => r.status === 200,
      "no graphql errors": (r) => !hasGraphQLErrors(r),
      "carries a session id": (r) => typeof dataField(r, "register").sessionId === "string" && dataField(r, "register").sessionId !== "",
      "carries the email": (r) => (dataField(r, "register").user || {}).email === email.toLowerCase(),
    },
  });
  result.sessionId = result.passed ? dataField(result.res, "register").sessionId : null;
  result.userId = result.passed ? (dataField(result.res, "register").user || {}).id || null : null;
  return result;
}

export function loginUser({ baseUrl, apiKey, email, password, timeout, timeoutMs, metrics, scenario }) {
  const result = callGraphQL({
    baseUrl,
    query: LOGIN,
    variables: { email, password },
    apiKey,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "login",
    checks: {
      "status is 200": (r) => r.status === 200,
      "no graphql errors": (r) => !hasGraphQLErrors(r),
      "carries a session id": (r) => typeof dataField(r, "login").sessionId === "string" && dataField(r, "login").sessionId !== "",
    },
  });
  result.sessionId = result.passed ? dataField(result.res, "login").sessionId : null;
  result.userId = result.passed ? (dataField(result.res, "login").user || {}).id || null : null;
  return result;
}

// The burst-budget driver: malformed OAuthSignIn calls (provider with
// no proof) are rejected by the resolver before any external verifier,
// Argon2, or database work — but the field middleware still burns
// write budget per call. Invalid-argument or rate-limited both pass.
export function oauthBudgetProbe({ baseUrl, apiKey, timeout, metrics, scenario }) {
  const tags = { scenario, op: "oauth" };
  const res = graphql({
    baseUrl,
    query: OAUTH_SIGN_IN,
    variables: { provider: "GOOGLE" },
    apiKey,
    timeout,
    tags,
  });
  const passed = check(
    res,
    { "the call is rejected or refused": (r) => errorCode(r) === "invalid_argument" || isRateLimited(r) },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res), refused: isRateLimited(res) };
}

export function revokeSession({ baseUrl, apiKey, sessionId, targetSessionId, timeout, timeoutMs, metrics, scenario }) {
  return callGraphQL({
    baseUrl,
    query: `mutation Revoke($id: ID!) { revokeSession(sessionId: $id) }`,
    variables: { id: targetSessionId },
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "revoke",
    checks: {
      "status is 200": (r) => r.status === 200,
      "no graphql errors": (r) => !hasGraphQLErrors(r),
      "revoked": (r) => fieldValue(r, "revokeSession") === true,
    },
  });
}

export function logoutUser({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  return callGraphQL({
    baseUrl,
    query: `mutation { logout }`,
    variables: {},
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "logout",
    checks: {
      "status is 200": (r) => r.status === 200,
      "no graphql errors": (r) => !hasGraphQLErrors(r),
      "logged out": (r) => fieldValue(r, "logout") === true,
    },
  });
}

export function logoutAll({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  return callGraphQL({
    baseUrl,
    query: `mutation { logoutAll }`,
    variables: {},
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "logoutall",
    checks: {
      "status is 200": (r) => r.status === 200,
      "no graphql errors": (r) => !hasGraphQLErrors(r),
      "logged out": (r) => fieldValue(r, "logoutAll") === true,
    },
  });
}

// --- Queries + REST ------------------------------------------------------------

export function listSessions({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  const result = callGraphQL({
    baseUrl,
    query: `query { sessions { id current } }`,
    variables: {},
    apiKey,
    sessionId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "listsessions",
    checks: {
      "status is 200": (r) => r.status === 200,
      "no graphql errors": (r) => !hasGraphQLErrors(r),
      "carries sessions": (r) => Array.isArray(fieldValue(r, "sessions")),
    },
  });
  result.sessions = result.passed ? fieldValue(result.res, "sessions") || [] : [];
  return result;
}

// GetMe is REST (GET /api/v1/me): the high-frequency profile read.
export function getMe({ baseUrl, apiKey, sessionId, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (tags) => getMeRequest({ baseUrl, apiKey, sessionId, timeout, tags }),
    timeoutMs,
    metrics,
    scenario,
    op: "getme",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a user id": (r) => typeof bodyObject(r).id === "string" && bodyObject(r).id !== "",
    },
  });
  result.userId = result.passed ? bodyObject(result.res).id : null;
  result.email = result.passed ? (typeof bodyObject(result.res).email === "string" ? bodyObject(result.res).email : "") : "";
  return result;
}

// The read-budget driver: cached GetMe calls are cheap, and the row only
// cares that the per-user read scope eventually refuses.
export function getMeBudgetProbe({ baseUrl, apiKey, sessionId, timeout, metrics, scenario }) {
  const tags = { scenario, op: "getme" };
  const res = getMeRequest({ baseUrl, apiKey, sessionId, timeout, tags });
  const passed = check(
    res,
    { "the call is accepted or refused": (r) => r.status === 200 || r.status === 429 },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res), refused: res.status === 429 };
}

export function userCleanup({ baseUrl, apiKey, batchLimit, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (tags) => cleanupRequest({ baseUrl, batchLimit, apiKey, timeout, tags }),
    timeoutMs,
    metrics,
    scenario,
    op: "usercleanup",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a deleted count": (r) => numberField(bodyObject(r), "deleted") !== null,
    },
  });
  result.deleted = result.passed ? numberField(bodyObject(result.res), "deleted") : null;
  return result;
}

// Senders for expectRESTRejection rows.
export function restGetMeSender({ baseUrl, apiKey, sessionId, timeout }) {
  return (tags) => getMeRequest({ baseUrl, apiKey, sessionId, timeout, tags });
}

export function restCleanupSender({ baseUrl, apiKey, batchLimit, timeout }) {
  return (tags) => cleanupRequest({ baseUrl, batchLimit, apiKey, timeout, tags });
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
