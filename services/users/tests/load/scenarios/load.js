import exec from "k6/execution";

import { getRuntimeConfig, readPositiveInt, readRatio, readStages } from "../lib/config.js";
import {
  checkReadiness,
  createChat,
  deleteChat,
  detect,
  getChatHistory,
  getMe,
  getUsage,
  ingestEvent,
  listSessions,
  loginUser,
  logoutAll,
  logoutUser,
  processBatch,
  registerUser,
  revokeSession,
  saveUserMessage,
  sweepPayments,
} from "../lib/connect.js";
import { isoTime, messageContent, paddlePayload, pickWeighted, runSuffix, uniqueEmail } from "../lib/data.js";
import { createDownstreamMetrics, createReadinessMetrics, createRpcMetrics, createStreamMetrics } from "../lib/metrics.js";
import { analyzeDocument, summarizeStream } from "../lib/streaming.js";
import { check } from "k6";

const metrics = createRpcMetrics("users_load");
const downstreamMetrics = createDownstreamMetrics("users_load_downstream");
const streamMetrics = createStreamMetrics("users_load_stream");
const readiness = createReadinessMetrics("users_load_readiness");

const p95ThresholdMs = readPositiveInt("USERS_LOAD_P95_MS", 500);
const p99ThresholdMs = readPositiveInt("USERS_LOAD_P99_MS", 1000);
const minSuccessRate = readRatio("USERS_LOAD_MIN_SUCCESS_RATE", 0.99);

// The shape dial: duration:arrivals-per-second steps read from the file. Local
// defaults stay tiny (see .env.load.example); the VU ceiling is hard-capped
// at 10 so a careless STAGES edit drops iterations instead of frying the host.
const stages = readStages("STAGES", "5s:1,10s:2,5s:0");
const maxVUs = Math.min(readPositiveInt("MAX_VUS", 5), 10);

export const options = {
  scenarios: {
    load: {
      executor: "ramping-arrival-rate",
      exec: "loadScenario",
      startRate: stages[0].target,
      timeUnit: "1s",
      preAllocatedVUs: maxVUs,
      maxVUs,
      stages,
      gracefulStop: "30s",
      tags: {
        service: "users",
        test_type: "load",
      },
    },
  },
  thresholds: {
    checks: [`rate>=${minSuccessRate}`],
    users_load_success_rate: [`rate>=${minSuccessRate}`],
    users_load_duration: [`p(95)<${p95ThresholdMs}`, `p(99)<${p99ThresholdMs}`],
  },
};

export function setup() {
  return { suffix: runSuffix() };
}

function analyzeText(chars) {
  const sentence = "lorem ipsum dolor sit amet analytic document for load testing. ";
  return sentence.repeat(Math.ceil(chars / sentence.length)).slice(0, chars);
}

function readWorkflow(common, sessionId) {
  // First GetMe is the cold cache-aside fill; the second is a warm hit.
  getMe({ ...common, sessionId });
  getUsage({ ...common, sessionId });
  listSessions({ ...common, sessionId });
  getMe({ ...common, sessionId });
}

function authWorkflow(config, common, email, registerSessionId) {
  const login = loginUser({ ...common, email, password: config.password });
  if (!login.passed) {
    return;
  }
  getMe({ ...common, sessionId: login.sessionId });
  // Terminal: LogoutAll revokes every session of the arrival account.
  logoutAll({ ...common, sessionId: registerSessionId });
}

function sessionWorkflow(config, common, email) {
  const login = loginUser({ ...common, email, password: config.password });
  if (!login.passed) {
    return null;
  }
  return login.sessionId;
}

function ingestWorkflow(config, common, userId, stamp) {
  for (let i = 0; i < 2; i += 1) {
    const subscriptionId = `sub_${stamp}_${i}`;
    ingestEvent({
      ...common,
      event: {
        eventId: `evt_${stamp}_ingest_${i}`,
        environment: config.paymentEnvironment,
        eventType: "subscription.created",
        occurredAtIso: isoTime(Date.now()),
        userId,
        subscriptionId,
        payload: paddlePayload({
          id: subscriptionId,
          subscriptionId,
          status: "active",
          endsAtIso: isoTime(Date.now() + 24 * 60 * 60 * 1000),
          userId,
        }),
      },
    });
  }
}

function batchWorkflow(config, common, sessionId, userId, stamp) {
  const subscriptionId = `sub_${stamp}_batch`;
  ingestEvent({
    ...common,
    event: {
      eventId: `evt_${stamp}_batch`,
      environment: config.paymentEnvironment,
      eventType: "subscription.created",
      occurredAtIso: isoTime(Date.now()),
      userId,
      subscriptionId,
      payload: paddlePayload({
        id: subscriptionId,
        subscriptionId,
        status: "active",
        // Already due: a sweep from any concurrent arrival may cancel it
        // first, so batch assertions stay shape-only.
        endsAtIso: isoTime(Date.now() - 60 * 1000),
        userId,
      }),
    },
  });
  processBatch({ ...common, batchLimit: config.paymentBatchLimit, lease: "60s" });
  sweepPayments({
    ...common,
    environment: config.paymentEnvironment,
    batchLimit: config.paymentBatchLimit,
    sweepTimeIso: isoTime(Date.now()),
  });
  getUsage({ ...common, sessionId });
}

function downstreamWorkflow(config, common, sessionId, stamp) {
  const downstream = { ...common, metrics: downstreamMetrics };
  const roll = Math.random();
  if (roll < config.streamShare) {
    const text = analyzeText(config.analyzeChars);
    const tags = { scenario: "load", op: "analyze" };
    const result = analyzeDocument({
      baseUrl: config.baseUrl,
      apiKey: config.apiKey,
      sessionId,
      text,
      modelId: config.modelId,
      timeout: config.streamTimeout,
      timeoutMs: config.streamTimeoutMs,
      tags,
    });
    const summary = summarizeStream(result, { textLength: text.length, modelId: config.modelId });
    if (summary.errorCode === "resource_exhausted") {
      streamMetrics.backpressure.add(1, tags);
      check(summary, { "shed under backpressure": () => true }, tags);
      return;
    }
    streamMetrics.duration.add(summary.durationMs, tags);
    streamMetrics.eventCount.add(summary.eventCount, tags);
    const passed = check(summary, {
      "stream completed": (s) => s.completed,
      "started valid": (s) => s.startedFirst && s.startedValid,
      "result well formed": (s) => s.resultLastSingle && s.resultValid,
    }, tags);
    streamMetrics.successRate.add(passed ? 1 : 0, tags);
    if (!passed || result.timedOut) {
      streamMetrics.failures.add(1, { ...tags, status: String(result.status), code: result.errorCode || result.parseError || "malformed" });
    }
    return;
  }
  if (roll < config.streamShare + (1 - config.streamShare) / 2) {
    const created = createChat({
      ...downstream,
      sessionId,
      content: messageContent(config.contentBytes),
    });
    if (!created.passed) {
      return;
    }
    saveUserMessage({ ...downstream, sessionId, chatId: created.chatId, content: messageContent(config.contentBytes) });
    getChatHistory({ ...downstream, sessionId, chatId: created.chatId });
    deleteChat({ ...downstream, sessionId, chatId: created.chatId });
    return;
  }
  detect({
    ...downstream,
    sessionId,
    text: "This short analytic sentence is for detection.",
    modelId: config.modelId,
  });
  void stamp;
}

// One arrival is one self-contained account: register, run one weighted
// workflow by DB-op profile, then log the account out (revoked sessions stay
// as tagged rows; there is no delete-user RPC).
export function loadScenario(data) {
  const config = getRuntimeConfig();
  const suffix = (data && data.suffix) || runSuffix();
  const stamp = `${suffix}_${exec.scenario.iterationInTest}`;
  const email = uniqueEmail(suffix, String(exec.scenario.iterationInTest));

  const common = {
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: "load",
  };

  const registered = registerUser({ ...common, email, password: config.password, firstName: "Load", lastName: "Run" });
  if (!registered.passed) {
    return;
  }
  const sessionId = registered.sessionId;
  const userId = registered.userId;

  const pairs = [
    [config.mix.read, "read"],
    [config.mix.auth, "auth"],
    [config.mix.session, "session"],
    [config.mix.ingest, "ingest"],
    [config.mix.batch, "batch"],
  ];
  if (config.downstreamServices) {
    pairs.push([config.mix.downstream, "downstream"]);
  }
  const workflow = pickWeighted(pairs);

  let terminalLogoutAll = false;
  if (workflow === "read") {
    readWorkflow(common, sessionId);
  } else if (workflow === "auth") {
    authWorkflow(config, common, email, sessionId);
    terminalLogoutAll = true;
  } else if (workflow === "session") {
    const second = sessionWorkflow(config, common, email);
    if (second) {
      listSessions({ ...common, sessionId });
      revokeSession({ ...common, sessionId, targetSessionId: second });
      getMe({ ...common, sessionId });
    }
  } else if (workflow === "ingest") {
    ingestWorkflow(config, common, userId, stamp);
  } else if (workflow === "batch") {
    batchWorkflow(config, common, sessionId, userId, stamp);
  } else if (workflow === "downstream") {
    downstreamWorkflow(config, common, sessionId, stamp);
  }

  if (!terminalLogoutAll) {
    logoutUser({ ...common, sessionId });
  }

  // Sample backpressure every 10th arrival without doubling request volume.
  if (exec.scenario.iterationInTest % 10 === 0) {
    checkReadiness({
      baseUrl: config.baseUrl,
      timeout: "5s",
      metrics: readiness,
      scenario: "load",
    });
  }
}
