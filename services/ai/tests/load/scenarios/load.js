import exec from "k6/execution";

import { getRuntimeConfig, readPositiveInt, readRatio, readStages } from "../lib/config.js";
import {
  chatAnswer,
  chatStream,
  checkReadiness,
  deletePost,
  generateSummary,
  indexPost,
  recordInteraction,
  recommendFeed,
  relatedPosts,
  searchPosts,
} from "../lib/api.js";
import { bodyOfBytes, idempotencyKey, pickWeighted, postId, runSuffix, searchQuery, userId } from "../lib/data.js";
import { createReadinessMetrics, createRpcMetrics } from "../lib/metrics.js";

const metrics = createRpcMetrics("ai_load");
const readiness = createReadinessMetrics("ai_load_readiness");

const p95ThresholdMs = readPositiveInt("AI_LOAD_P95_MS", 7000);
const p99ThresholdMs = readPositiveInt("AI_LOAD_P99_MS", 10000);
const minSuccessRate = readRatio("AI_LOAD_MIN_SUCCESS_RATE", 0.99);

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
        service: "ai",
        test_type: "load",
      },
    },
  },
  summaryTrendStats: ["avg", "min", "med", "max", "p(90)", "p(95)", "p(99)"],
  thresholds: {
    checks: [`rate>=${minSuccessRate}`],
    ai_load_success_rate: [`rate>=${minSuccessRate}`],
    ai_load_duration: [`p(95)<${p95ThresholdMs}`, `p(99)<${p99ThresholdMs}`],
  },
};

export function setup() {
  return { suffix: runSuffix() };
}

const KINDS = ["view", "like", "save"];

export function loadScenario(data) {
  const config = getRuntimeConfig();
  const suffix = (data && data.suffix) || runSuffix();
  const iteration = exec.scenario.iterationInTest;
  const post = postId(suffix, String(iteration));
  const user = userId(suffix, String(iteration));
  const query = searchQuery(suffix);

  const common = {
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: "load",
  };

  const indexed = indexPost({
    ...common,
    postId: post,
    idempotencyKey: idempotencyKey(suffix, `index-${iteration}`),
    title: `Load post ${iteration}`,
    body: bodyOfBytes(suffix, config.postBodyBytes),
    summary: "load",
    tags: ["load"],
  });
  if (!indexed.passed) {
    return;
  }

  const workflow = pickWeighted([
    [config.mix.search, "search"],
    [config.mix.interact, "interact"],
    [config.mix.generate, "generate"],
    [config.mix.chat, "chat"],
  ]);

  if (workflow === "search") {
    searchPosts({ ...common, query, limit: 10 });
    relatedPosts({ ...common, postId: post });
  } else if (workflow === "interact") {
    recordInteraction({
      ...common,
      userId: user,
      postId: post,
      kind: KINDS[iteration % KINDS.length],
      idempotencyKey: idempotencyKey(suffix, `interact-${iteration}`),
    });
    recommendFeed({ ...common, userId: user, limit: 10 });
  } else if (workflow === "generate") {
    generateSummary({ ...common, text: bodyOfBytes(suffix, config.postBodyBytes) });
  } else {
    chatAnswer({ ...common, query });
    chatStream({ ...common, query });
  }

  deletePost({
    ...common,
    postId: post,
    idempotencyKey: idempotencyKey(suffix, `delete-${iteration}`),
  });

  if (iteration % 10 === 0) {
    checkReadiness({
      baseUrl: config.baseUrl,
      timeout: "5s",
      metrics: readiness,
      scenario: "load",
    });
  }
}
