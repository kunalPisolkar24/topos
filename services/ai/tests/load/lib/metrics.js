import { Counter, Rate, Trend } from "k6/metrics";

const DEFAULT_OPS = [
  "index",
  "delete",
  "search",
  "related",
  "interaction",
  "feed",
  "summary",
  "tags",
  "generate",
  "chat",
  "chatstream",
  "postcleanup",
  "interactioncleanup",
];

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
    op,
  };
}

export function createReadinessMetrics(prefix) {
  return {
    notReady: new Counter(`${prefix}_not_ready_total`),
    checks: new Counter(`${prefix}_checks_total`),
  };
}

export function createExpectationMetrics(prefix) {
  return {
    successRate: new Rate(`${prefix}_expectation_rate`),
    failures: new Counter(`${prefix}_expectation_failures`),
  };
}
