import { Counter, Rate, Trend } from "k6/metrics";

const DEFAULT_OPS = [
  "register",
  "login",
  "getme",
  "getusage",
  "listsessions",
  "revoke",
  "logout",
  "logoutall",
  "usercleanup",
  "ingest",
  "process",
  "sweep",
  "paymentcleanup",
];

// One metric set per scenario prefix: the aggregate trend carries the
// threshold, the per-procedure trends say which call moved it.
export function createRpcMetrics(prefix, operations) {
  const op = {};
  for (const name of operations || DEFAULT_OPS) {
    op[name] = new Trend(`${prefix}_${name}_duration`, true);
  }
  return {
    duration: new Trend(`${prefix}_duration`, true),
    successRate: new Rate(`${prefix}_success_rate`),
    failures: new Counter(`${prefix}_failures`),
    timeouts: new Counter(`${prefix}_timeouts`),
    rateLimited: new Counter(`${prefix}_rate_limited`),
    op,
  };
}

export function createReadinessMetrics(prefix) {
  return {
    notReady: new Counter(`${prefix}_not_ready_total`),
    checks: new Counter(`${prefix}_checks_total`),
  };
}

// The expected-failure rows score on their own set: a refused call is the
// row's success, not a failure of the run.
export function createExpectationMetrics(prefix) {
  return {
    successRate: new Rate(`${prefix}_expectation_rate`),
    failures: new Counter(`${prefix}_expectation_failures`),
  };
}

