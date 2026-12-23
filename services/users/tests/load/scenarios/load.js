import exec from "k6/execution";

import { getRuntimeConfig, readPositiveInt, readRatio, readStages } from "../lib/config.js";
import {
  checkReadiness,
  getMe,
  getUsage,
  listSessions,
  loginUser,
  logoutAll,
  logoutUser,
  registerUser,
  revokeSession,
} from "../lib/connect.js";
import { pickWeighted, runSuffix, uniqueEmail } from "../lib/data.js";
import { createReadinessMetrics, createRpcMetrics } from "../lib/metrics.js";
import { check } from "k6";

const metrics = createRpcMetrics("users_load");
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

  const pairs = [
    [config.mix.read, "read"],
    [config.mix.auth, "auth"],
    [config.mix.session, "session"],
  ];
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
