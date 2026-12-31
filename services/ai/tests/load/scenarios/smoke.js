import { fail } from "k6";

import { getRuntimeConfig } from "../lib/config.js";
import {
  chatAnswer,
  chatSender,
  chatStream,
  checkHealth,
  cleanupInteractionEvents,
  cleanupPostIndexEvents,
  cleanupSender,
  deletePost,
  deleteSender,
  expectMalformedJson,
  expectRejection,
  feedSender,
  generatePost,
  generateSender,
  generateSummary,
  generateTags,
  indexPost,
  indexSender,
  interactionSender,
  recordInteraction,
  recommendFeed,
  relatedPosts,
  searchPosts,
  searchSender,
  summarySender,
  tagsSender,
} from "../lib/api.js";
import {
  bodyOfBytes,
  idempotencyKey,
  oversizedIdempotencyKey,
  oversizedTag,
  postId,
  runSuffix,
  searchQuery,
  userId,
} from "../lib/data.js";
import { createExpectationMetrics, createRpcMetrics } from "../lib/metrics.js";
import { get } from "../lib/transports/http.js";

const metrics = createRpcMetrics("ai_smoke");
const expectations = createExpectationMetrics("ai_smoke");

export const options = {
  vus: 1,
  iterations: 1,
  summaryTrendStats: ["avg", "min", "med", "max", "p(90)", "p(95)", "p(99)"],
  thresholds: {
    checks: ["rate==1"],
  },
  tags: {
    service: "ai",
    test_type: "smoke",
  },
};

const SCENARIO = "smoke";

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
      fail(`${label} failed: status=${result.status} detail=${result.detail}`);
    }
    return result;
  }

  function expectRejected(result, label) {
    if (!result.passed) {
      fail(`${label}: status=${result.status} detail=${result.detail}`);
    }
    return result;
  }

  const body = bodyOfBytes(suffix, config.postBodyBytes);
  const query = searchQuery(suffix);

  if (!checkHealth({ baseUrl: config.baseUrl, timeout: config.requestTimeout, scenario: SCENARIO })) {
    fail("Smoke health check failed");
  }

  const postA = postId(suffix, "a");
  const postB = postId(suffix, "b");

  must(
    indexPost({
      ...common,
      postId: postA,
      idempotencyKey: idempotencyKey(suffix, "index-a"),
      title: "Load smoke alpha",
      body,
      summary: "alpha",
      tags: ["load", "smoke"],
    }),
    "Smoke index A",
  );

  const found = must(searchPosts({ ...common, query, limit: 10 }), "Smoke search");
  if (!found.postIds.includes(postA)) {
    fail(`Smoke search did not carry ${postA}: ${JSON.stringify(found.postIds)}`);
  }

  must(
    indexPost({
      ...common,
      postId: postB,
      idempotencyKey: idempotencyKey(suffix, "index-b"),
      title: "Load smoke beta",
      body,
      summary: "beta",
      tags: ["load", "smoke"],
    }),
    "Smoke index B",
  );

  const related = must(relatedPosts({ ...common, postId: postA }), "Smoke related A");
  if (!related.postIds.includes(postB)) {
    fail(`Smoke related did not carry ${postB}: ${JSON.stringify(related.postIds)}`);
  }

  const user = userId(suffix, "smoke-user");
  must(
    recordInteraction({
      ...common,
      userId: user,
      postId: postA,
      kind: "view",
      idempotencyKey: idempotencyKey(suffix, "view-a"),
    }),
    "Smoke interaction view",
  );
  must(
    recordInteraction({
      ...common,
      userId: user,
      postId: postA,
      kind: "save",
      idempotencyKey: idempotencyKey(suffix, "save-a"),
    }),
    "Smoke interaction save",
  );
  must(recommendFeed({ ...common, userId: user, limit: 10 }), "Smoke feed");

  must(generateSummary({ ...common, text: body }), "Smoke summary");

  if (config.generationStub) {
    expectRejected(
      expectRejection({
        ...expectCommon,
        send: tagsSender({ ...common, title: "Load smoke", body }),
        expectedStatus: 502,
        detailIncludes: "model returned unusable output",
        op: "tags",
      }),
      "Smoke tags under the Floci stub",
    );
    expectRejected(
      expectRejection({
        ...expectCommon,
        send: generateSender({ ...common, prompt: "Write about vector search" }),
        expectedStatus: 502,
        detailIncludes: "model returned unusable output",
        op: "generate",
      }),
      "Smoke generate under the Floci stub",
    );
  } else {
    must(generateTags({ ...common, title: "Load smoke", body }), "Smoke tags");
    must(generatePost({ ...common, prompt: "Write about vector search" }), "Smoke generate");
  }

  must(chatAnswer({ ...common, query }), "Smoke chat");
  must(chatStream({ ...common, query }), "Smoke chat stream");

  must(
    deletePost({
      ...common,
      postId: postA,
      idempotencyKey: idempotencyKey(suffix, "delete-a"),
    }),
    "Smoke delete A",
  );

  const afterDelete = must(searchPosts({ ...common, query, limit: 10 }), "Smoke search after delete");
  if (afterDelete.postIds.includes(postA)) {
    fail(`Smoke delete left ${postA} searchable`);
  }

  must(
    indexPost({
      ...common,
      postId: postB,
      idempotencyKey: idempotencyKey(suffix, "index-b"),
      title: "Load smoke beta",
      body,
      summary: "beta",
      tags: ["load", "smoke"],
    }),
    "Smoke idempotent replay of index B",
  );

  const cleanedPosts = must(
    cleanupPostIndexEvents({ ...common, batchLimit: 1, retentionDays: 365 }),
    "Smoke post-index cleanup",
  );
  if (cleanedPosts.deleted === null) {
    fail("Smoke post-index cleanup carried no deleted count");
  }
  const cleanedInteractions = must(
    cleanupInteractionEvents({ ...common, batchLimit: 1, retentionDays: 365 }),
    "Smoke interaction cleanup",
  );
  if (cleanedInteractions.deleted === null) {
    fail("Smoke interaction cleanup carried no deleted count");
  }

  const matrixPost = postId(suffix, "matrix");
  const matrixBody = bodyOfBytes(suffix, 512);
  const matrix = [
    {
      label: "missing-api-key",
      send: indexSender({ ...common, apiKey: undefined, postId: matrixPost, idempotencyKey: idempotencyKey(suffix, "matrix-1"), title: "Guarded", body: matrixBody }),
      expectedStatus: 401,
      detailIncludes: "invalid or missing API key",
      op: "index",
    },
    {
      label: "wrong-api-key",
      send: indexSender({ ...common, apiKey: "wrong-key-0123456789abcd", postId: matrixPost, idempotencyKey: idempotencyKey(suffix, "matrix-2"), title: "Guarded", body: matrixBody }),
      expectedStatus: 401,
      detailIncludes: "invalid or missing API key",
      op: "index",
    },
    {
      label: "index-missing-idempotency-key",
      send: indexSender({ ...common, postId: matrixPost, idempotencyKey: undefined, title: "Guarded", body: matrixBody }),
      expectedStatus: 422,
      detailIncludes: "Idempotency-Key",
      op: "index",
    },
    {
      label: "index-oversized-idempotency-key",
      send: indexSender({ ...common, postId: matrixPost, idempotencyKey: oversizedIdempotencyKey(), title: "Guarded", body: matrixBody }),
      expectedStatus: 422,
      detailIncludes: "too long",
      op: "index",
    },
    {
      label: "index-empty-title",
      send: indexSender({ ...common, postId: matrixPost, idempotencyKey: idempotencyKey(suffix, "matrix-3"), title: "", body: matrixBody }),
      expectedStatus: 422,
      op: "index",
    },
    {
      label: "index-oversized-tag",
      send: indexSender({ ...common, postId: matrixPost, idempotencyKey: idempotencyKey(suffix, "matrix-4"), title: "Guarded", body: matrixBody, tags: [oversizedTag()] }),
      expectedStatus: 422,
      op: "index",
    },
    {
      label: "search-empty-query",
      send: searchSender({ ...common, query: "" }),
      expectedStatus: 422,
      op: "search",
    },
    {
      label: "search-limit-zero",
      send: searchSender({ ...common, query: "anything", limit: 0 }),
      expectedStatus: 422,
      op: "search",
    },
    {
      label: "search-limit-over-max",
      send: searchSender({ ...common, query: "anything", limit: 101 }),
      expectedStatus: 422,
      op: "search",
    },
    {
      label: "summary-empty-text",
      send: summarySender({ ...common, text: "" }),
      expectedStatus: 422,
      op: "summary",
    },
    {
      label: "summary-html-only-text",
      send: summarySender({ ...common, text: "<p><br></p>" }),
      expectedStatus: 422,
      detailIncludes: "no readable content",
      op: "summary",
    },
    {
      label: "tags-empty-body",
      send: tagsSender({ ...common, title: "Guarded", body: "" }),
      expectedStatus: 422,
      op: "tags",
    },
    {
      label: "tags-html-only-body",
      send: tagsSender({ ...common, title: "Guarded", body: "<p></p>" }),
      expectedStatus: 422,
      detailIncludes: "no readable content",
      op: "tags",
    },
    {
      label: "generate-empty-prompt",
      send: generateSender({ ...common, prompt: "" }),
      expectedStatus: 422,
      op: "generate",
    },
    {
      label: "chat-empty-query",
      send: chatSender({ ...common, query: "" }),
      expectedStatus: 422,
      op: "chat",
    },
    {
      label: "interaction-unknown-post",
      send: interactionSender({
        ...common,
        userId: user,
        postId: postId(suffix, "ghost"),
        kind: "view",
        idempotencyKey: idempotencyKey(suffix, "ghost-view"),
      }),
      expectedStatus: 409,
      detailIncludes: "post not indexed yet",
      op: "interaction",
    },
    {
      label: "interaction-bad-kind",
      send: interactionSender({
        ...common,
        userId: user,
        postId: postA,
        kind: "poke",
        idempotencyKey: idempotencyKey(suffix, "poke"),
      }),
      expectedStatus: 422,
      op: "interaction",
    },
    {
      label: "interaction-missing-idempotency-key",
      send: interactionSender({
        ...common,
        userId: user,
        postId: postA,
        kind: "view",
        idempotencyKey: undefined,
      }),
      expectedStatus: 422,
      detailIncludes: "Idempotency-Key",
      op: "interaction",
    },
    {
      label: "feed-limit-zero",
      send: feedSender({ ...common, userId: user, limit: 0 }),
      expectedStatus: 422,
      op: "feed",
    },
    {
      label: "delete-missing-idempotency-key",
      send: deleteSender({ ...common, postId: postB, idempotencyKey: undefined }),
      expectedStatus: 422,
      detailIncludes: "Idempotency-Key",
      op: "delete",
    },
    {
      label: "post-cleanup-zero-batch",
      send: cleanupSender("/ai/post-index-events/cleanup")({ ...common, batchLimit: 0, retentionDays: 30 }),
      expectedStatus: 422,
      op: "postcleanup",
    },
    {
      label: "interaction-cleanup-retention-over-max",
      send: cleanupSender("/ai/interaction-events/cleanup")({ ...common, batchLimit: 1, retentionDays: 366 }),
      expectedStatus: 422,
      op: "interactioncleanup",
    },
  ];

  for (const row of matrix) {
    expectRejected(
      expectRejection({
        ...expectCommon,
        send: row.send,
        expectedStatus: row.expectedStatus,
        detailIncludes: row.detailIncludes,
        op: row.op,
      }),
      `Smoke case ${row.label}`,
    );
  }

  expectRejected(
    expectMalformedJson({ ...expectCommon, op: "search" }),
    "Smoke malformed JSON",
  );

  expectRejected(
    expectRejection({
      ...expectCommon,
      send: (t) =>
        get({
          baseUrl: config.baseUrl,
          path: "/ai/nope",
          apiKey: config.apiKey,
          timeout: config.requestTimeout,
          tags: t,
        }),
      expectedStatus: 404,
      op: "search",
    }),
    "Smoke unknown route",
  );
}
