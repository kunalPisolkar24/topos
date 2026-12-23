import { check, fail } from "k6";

import { getRuntimeConfig, readPositiveInt } from "../lib/config.js";
import {
  checkHealth,
  expectGraphQLRejection,
  expectMalformedJson,
  expectRESTRejection,
  getMe,
  getMeBudgetProbe,
  listSessions,
  loginUser,
  logoutAll,
  logoutUser,
  oauthBudgetProbe,
  registerUser,
  restCleanupSender,
  restGetMeSender,
  revokeSession,
  userCleanup,
} from "../lib/api.js";
import { oversizedPassword, runSuffix, uniqueEmail, usernameFromEmail } from "../lib/data.js";
import { createExpectationMetrics, createRpcMetrics } from "../lib/metrics.js";

const metrics = createRpcMetrics("users_smoke");
const expectations = createExpectationMetrics("users_smoke");

const p95ThresholdMs = readPositiveInt("USERS_LOAD_P95_MS", 500);
const p99ThresholdMs = readPositiveInt("USERS_LOAD_P99_MS", 1000);

export const options = {
  vus: 1,
  iterations: 1,
  summaryTrendStats: ["avg", "min", "med", "max", "p(90)", "p(95)", "p(99)"],
  thresholds: {
    checks: ["rate==1"],
    users_smoke_duration: [`p(95)<${p95ThresholdMs}`, `p(99)<${p99ThresholdMs}`],
  },
  tags: {
    service: "users",
    test_type: "smoke",
  },
};

const SCENARIO = "smoke";
const ZERO_UUID = "11111111-1111-1111-1111-111111111111";

const REGISTER = `mutation Register($input: RegisterInput!) { register(input: $input) { sessionId user { id email } } }`;
const LOGIN = `mutation Login($email: String!, $password: String!) { login(email: $email, password: $password) { sessionId user { id email } } }`;
const REVOKE = `mutation Revoke($id: ID!) { revokeSession(sessionId: $id) }`;
const OAUTH_SIGN_IN = `mutation OAuthSignIn($provider: OAuthProvider!, $idToken: String, $accessToken: String) { oauthSignIn(provider: $provider, idToken: $idToken, accessToken: $accessToken) { sessionId user { id email } } }`;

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

  function expectMeRejected(sessionId, label) {
    const result = expectRESTRejection({
      ...expectCommon,
      send: restGetMeSender({ baseUrl: config.baseUrl, apiKey: config.apiKey, sessionId, timeout: config.requestTimeout }),
      expectedStatus: 401,
      expectedCode: "unauthenticated",
      op: "getme",
    });
    if (!result.passed) {
      fail(`${label}: status=${result.status} code=${result.code}`);
    }
    return result;
  }

  if (!checkHealth({ baseUrl: config.baseUrl, timeout: config.requestTimeout, scenario: SCENARIO })) {
    fail("Smoke health check failed");
  }

  // --- Auth/session lifecycle ---------------------------------------------
  const emailA = uniqueEmail(suffix, "a");
  const regA = mustRegister(emailA, "Smoke register A");
  const sessionA1 = regA.sessionId;

  const dup = expectGraphQLRejection({
    ...expectCommon,
    query: REGISTER,
    variables: { input: { email: emailA, password: config.password, username: usernameFromEmail(emailA) } },
    expectedCode: "already_exists",
    op: "register",
  });
  if (!dup.passed) {
    fail(`Smoke duplicate register answered status=${dup.status} code=${dup.code}`);
  }
  const dupCase = expectGraphQLRejection({
    ...expectCommon,
    query: REGISTER,
    variables: { input: { email: emailA.toUpperCase(), password: config.password, username: usernameFromEmail(emailA) } },
    expectedCode: "already_exists",
    op: "register",
  });
  if (!dupCase.passed) {
    fail(`Smoke case-variant duplicate register answered status=${dupCase.status} code=${dupCase.code}`);
  }

  const wrongLogin = expectGraphQLRejection({
    ...expectCommon,
    query: LOGIN,
    variables: { email: emailA, password: "wrong-password-here-1" },
    expectedCode: "unauthenticated",
    op: "login",
  });
  if (!wrongLogin.passed) {
    fail(`Smoke wrong-password login answered status=${wrongLogin.status} code=${wrongLogin.code}`);
  }
  const ghostLogin = expectGraphQLRejection({
    ...expectCommon,
    query: LOGIN,
    variables: { email: uniqueEmail(suffix, "ghost"), password: config.password },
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
  expectMeRejected(sessionA1, "Smoke revoked session still authenticated");
  must(getMe({ ...common, sessionId: sessionA2 }), "Smoke GetMe A after revoke");

  const emailB = uniqueEmail(suffix, "b");
  const regB = mustRegister(emailB, "Smoke register B");
  const sessionB = regB.sessionId;
  must(
    revokeSession({ ...common, sessionId: sessionA2, targetSessionId: ZERO_UUID }),
    "Smoke revoke nonexistent session",
  );

  must(logoutUser({ ...common, sessionId: sessionA2 }), "Smoke Logout A");
  expectMeRejected(sessionA2, "Smoke logged-out session still authenticated");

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
  expectMeRejected(loginV.sessionId, "Smoke foreign revoke victim was not refused while the negative marker lives");

  // LogoutAll / epoch path on its own account.
  const emailC = uniqueEmail(suffix, "c");
  const regC = mustRegister(emailC, "Smoke register C");
  const loginC = mustLogin(emailC, "Smoke login C");
  must(logoutAll({ ...common, sessionId: regC.sessionId }), "Smoke LogoutAll C");
  for (const stale of [regC.sessionId, loginC.sessionId]) {
    expectMeRejected(stale, "Smoke LogoutAll left a session alive");
  }

  // --- Rejection matrix -------------------------------------------------------
  const matrix = [
    { label: "missing-api-key", kind: "me", apiKey: undefined, sessionId: sessionB, expectedStatus: 401, expectedCode: "unauthenticated", op: "getme" },
    { label: "wrong-api-key", kind: "me", apiKey: "wrong-key-0123456789abcd", sessionId: sessionB, expectedStatus: 401, expectedCode: "unauthenticated", op: "getme" },
    { label: "missing-session", kind: "me", apiKey: config.apiKey, sessionId: undefined, expectedStatus: 401, expectedCode: "unauthenticated", op: "getme" },
    { label: "bogus-session", kind: "me", apiKey: config.apiKey, sessionId: ZERO_UUID, expectedStatus: 401, expectedCode: "unauthenticated", op: "getme" },
    { label: "register-empty-email", kind: "graphql", query: REGISTER, variables: { input: { email: "", password: config.password, username: usernameFromEmail(uniqueEmail(suffix, "emptyemail")) } }, expectedCode: "invalid_argument", op: "register" },
    { label: "register-empty-password", kind: "graphql", query: REGISTER, variables: { input: { email: uniqueEmail(suffix, "emptypw"), password: "", username: usernameFromEmail(uniqueEmail(suffix, "emptypw")) } }, expectedCode: "invalid_argument", op: "register" },
    { label: "register-oversized-password", kind: "graphql", query: REGISTER, variables: { input: { email: uniqueEmail(suffix, "bigpw"), password: oversizedPassword(), username: usernameFromEmail(uniqueEmail(suffix, "bigpw")) } }, expectedCode: "invalid_argument", op: "register" },
    { label: "login-empty-password", kind: "graphql", query: LOGIN, variables: { email: emailB, password: "" }, expectedCode: "unauthenticated", op: "login" },
    { label: "login-oversized-password", kind: "graphql", query: LOGIN, variables: { email: emailB, password: oversizedPassword() }, expectedCode: "unauthenticated", op: "login" },
    { label: "revoke-malformed-session", kind: "graphql", query: REVOKE, variables: { id: "not-a-uuid" }, sessionId: sessionB, expectedCode: "invalid_argument", op: "revoke" },
    { label: "session-cleanup-zero", kind: "cleanup", batchLimit: 0, expectedStatus: 400, expectedCode: "invalid_argument", op: "usercleanup" },
    { label: "session-cleanup-over-max", kind: "cleanup", batchLimit: 10001, expectedStatus: 400, expectedCode: "invalid_argument", op: "usercleanup" },
    { label: "oauth-no-proof", kind: "graphql", query: OAUTH_SIGN_IN, variables: { provider: "GOOGLE" }, expectedCode: "invalid_argument", op: "oauth" },
    { label: "oauth-provider-no-token", kind: "graphql", query: OAUTH_SIGN_IN, variables: { provider: "GOOGLE" }, expectedCode: "invalid_argument", op: "oauth" },
  ];
  for (const row of matrix) {
    let result;
    if (row.kind === "graphql") {
      result = expectGraphQLRejection({
        ...expectCommon,
        query: row.query,
        variables: row.variables,
        sessionId: row.sessionId,
        expectedCode: row.expectedCode,
        op: row.op,
      });
    } else if (row.kind === "cleanup") {
      result = expectRESTRejection({
        ...expectCommon,
        send: restCleanupSender({ baseUrl: config.baseUrl, apiKey: config.apiKey, batchLimit: row.batchLimit, timeout: config.requestTimeout }),
        expectedStatus: row.expectedStatus,
        expectedCode: row.expectedCode,
        op: row.op,
      });
    } else {
      result = expectRESTRejection({
        ...expectCommon,
        send: restGetMeSender({ baseUrl: config.baseUrl, apiKey: row.apiKey, sessionId: row.sessionId, timeout: config.requestTimeout }),
        expectedStatus: row.expectedStatus,
        expectedCode: row.expectedCode,
        op: row.op,
      });
    }
    if (!result.passed) {
      fail(`Smoke case ${row.label} answered status=${result.status} code=${result.code}`);
    }
  }

  const malformed = expectMalformedJson({
    ...expectCommon,
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    timeout: config.requestTimeout,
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
