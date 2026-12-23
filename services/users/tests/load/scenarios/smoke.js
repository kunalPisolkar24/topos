import { check, fail } from "k6";

import { getRuntimeConfig } from "../lib/config.js";
import {
  SERVICES,
  checkHealth,
  expectMalformedJson,
  expectRejection,
  getMe,
  getMeBudgetProbe,
  getUsage,
  listSessions,
  loginUser,
  logoutAll,
  logoutUser,
  oauthBudgetProbe,
  registerUser,
  revokeSession,
  userCleanup,
} from "../lib/connect.js";
import { isoTime, oversizedPassword, runSuffix, uniqueEmail } from "../lib/data.js";
import { createExpectationMetrics, createRpcMetrics } from "../lib/metrics.js";

const metrics = createRpcMetrics("users_smoke");
const expectations = createExpectationMetrics("users_smoke");

export const options = {
  vus: 1,
  iterations: 1,
  thresholds: {
    checks: ["rate==1"],
  },
  tags: {
    service: "users",
    test_type: "smoke",
  },
};

const SCENARIO = "smoke";
const ZERO_UUID = "11111111-1111-1111-1111-111111111111";

export function setup() {
  return { suffix: runSuffix() };
}

export default function (data) {
  const config = getRuntimeConfig();
  const suffix = (data && data.suffix) || runSuffix();
  const common = {
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  };
  const expectCommon = { ...common, metrics: expectations };

  function must(result, label) {
    if (!result.passed) {
      fail(`${label} failed: status=${result.status} code=${result.code}`);
    }
    return result;
  }

  function mustRegister(email, label) {
    return must(
      registerUser({ ...common, email, password: config.password, firstName: "Load", lastName: "Smoke" }),
      label || `Register ${email}`,
    );
  }

  function mustLogin(email, label) {
    return must(loginUser({ ...common, email, password: config.password }), label || `Login ${email}`);
  }

  function mustUsage(sessionId, label) {
    const result = must(getUsage({ ...common, sessionId }), label || "GetUsage");
    return result.usage;
  }

  if (!checkHealth({ baseUrl: config.baseUrl, timeout: config.requestTimeout, scenario: SCENARIO })) {
    fail("Smoke health check failed");
  }

  // --- Auth/session lifecycle ---------------------------------------------
  const emailA = uniqueEmail(suffix, "a");
  const regA = mustRegister(emailA, "Smoke register A");
  const sessionA1 = regA.sessionId;

  const dup = expectRejection({
    ...expectCommon,
    service: SERVICES.AUTH,
    method: "Register",
    body: { email: emailA, password: config.password },
    expectedStatus: 409,
    expectedCode: "already_exists",
    op: "register",
  });
  if (!dup.passed) {
    fail(`Smoke duplicate register answered status=${dup.status} code=${dup.code}`);
  }
  const dupCase = expectRejection({
    ...expectCommon,
    service: SERVICES.AUTH,
    method: "Register",
    body: { email: emailA.toUpperCase(), password: config.password },
    expectedStatus: 409,
    expectedCode: "already_exists",
    op: "register",
  });
  if (!dupCase.passed) {
    fail(`Smoke case-variant duplicate register answered status=${dupCase.status} code=${dupCase.code}`);
  }

  const wrongLogin = expectRejection({
    ...expectCommon,
    service: SERVICES.AUTH,
    method: "Login",
    body: { email: emailA, password: "wrong-password-here-1" },
    expectedStatus: 401,
    expectedCode: "unauthenticated",
    op: "login",
  });
  if (!wrongLogin.passed) {
    fail(`Smoke wrong-password login answered status=${wrongLogin.status} code=${wrongLogin.code}`);
  }
  const ghostLogin = expectRejection({
    ...expectCommon,
    service: SERVICES.AUTH,
    method: "Login",
    body: { email: uniqueEmail(suffix, "ghost"), password: config.password },
    expectedStatus: 401,
    expectedCode: "unauthenticated",
    op: "login",
  });
  if (!ghostLogin.passed) {
    fail(`Smoke ghost login answered status=${ghostLogin.status} code=${ghostLogin.code}`);
  }

  const loginA = mustLogin(emailA, "Smoke login A");
  const sessionA2 = loginA.sessionId;

  const meA = must(getMe({ ...common, sessionId: sessionA2 }), "Smoke GetMe A");
  if (meA.email !== emailA) {
    fail(`Smoke GetMe A email=${meA.email}, want ${emailA}`);
  }

  const usageA = mustUsage(sessionA2, "Smoke GetUsage A");
  if (usageA.dailyCount !== 0 || usageA.premium !== false || usageA.remaining !== usageA.dailyLimit) {
    fail(`Smoke GetUsage A = ${JSON.stringify(usageA)}, want fresh free allowance`);
  }

  const sessionsA = must(listSessions({ ...common, sessionId: sessionA2 }), "Smoke ListSessions A");
  const sessionIdsA = sessionsA.sessions.map((s) => s.id);
  if (!sessionIdsA.includes(sessionA1) || !sessionIdsA.includes(sessionA2)) {
    fail("Smoke ListSessions A did not carry both sessions");
  }
  for (const session of sessionsA.sessions) {
    if (session.id === sessionA2 && session.current !== true) {
      fail("Smoke ListSessions A did not mark the calling session current");
    }
    if (session.id === sessionA1 && session.current === true) {
      fail("Smoke ListSessions A marked a non-calling session current");
    }
  }

  // The live session keeps authenticating across repeated calls.
  must(getMe({ ...common, sessionId: sessionA2 }), "Smoke GetMe A repeat first");
  must(getMe({ ...common, sessionId: sessionA2 }), "Smoke GetMe A repeat second");

  must(revokeSession({ ...common, sessionId: sessionA2, targetSessionId: sessionA1 }), "Smoke RevokeSession A1");
  const revokedMe = expectRejection({
    ...expectCommon,
    service: SERVICES.USER,
    method: "GetMe",
    body: {},
    sessionId: sessionA1,
    expectedStatus: 401,
    expectedCode: "unauthenticated",
    op: "getme",
  });
  if (!revokedMe.passed) {
    fail(`Smoke revoked session still authenticated: status=${revokedMe.status} code=${revokedMe.code}`);
  }
  must(getMe({ ...common, sessionId: sessionA2 }), "Smoke GetMe A after revoke");

  const emailB = uniqueEmail(suffix, "b");
  const regB = mustRegister(emailB, "Smoke register B");
  const sessionB = regB.sessionId;
  must(
    revokeSession({ ...common, sessionId: sessionA2, targetSessionId: ZERO_UUID }),
    "Smoke revoke nonexistent session",
  );

  must(logoutUser({ ...common, sessionId: sessionA2 }), "Smoke Logout A");
  const loggedOutMe = expectRejection({
    ...expectCommon,
    service: SERVICES.USER,
    method: "GetMe",
    body: {},
    sessionId: sessionA2,
    expectedStatus: 401,
    expectedCode: "unauthenticated",
    op: "getme",
  });
  if (!loggedOutMe.passed) {
    fail(`Smoke logged-out session still authenticated: status=${loggedOutMe.status} code=${loggedOutMe.code}`);
  }

  // Foreign revoke, pinned to current behavior: sessions_revoke is scoped by
  // (id, user_id) so the DB row is untouched, but CachedSessions.RevokeSession
  // unconditionally invalidates the target's cache key and sets a negative
  // marker (TTL 1m), so the victim session is refused until the marker
  // expires even though it is still active in Postgres. When the service
  // learns to skip the marker on a zero-row revoke, this row must flip.
  const emailV = uniqueEmail(suffix, "v");
  mustRegister(emailV, "Smoke register V");
  const loginV = mustLogin(emailV, "Smoke login V");
  must(
    revokeSession({ ...common, sessionId: sessionB, targetSessionId: loginV.sessionId }),
    "Smoke foreign RevokeSession",
  );
  const poisoned = expectRejection({
    ...expectCommon,
    service: SERVICES.USER,
    method: "GetMe",
    body: {},
    sessionId: loginV.sessionId,
    expectedStatus: 401,
    expectedCode: "unauthenticated",
    op: "getme",
  });
  if (!poisoned.passed) {
    fail(`Smoke foreign revoke victim answered status=${poisoned.status} code=${poisoned.code}, want 401 while the negative marker lives`);
  }

  // LogoutAll / epoch path on its own account.
  const emailC = uniqueEmail(suffix, "c");
  const regC = mustRegister(emailC, "Smoke register C");
  const loginC = mustLogin(emailC, "Smoke login C");
  must(logoutAll({ ...common, sessionId: regC.sessionId }), "Smoke LogoutAll C");
  for (const stale of [regC.sessionId, loginC.sessionId]) {
    const afterAll = expectRejection({
      ...expectCommon,
      service: SERVICES.USER,
      method: "GetMe",
      body: {},
      sessionId: stale,
      expectedStatus: 401,
      expectedCode: "unauthenticated",
      op: "getme",
    });
    if (!afterAll.passed) {
      fail(`Smoke LogoutAll left a session alive: status=${afterAll.status} code=${afterAll.code}`);
    }
  }

  // --- Rejection matrix -------------------------------------------------------
  const matrix = [
    { label: "missing-api-key", service: SERVICES.USER, method: "GetMe", body: {}, apiKey: undefined, sessionId: sessionB, expectedStatus: 401, expectedCode: "unauthenticated", op: "getme" },
    { label: "wrong-api-key", service: SERVICES.USER, method: "GetMe", body: {}, apiKey: "wrong-key-0123456789abcd", sessionId: sessionB, expectedStatus: 401, expectedCode: "unauthenticated", op: "getme" },
    { label: "missing-session", service: SERVICES.USER, method: "GetMe", body: {}, apiKey: config.apiKey, sessionId: undefined, expectedStatus: 401, expectedCode: "unauthenticated", op: "getme" },
    { label: "bogus-session", service: SERVICES.USER, method: "GetMe", body: {}, apiKey: config.apiKey, sessionId: ZERO_UUID, expectedStatus: 401, expectedCode: "unauthenticated", op: "getme" },
    { label: "register-empty-email", service: SERVICES.AUTH, method: "Register", body: { email: "", password: config.password }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "register" },
    { label: "register-empty-password", service: SERVICES.AUTH, method: "Register", body: { email: uniqueEmail(suffix, "emptypw"), password: "" }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "register" },
    { label: "register-oversized-password", service: SERVICES.AUTH, method: "Register", body: { email: uniqueEmail(suffix, "bigpw"), password: oversizedPassword() }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "register" },
    { label: "login-empty-password", service: SERVICES.AUTH, method: "Login", body: { email: emailB, password: "" }, apiKey: config.apiKey, expectedStatus: 401, expectedCode: "unauthenticated", op: "login" },
    { label: "login-oversized-password", service: SERVICES.AUTH, method: "Login", body: { email: emailB, password: oversizedPassword() }, apiKey: config.apiKey, expectedStatus: 401, expectedCode: "unauthenticated", op: "login" },
    { label: "revoke-malformed-session", service: SERVICES.USER, method: "RevokeSession", body: { session_id: "not-a-uuid" }, apiKey: config.apiKey, sessionId: sessionB, expectedStatus: 400, expectedCode: "invalid_argument", op: "revoke" },
    { label: "session-cleanup-zero", service: SERVICES.USER, method: "Cleanup", body: { batch_limit: 0 }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "usercleanup" },
    { label: "session-cleanup-over-max", service: SERVICES.USER, method: "Cleanup", body: { batch_limit: 10001 }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "usercleanup" },
    { label: "oauth-no-proof", service: SERVICES.AUTH, method: "OAuthSignIn", body: {}, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "oauth" },
    { label: "oauth-provider-no-token", service: SERVICES.AUTH, method: "OAuthSignIn", body: { provider: "OAUTH_PROVIDER_GOOGLE" }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "oauth" },
  ];
  for (const row of matrix) {
    const result = expectRejection({ ...expectCommon, ...row });
    if (!result.passed) {
      fail(`Smoke case ${row.label} answered status=${result.status} code=${result.code}`);
    }
  }

  const malformed = expectMalformedJson({
    ...expectCommon,
    service: SERVICES.USER,
    method: "GetMe",
    sessionId: sessionB,
    op: "getme",
  });
  if (!malformed.passed) {
    fail(`Smoke malformed JSON answered status=${malformed.status} code=${malformed.code}`);
  }

  // --- Read budget (dedicated account; per-user scope) ------------------------
  const regR = mustRegister(uniqueEmail(suffix, "r"), "Smoke register R");
  let readRefused = false;
  for (let attempt = 0; attempt < config.readBudgetAttempts; attempt += 1) {
    const probe = getMeBudgetProbe({ ...expectCommon, sessionId: regR.sessionId });
    if (!probe.passed) {
      fail(`Smoke read-budget probe answered status=${probe.status} code=${probe.code}`);
    }
    if (probe.refused) {
      readRefused = true;
      break;
    }
  }
  if (!readRefused) {
    fail(`Smoke read budget was never refused within ${config.readBudgetAttempts} attempts`);
  }

  // --- Write budget (IP scope; must run last) ----------------------------------
  let writeRefused = false;
  const cap = config.writeLimit * 3;
  for (let attempt = 0; attempt < cap; attempt += 1) {
    const probe = oauthBudgetProbe({ ...expectCommon });
    if (!probe.passed) {
      fail(`Smoke write-budget probe answered status=${probe.status} code=${probe.code}`);
    }
    if (probe.refused) {
      writeRefused = true;
      break;
    }
  }
  if (!writeRefused) {
    fail(`Smoke write budget was never refused within ${cap} attempts`);
  }
}
