import { check, fail } from "k6";

import { getRuntimeConfig } from "../lib/config.js";
import {
  SERVICES,
  chatIds,
  checkHealth,
  createChat,
  deleteChat,
  detect,
  expectIngestRejection,
  expectMalformedJson,
  expectRejection,
  getChat,
  getChatHistory,
  getMe,
  getMeBudgetProbe,
  getUsage,
  ingestEvent,
  listChats,
  listSessions,
  loginUser,
  logoutAll,
  logoutUser,
  messageIds,
  oauthBudgetProbe,
  paymentCleanup,
  processBatch,
  registerUser,
  renameChat,
  revokeSession,
  saveUserMessage,
  sweepPayments,
  userCleanup,
} from "../lib/connect.js";
import { chatTitle, isoTime, messageContent, oversizedContent, oversizedPassword, paddlePayload, runSuffix, uniqueEmail } from "../lib/data.js";
import { createDownstreamMetrics, createExpectationMetrics, createRpcMetrics, createStreamMetrics } from "../lib/metrics.js";
import { analyzeDocument, evaluateStream } from "../lib/streaming.js";

const metrics = createRpcMetrics("users_smoke");
const downstreamMetrics = createDownstreamMetrics("users_smoke_downstream");
const expectations = createExpectationMetrics("users_smoke");
const streamMetrics = createStreamMetrics("users_smoke_stream");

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

function analyzeText(chars) {
  const sentence = "lorem ipsum dolor sit amet analytic document for load testing. ";
  return sentence.repeat(Math.ceil(chars / sentence.length)).slice(0, chars);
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
  const downstreamCommon = { ...common, metrics: downstreamMetrics };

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

  function expectPremium(sessionId, expected, label) {
    const usage = mustUsage(sessionId, label);
    if (usage.premium !== expected) {
      fail(`${label}: premium=${usage.premium}, want ${expected}`);
    }
    return usage;
  }

  function processFixed(sessionId, count, label) {
    for (let i = 0; i < count; i += 1) {
      must(
        processBatch({ ...common, batchLimit: config.paymentBatchLimit, lease: "60s" }),
        `${label} process attempt ${i}`,
      );
    }
  }

  function processUntilPremium(sessionId, expected, label) {
    for (let attempt = 0; attempt < config.smokeAttempts; attempt += 1) {
      must(
        processBatch({ ...common, batchLimit: config.paymentBatchLimit, lease: "60s" }),
        `${label} process attempt ${attempt}`,
      );
      const usage = mustUsage(sessionId, `${label} usage ${attempt}`);
      if (usage.premium === expected) {
        return;
      }
    }
    fail(`${label}: premium never became ${expected} within ${config.smokeAttempts} attempts`);
  }

  function sweepUntilPremiumFalse(sessionId, label) {
    for (let attempt = 0; attempt < config.smokeAttempts; attempt += 1) {
      must(
        sweepPayments({
          ...common,
          environment: config.paymentEnvironment,
          batchLimit: config.paymentBatchLimit,
          sweepTimeIso: isoTime(Date.now() + 60 * 1000),
        }),
        `${label} sweep attempt ${attempt}`,
      );
      const usage = mustUsage(sessionId, `${label} usage ${attempt}`);
      if (usage.premium === false) {
        return;
      }
    }
    fail(`${label}: premium never cleared within ${config.smokeAttempts} sweep attempts`);
  }

  function expectStreamCode(result, expectedCode, label) {
    const passed = check(
      result,
      { "stream refused with the expected code": (s) => s.errorCode === expectedCode },
      { scenario: SCENARIO, op: "analyze" },
    );
    expectations.successRate.add(passed ? 1 : 0, { scenario: SCENARIO, op: "analyze" });
    if (!passed) {
      expectations.failures.add(1, { scenario: SCENARIO, op: "analyze", status: String(result.status), code: result.errorCode });
      fail(`${label}: stream error=${result.errorCode} status=${result.status}, want ${expectedCode}`);
    }
  }

  function doStream({ sessionId, apiKey, text }) {
    return analyzeDocument({
      baseUrl: config.baseUrl,
      apiKey: apiKey === undefined ? config.apiKey : apiKey,
      sessionId,
      text,
      modelId: config.modelId,
      timeout: config.streamTimeout,
      timeoutMs: config.streamTimeoutMs,
      tags: { scenario: SCENARIO, op: "analyze" },
    });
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

  // --- Payments pipeline ----------------------------------------------------
  const emailP = uniqueEmail(suffix, "p");
  const regP = mustRegister(emailP, "Smoke register P");
  const sessionP = regP.sessionId;
  const userP = regP.userId;
  const now = Date.now();
  const tCreate = now - 10 * 60 * 1000;
  const customerId = `ctm_${suffix}`;

  const ping = must(
    ingestEvent({
      ...common,
      event: {
        eventId: `evt_${suffix}_ping`,
        environment: config.paymentEnvironment,
        eventType: "ping",
        occurredAtIso: isoTime(now - 9 * 60 * 1000),
        userId: userP,
        payload: {},
      },
    }),
    "Smoke ingest ping",
  );
  if (ping.inserted !== true) {
    fail("Smoke ingest ping was not inserted");
  }
  processFixed(sessionP, 2, "Smoke ping drain");
  expectPremium(sessionP, false, "Smoke premium after ping");

  // A valid-JSON but shapeless payload (no status) is rejected at ingest
  // before it reaches the store, and premium stays off.
  const shapeless = expectIngestRejection({
    ...expectCommon,
    event: {
      eventId: `evt_${suffix}_malformed`,
      environment: config.paymentEnvironment,
      eventType: "subscription.created",
      occurredAtIso: isoTime(now - 8 * 60 * 1000),
      userId: userP,
      subscriptionId: `sub_${suffix}_malformed`,
      payload: {},
    },
  });
  if (!shapeless.passed) {
    fail(`Smoke ingest shapeless = status=${shapeless.status} code=${shapeless.code}, want 400 invalid_argument`);
  }
  expectPremium(sessionP, false, "Smoke premium after shapeless");

  must(
    ingestEvent({
      ...common,
      event: {
        eventId: `evt_${suffix}_customer`,
        environment: config.paymentEnvironment,
        eventType: "customer.created",
        occurredAtIso: isoTime(tCreate),
        userId: userP,
        customerId,
        payload: paddlePayload({ id: customerId, customerId, email: emailP, status: "active" }),
      },
    }),
    "Smoke ingest customer",
  );
  processFixed(sessionP, 2, "Smoke customer drain");

  const sub1 = `sub_${suffix}_1`;
  must(
    ingestEvent({
      ...common,
      event: {
        eventId: `evt_${suffix}_sub1`,
        environment: config.paymentEnvironment,
        eventType: "subscription.created",
        occurredAtIso: isoTime(tCreate),
        customerId,
        subscriptionId: sub1,
        payload: paddlePayload({
          id: sub1,
          subscriptionId: sub1,
          customerId,
          status: "active",
          endsAtIso: isoTime(now + 30 * 24 * 60 * 60 * 1000),
        }),
      },
    }),
    "Smoke ingest subscription via customer",
  );
  processUntilPremium(sessionP, true, "Smoke premium via customer-resolved subscription");

  const dupEvent = must(
    ingestEvent({
      ...common,
      event: {
        eventId: `evt_${suffix}_sub1`,
        environment: config.paymentEnvironment,
        eventType: "subscription.canceled",
        occurredAtIso: isoTime(now - 60 * 1000),
        customerId,
        subscriptionId: sub1,
        payload: paddlePayload({ id: sub1, subscriptionId: sub1, customerId, status: "canceled", endsAtIso: isoTime(now - 5 * 60 * 1000) }),
      },
    }),
    "Smoke duplicate event ingest",
  );
  if (dupEvent.inserted !== false) {
    fail("Smoke duplicate event_id was inserted again");
  }

  must(
    ingestEvent({
      ...common,
      event: {
        eventId: `evt_${suffix}_stale`,
        environment: config.paymentEnvironment,
        eventType: "subscription.canceled",
        occurredAtIso: isoTime(tCreate - 5 * 60 * 1000),
        userId: userP,
        subscriptionId: sub1,
        payload: paddlePayload({ id: sub1, subscriptionId: sub1, customerId, status: "canceled", endsAtIso: isoTime(now - 5 * 60 * 1000) }),
      },
    }),
    "Smoke ingest stale cancel",
  );
  processFixed(sessionP, 2, "Smoke stale drain");
  expectPremium(sessionP, true, "Smoke premium after stale cancel");

  must(
    ingestEvent({
      ...common,
      event: {
        eventId: `evt_${suffix}_cancel`,
        environment: config.paymentEnvironment,
        eventType: "subscription.canceled",
        occurredAtIso: isoTime(now - 60 * 1000),
        userId: userP,
        subscriptionId: sub1,
        payload: paddlePayload({ id: sub1, subscriptionId: sub1, customerId, status: "canceled", endsAtIso: isoTime(now - 5 * 60 * 1000) }),
      },
    }),
    "Smoke ingest fresh cancel",
  );
  processUntilPremium(sessionP, false, "Smoke premium after fresh cancel");

  const sub2 = `sub_${suffix}_2`;
  must(
    ingestEvent({
      ...common,
      event: {
        eventId: `evt_${suffix}_sub2`,
        environment: config.paymentEnvironment,
        eventType: "subscription.created",
        occurredAtIso: isoTime(now - 30 * 1000),
        userId: userP,
        subscriptionId: sub2,
        customerId,
        payload: paddlePayload({ id: sub2, subscriptionId: sub2, customerId, status: "active", endsAtIso: isoTime(now + 5 * 1000), userId: userP }),
      },
    }),
    "Smoke ingest subscription 2",
  );
  processUntilPremium(sessionP, true, "Smoke premium after recreate");
  sweepUntilPremiumFalse(sessionP, "Smoke sweep");

  const payCleanup = must(
    paymentCleanup({ ...common, olderThan: "3153600000s", batchLimit: 1 }),
    "Smoke payment cleanup no-op",
  );
  if (payCleanup.deleted !== 0) {
    fail(`Smoke payment cleanup deleted ${payCleanup.deleted} rows, want 0`);
  }
  must(userCleanup({ ...common, batchLimit: 1 }), "Smoke session cleanup");

  // --- Downstream facades ---------------------------------------------------
  if (config.downstreamServices) {
    const emailD = uniqueEmail(suffix, "d");
    const regD = mustRegister(emailD, "Smoke register D");
    const sessionD = regD.sessionId;

    const created = must(
      createChat({ ...downstreamCommon, sessionId: sessionD, content: messageContent(config.contentBytes) }),
      "Smoke facade CreateChat",
    );
    const chatId = created.chatId;
    const saved = must(
      saveUserMessage({ ...downstreamCommon, sessionId: sessionD, chatId, content: messageContent(config.contentBytes) }),
      "Smoke facade SaveUserMessage",
    );
    const fetched = must(getChat({ ...downstreamCommon, sessionId: sessionD, chatId }), "Smoke facade GetChat");
    if (!messageIds(fetched.res).includes(saved.messageId)) {
      fail("Smoke facade GetChat did not carry the saved message");
    }
    const history = must(getChatHistory({ ...downstreamCommon, sessionId: sessionD, chatId }), "Smoke facade GetChatHistory");
    if (!messageIds(history.res).includes(saved.messageId)) {
      fail("Smoke facade history did not carry the saved message");
    }
    const listed = must(listChats({ ...downstreamCommon, sessionId: sessionD }), "Smoke facade ListChats");
    if (!chatIds(listed.res).includes(chatId)) {
      fail("Smoke facade list did not carry the chat");
    }
    const title = chatTitle();
    must(renameChat({ ...downstreamCommon, sessionId: sessionD, chatId, title }), "Smoke facade RenameChat");

    const foreign = expectRejection({
      ...expectCommon,
      service: SERVICES.CHAT,
      method: "GetChat",
      body: { chat_id: chatId },
      sessionId: sessionB,
      expectedStatus: 404,
      expectedCode: "not_found",
      op: "getchat",
    });
    if (!foreign.passed) {
      fail(`Smoke facade foreign GetChat answered status=${foreign.status} code=${foreign.code}`);
    }
    const oversized = expectRejection({
      ...expectCommon,
      service: SERVICES.CHAT,
      method: "SaveUserMessage",
      body: { chat_id: chatId, content: oversizedContent() },
      sessionId: sessionD,
      expectedStatus: 400,
      expectedCode: "invalid_argument",
      op: "saveuser",
    });
    if (!oversized.passed) {
      fail(`Smoke facade oversized content answered status=${oversized.status} code=${oversized.code}`);
    }

    must(deleteChat({ ...downstreamCommon, sessionId: sessionD, chatId }), "Smoke facade DeleteChat");
    const gone = expectRejection({
      ...expectCommon,
      service: SERVICES.CHAT,
      method: "GetChat",
      body: { chat_id: chatId },
      sessionId: sessionD,
      expectedStatus: 404,
      expectedCode: "not_found",
      op: "getchat",
    });
    if (!gone.passed) {
      fail(`Smoke facade delete left the chat readable: status=${gone.status} code=${gone.code}`);
    }

    // Inference: negatives first (no usage charged), then counted successes.
    const emptyDetect = expectRejection({
      ...expectCommon,
      service: SERVICES.INFERENCE,
      method: "Detect",
      body: { text: "   ", model_id: config.modelId },
      sessionId: sessionD,
      expectedStatus: 400,
      expectedCode: "invalid_argument",
      op: "detect",
    });
    if (!emptyDetect.passed) {
      fail(`Smoke empty Detect answered status=${emptyDetect.status} code=${emptyDetect.code}`);
    }
    const unknownModel = expectRejection({
      ...expectCommon,
      service: SERVICES.INFERENCE,
      method: "Detect",
      body: { text: "analytic text for detection", model_id: "no-such-model-xyz" },
      sessionId: sessionD,
      expectedStatus: 400,
      expectedCode: "invalid_argument",
      op: "detect",
    });
    if (!unknownModel.passed) {
      fail(`Smoke unknown-model Detect answered status=${unknownModel.status} code=${unknownModel.code}`);
    }
    expectStreamCode(doStream({ sessionId: sessionD, text: "" }), "invalid_argument", "Smoke empty stream");

    must(
      detect({ ...downstreamCommon, sessionId: sessionD, text: "This short analytic sentence is for detection.", modelId: config.modelId }),
      "Smoke facade Detect",
    );
    let usageD = mustUsage(sessionD, "Smoke usage after Detect");
    if (usageD.dailyCount !== 1) {
      fail(`Smoke usage after Detect dailyCount=${usageD.dailyCount}, want 1`);
    }

    const text = analyzeText(config.analyzeChars);
    const streamResult = doStream({ sessionId: sessionD, text });
    const evaluated = evaluateStream(streamResult, { textLength: text.length, modelId: config.modelId }, streamMetrics, { scenario: SCENARIO, op: "analyze" });
    if (!evaluated.passed) {
      fail(`Smoke stream malformed: error=${streamResult.errorCode} parse=${streamResult.parseError} events=${streamResult.events.length}`);
    }
    usageD = mustUsage(sessionD, "Smoke usage after stream");
    if (usageD.dailyCount !== 2) {
      fail(`Smoke usage after stream dailyCount=${usageD.dailyCount}, want 2`);
    }
  } else {
    const noChats = expectRejection({
      ...expectCommon,
      service: SERVICES.CHAT,
      method: "ListChats",
      body: { limit: 50 },
      sessionId: sessionB,
      expectedStatus: 503,
      expectedCode: "unavailable",
      op: "listchats",
    });
    if (!noChats.passed) {
      fail(`Smoke ListChats without downstream answered status=${noChats.status} code=${noChats.code}`);
    }
    const noDetect = expectRejection({
      ...expectCommon,
      service: SERVICES.INFERENCE,
      method: "Detect",
      body: { text: "analytic text for detection", model_id: config.modelId },
      sessionId: sessionB,
      expectedStatus: 503,
      expectedCode: "unavailable",
      op: "detect",
    });
    if (!noDetect.passed) {
      fail(`Smoke Detect without downstream answered status=${noDetect.status} code=${noDetect.code}`);
    }
    expectStreamCode(
      doStream({ sessionId: sessionB, text: "analytic text for streaming" }),
      "unavailable",
      "Smoke stream without downstream",
    );
  }

  // Streaming interceptor guards (both modes; refusals happen pre-downstream).
  expectStreamCode(doStream({ sessionId: sessionB, apiKey: null, text: "analytic text" }), "unauthenticated", "Smoke stream missing api key");
  expectStreamCode(doStream({ sessionId: ZERO_UUID, text: "analytic text" }), "unauthenticated", "Smoke stream bogus session");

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
    { label: "ingest-bad-environment", service: SERVICES.PAYMENT_WORKER, method: "IngestEvent", body: { event_id: `evt_${suffix}_badenv`, environment: "staging", event_type: "ping", occurred_at: isoTime(Date.now()), payload: "e30=" }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "ingest" },
    { label: "ingest-missing-payload", service: SERVICES.PAYMENT_WORKER, method: "IngestEvent", body: { event_id: `evt_${suffix}_nopayload`, environment: "sandbox", event_type: "ping", occurred_at: isoTime(Date.now()) }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "ingest" },
    { label: "process-batch-zero-limit", service: SERVICES.PAYMENT_WORKER, method: "ProcessBatch", body: { batch_limit: 0, lease: "60s" }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "process" },
    { label: "process-batch-zero-lease", service: SERVICES.PAYMENT_WORKER, method: "ProcessBatch", body: { batch_limit: 1, lease: "0s" }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "process" },
    { label: "sweep-missing-time", service: SERVICES.PAYMENT_WORKER, method: "Sweep", body: { environment: "sandbox", batch_limit: 1 }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "sweep" },
    { label: "sweep-zero-limit", service: SERVICES.PAYMENT_WORKER, method: "Sweep", body: { environment: "sandbox", batch_limit: 0, sweep_time: isoTime(Date.now()) }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "sweep" },
    { label: "payment-cleanup-zero-older-than", service: SERVICES.PAYMENT_WORKER, method: "Cleanup", body: { older_than: "0s", batch_limit: 1 }, apiKey: config.apiKey, expectedStatus: 400, expectedCode: "invalid_argument", op: "paymentcleanup" },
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
