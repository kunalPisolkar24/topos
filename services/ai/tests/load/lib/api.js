import { check } from "k6";

import {
  del,
  get,
  healthCheck,
  post,
  postRaw,
  put,
  readinessCheck,
} from "./transports/http.js";

export function bodyObject(res) {
  try {
    const value = res.json();
    return value && typeof value === "object" ? value : {};
  } catch (_e) {
    return {};
  }
}

export function detailOf(res) {
  const detail = bodyObject(res).detail;
  return typeof detail === "string" ? detail : "";
}

function numberField(obj, field) {
  const value = obj[field];
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function stringField(obj, field) {
  const value = obj[field];
  return typeof value === "string" ? value : "";
}

function arrayField(obj, field) {
  const value = obj[field];
  return Array.isArray(value) ? value : null;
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
    metrics.failures.add(1, { ...tags, status: String(res.status), detail: detailOf(res) });
  }
  if (metrics.timeouts && (res.status === 0 || duration >= timeoutMs)) {
    metrics.timeouts.add(1, tags);
  }
}

function recordExpectation(metrics, res, passed, tags) {
  metrics.successRate.add(passed ? 1 : 0, tags);
  if (!passed) {
    metrics.failures.add(1, { ...tags, status: String(res.status), detail: detailOf(res) });
  }
}

function callREST({ send, timeoutMs, metrics, scenario, op, checks }) {
  const tags = { scenario, op };
  const startedAt = Date.now();
  const res = send(tags);
  const duration = Date.now() - startedAt;
  const passed = check(res, checks, tags);
  recordHappy(metrics, op, res, passed, duration, timeoutMs, tags);
  return { res, passed, duration, status: res.status, detail: detailOf(res) };
}

export function expectRejection({ send, expectedStatus, detailIncludes, metrics, scenario, op }) {
  const tags = { scenario, op };
  const res = send(tags);
  const checks = {
    "rejected with the expected status": (r) => r.status === expectedStatus,
  };
  if (detailIncludes) {
    checks["rejected with the expected detail"] = (r) => detailOf(r).includes(detailIncludes);
  }
  const passed = check(res, checks, tags);
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, detail: detailOf(res) };
}

export function indexPost({ baseUrl, apiKey, postId, idempotencyKey, title, body, summary, tags, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (t) =>
      put({
        baseUrl,
        path: `/ai/posts/${postId}`,
        body: { title, body, summary: summary || "", tags: tags || [] },
        apiKey,
        idempotencyKey,
        timeout,
        tags: t,
      }),
    timeoutMs,
    metrics,
    scenario,
    op: "index",
    checks: {
      "status is 200": (r) => r.status === 200,
    },
  });
  return result;
}

export function deletePost({ baseUrl, apiKey, postId, idempotencyKey, timeout, timeoutMs, metrics, scenario }) {
  return callREST({
    send: (t) =>
      del({ baseUrl, path: `/ai/posts/${postId}`, apiKey, idempotencyKey, timeout, tags: t }),
    timeoutMs,
    metrics,
    scenario,
    op: "delete",
    checks: {
      "status is 204": (r) => r.status === 204,
    },
  });
}

export function searchPosts({ baseUrl, apiKey, query, offset, limit, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (t) =>
      post({
        baseUrl,
        path: "/ai/search",
        body: { query, offset: offset ?? 0, limit: limit ?? 10 },
        apiKey,
        timeout,
        tags: t,
      }),
    timeoutMs,
    metrics,
    scenario,
    op: "search",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries post ids": (r) => arrayField(bodyObject(r), "post_ids") !== null,
      "carries a total": (r) => numberField(bodyObject(r), "total") !== null,
    },
  });
  result.postIds = result.passed ? bodyObject(result.res).post_ids || [] : [];
  return result;
}

export function relatedPosts({ baseUrl, apiKey, postId, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (t) =>
      get({ baseUrl, path: `/ai/posts/${postId}/related`, apiKey, timeout, tags: t }),
    timeoutMs,
    metrics,
    scenario,
    op: "related",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries post ids": (r) => arrayField(bodyObject(r), "post_ids") !== null,
      "carries a total": (r) => numberField(bodyObject(r), "total") !== null,
    },
  });
  result.postIds = result.passed ? bodyObject(result.res).post_ids || [] : [];
  return result;
}

export function generateSummary({ baseUrl, apiKey, text, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (t) =>
      post({ baseUrl, path: "/ai/summary", body: { text }, apiKey, timeout, tags: t }),
    timeoutMs,
    metrics,
    scenario,
    op: "summary",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a summary": (r) => stringField(bodyObject(r), "summary").trim() !== "",
    },
  });
  result.summary = result.passed ? stringField(bodyObject(result.res), "summary") : "";
  return result;
}

export function generateTags({ baseUrl, apiKey, title, body, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (t) =>
      post({ baseUrl, path: "/ai/tags", body: { title, body }, apiKey, timeout, tags: t }),
    timeoutMs,
    metrics,
    scenario,
    op: "tags",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries tags": (r) => {
        const tags = arrayField(bodyObject(r), "tags");
        return tags !== null && tags.length > 0 && tags.every((tag) => typeof tag === "string" && tag !== "");
      },
    },
  });
  result.tags = result.passed ? bodyObject(result.res).tags || [] : [];
  return result;
}

export function generatePost({ baseUrl, apiKey, prompt, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (t) =>
      post({ baseUrl, path: "/ai/posts/generate", body: { prompt }, apiKey, timeout, tags: t }),
    timeoutMs,
    metrics,
    scenario,
    op: "generate",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries a title": (r) => stringField(bodyObject(r), "title").trim() !== "",
      "carries a body": (r) => stringField(bodyObject(r), "body").trim() !== "",
      "carries a summary": (r) => stringField(bodyObject(r), "summary").trim() !== "",
      "carries tags": (r) => {
        const tags = arrayField(bodyObject(r), "tags");
        return tags !== null && tags.length > 0;
      },
    },
  });
  return result;
}

export function chatAnswer({ baseUrl, apiKey, query, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (t) =>
      post({ baseUrl, path: "/ai/chat", body: { query, history: [] }, apiKey, timeout, tags: t }),
    timeoutMs,
    metrics,
    scenario,
    op: "chat",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries content": (r) => stringField(bodyObject(r), "content").trim() !== "",
      "carries citations": (r) => arrayField(bodyObject(r), "cited_post_ids") !== null,
    },
  });
  result.content = result.passed ? stringField(bodyObject(result.res), "content") : "";
  result.citedPostIds = result.passed ? bodyObject(result.res).cited_post_ids || [] : [];
  return result;
}

export function chatStream({ baseUrl, apiKey, query, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (t) =>
      post({ baseUrl, path: "/ai/chat/stream", body: { query, history: [] }, apiKey, timeout, tags: t }),
    timeoutMs,
    metrics,
    scenario,
    op: "chatstream",
    checks: {
      "status is 200": (r) => r.status === 200,
      "streams data frames": (r) => typeof r.body === "string" && r.body.includes("data:"),
      "ends with a done frame": (r) => typeof r.body === "string" && r.body.includes('"done":true'),
    },
  });
  return result;
}

export function recordInteraction({ baseUrl, apiKey, userId, postId, kind, idempotencyKey, timeout, timeoutMs, metrics, scenario }) {
  return callREST({
    send: (t) =>
      post({
        baseUrl,
        path: `/ai/users/${userId}/interactions`,
        body: { post_id: postId, kind },
        apiKey,
        idempotencyKey,
        timeout,
        tags: t,
      }),
    timeoutMs,
    metrics,
    scenario,
    op: "interaction",
    checks: {
      "status is 200": (r) => r.status === 200,
    },
  });
}

export function recommendFeed({ baseUrl, apiKey, userId, limit, timeout, timeoutMs, metrics, scenario }) {
  const result = callREST({
    send: (t) =>
      get({
        baseUrl,
        path: `/ai/users/${userId}/feed?limit=${limit || 10}`,
        apiKey,
        timeout,
        tags: t,
      }),
    timeoutMs,
    metrics,
    scenario,
    op: "feed",
    checks: {
      "status is 200": (r) => r.status === 200,
      "carries post ids": (r) => arrayField(bodyObject(r), "post_ids") !== null,
      "carries reasons": (r) => {
        const reasons = bodyObject(r).reasons;
        return reasons !== null && typeof reasons === "object" && !Array.isArray(reasons);
      },
      "carries a total": (r) => numberField(bodyObject(r), "total") !== null,
    },
  });
  result.postIds = result.passed ? bodyObject(result.res).post_ids || [] : [];
  return result;
}

function cleanup(path, op) {
  return ({ baseUrl, apiKey, batchLimit, retentionDays, timeout, timeoutMs, metrics, scenario }) => {
    const result = callREST({
      send: (t) =>
        post({
          baseUrl,
          path,
          body: { batch_limit: batchLimit, retention_days: retentionDays },
          apiKey,
          timeout,
          tags: t,
        }),
      timeoutMs,
      metrics,
      scenario,
      op,
      checks: {
        "status is 200": (r) => r.status === 200,
        "carries a deleted count": (r) => numberField(bodyObject(r), "deleted") !== null,
      },
    });
    result.deleted = result.passed ? numberField(bodyObject(result.res), "deleted") : null;
    return result;
  };
}

export const cleanupPostIndexEvents = cleanup("/ai/post-index-events/cleanup", "postcleanup");
export const cleanupInteractionEvents = cleanup("/ai/interaction-events/cleanup", "interactioncleanup");

export function summarySender({ baseUrl, apiKey, text, timeout }) {
  return (tags) => post({ baseUrl, path: "/ai/summary", body: { text }, apiKey, timeout, tags });
}

export function tagsSender({ baseUrl, apiKey, title, body, timeout }) {
  return (tags) => post({ baseUrl, path: "/ai/tags", body: { title, body }, apiKey, timeout, tags });
}

export function generateSender({ baseUrl, apiKey, prompt, timeout }) {
  return (tags) => post({ baseUrl, path: "/ai/posts/generate", body: { prompt }, apiKey, timeout, tags });
}

export function searchSender({ baseUrl, apiKey, query, offset, limit, timeout }) {
  return (tags) =>
    post({ baseUrl, path: "/ai/search", body: { query, offset: offset ?? 0, limit: limit ?? 10 }, apiKey, timeout, tags });
}

export function chatSender({ baseUrl, apiKey, query, timeout }) {
  return (tags) => post({ baseUrl, path: "/ai/chat", body: { query, history: [] }, apiKey, timeout, tags });
}

export function indexSender({ baseUrl, apiKey, postId, idempotencyKey, title, body, tags, timeout }) {
  return (t) =>
    put({
      baseUrl,
      path: `/ai/posts/${postId}`,
      body: { title, body, summary: "", tags: tags || [], created_at: null },
      apiKey,
      idempotencyKey,
      timeout,
      tags: t,
    });
}

export function deleteSender({ baseUrl, apiKey, postId, idempotencyKey, timeout }) {
  return (t) => del({ baseUrl, path: `/ai/posts/${postId}`, apiKey, idempotencyKey, timeout, tags: t });
}

export function interactionSender({ baseUrl, apiKey, userId, postId, kind, idempotencyKey, timeout }) {
  return (t) =>
    post({
      baseUrl,
      path: `/ai/users/${userId}/interactions`,
      body: { post_id: postId, kind },
      apiKey,
      idempotencyKey,
      timeout,
      tags: t,
    });
}

export function feedSender({ baseUrl, apiKey, userId, limit, timeout }) {
  return (t) => get({ baseUrl, path: `/ai/users/${userId}/feed?limit=${limit}`, apiKey, timeout, tags: t });
}

export function cleanupSender(path) {
  return ({ baseUrl, apiKey, batchLimit, retentionDays, timeout }) =>
    (t) =>
      post({
        baseUrl,
        path,
        body: { batch_limit: batchLimit, retention_days: retentionDays },
        apiKey,
        timeout,
        tags: t,
      });
}

export function expectMalformedJson({ baseUrl, apiKey, timeout, metrics, scenario, op }) {
  const result = expectRejection({
    send: (t) => postRaw({ url: `${baseUrl}/api/v1/ai/search`, body: "{not-json", apiKey, timeout, tags: t }),
    expectedStatus: 422,
    metrics,
    scenario,
    op,
  });
  return result;
}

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
