import { check } from "k6";

import { graphql, healthCheck, readinessCheck } from "./transports/http.js";

export function bodyObject(res) {
  try {
    const value = res.json();
    return value && typeof value === "object" ? value : {};
  } catch (_e) {
    return {};
  }
}

function gqlErrors(res) {
  const errors = bodyObject(res).errors;
  return Array.isArray(errors) ? errors : [];
}

function hasGraphQLErrors(res) {
  return gqlErrors(res).length > 0;
}

// Wire code, lowercased: GraphQL extensions.code on field errors, the
// REST body's code field otherwise (the API-key gate answers off-envelope).
export function errorCode(res) {
  const errors = gqlErrors(res);
  if (errors.length > 0) {
    const code = errors[0].extensions && errors[0].extensions.code;
    return typeof code === "string" ? code.toLowerCase() : "";
  }
  if (res.status === 200) {
    return "ok";
  }
  const code = bodyObject(res).code;
  return typeof code === "string" ? code.toLowerCase() : "";
}

export function dataField(res, field) {
  const data = bodyObject(res).data;
  if (!data || typeof data !== "object") {
    return {};
  }
  const value = data[field];
  return value && typeof value === "object" && !Array.isArray(value) ? value : {};
}

function fieldValue(res, field) {
  const data = bodyObject(res).data;
  return data && typeof data === "object" ? data[field] : undefined;
}

function stringField(obj, field) {
  const value = obj[field];
  return typeof value === "string" ? value : "";
}

function isRateLimited(res) {
  return res.status === 429 || errorCode(res) === "rate_limited";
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
    metrics.failures.add(1, { ...tags, status: String(res.status), code: errorCode(res) });
  }
  if (metrics.timeouts && (res.status === 0 || duration >= timeoutMs)) {
    metrics.timeouts.add(1, tags);
  }
  if (metrics.rateLimited && isRateLimited(res)) {
    metrics.rateLimited.add(1, tags);
  }
}

function recordExpectation(metrics, res, passed, tags) {
  metrics.successRate.add(passed ? 1 : 0, tags);
  if (!passed) {
    metrics.failures.add(1, { ...tags, status: String(res.status), code: errorCode(res) });
  }
}

// One GraphQL operation on the happy path.
function call({ baseUrl, query, variables, apiKey, ownerId, timeout, timeoutMs, metrics, scenario, op, checks }) {
  const tags = { scenario, op };
  const startedAt = Date.now();
  const res = graphql({ baseUrl, query, variables, apiKey, ownerId, timeout, tags });
  const duration = Date.now() - startedAt;
  const passed = check(res, checks, tags);
  recordHappy(metrics, op, res, passed, duration, timeoutMs, tags);
  return { res, passed, duration, status: res.status, code: errorCode(res) };
}

// A GraphQL field error is the expected answer: HTTP 200, errors[0]
// carries the wire code.
export function expectGraphQLRejection({ baseUrl, apiKey, ownerId, query, variables, expectedCode, timeout, metrics, scenario, op }) {
  const tags = { scenario, op };
  const res = graphql({ baseUrl, query, variables, apiKey, ownerId, timeout, tags });
  const passed = check(
    res,
    {
      "rejected with the expected code": (r) => errorCode(r) === expectedCode,
    },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res) };
}

// A gate rejection (the API-key middleware) carries a real HTTP status
// plus the body's code.
export function expectGateRejection({ baseUrl, apiKey, ownerId, query, variables, expectedStatus, expectedCode, timeout, metrics, scenario, op }) {
  const tags = { scenario, op };
  const res = graphql({ baseUrl, query, variables, apiKey, ownerId, timeout, tags });
  const passed = check(
    res,
    {
      "rejected with the expected status": (r) => r.status === expectedStatus,
      "rejected with the expected code": (r) => errorCode(r) === expectedCode,
    },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  return { res, passed, status: res.status, code: errorCode(res) };
}

const CREATE_CHAT = `mutation CreateChat($initialMessage: String!) { createChat(initialMessage: $initialMessage) { id title } }`;
const SAVE_USER_MESSAGE = `mutation SaveUserMessage($input: SaveUserMessageInput!) { saveUserMessage(input: $input) { id } }`;
const GET_CHAT = `query GetChat($id: ID!) { chat(id: $id) { id title messages { id } nextCursor } }`;
const GET_CHAT_HISTORY = `query GetChatHistory($chatId: ID!, $cursor: String, $limit: Int) { chatHistory(chatId: $chatId, cursor: $cursor, limit: $limit) { messages { id } nextCursor } }`;
const LIST_CHATS = `query ListChats($cursor: String, $limit: Int) { chats(cursor: $cursor, limit: $limit) { chats { id } nextCursor } }`;
const RENAME_CHAT = `mutation RenameChat($id: ID!, $title: String!) { renameChat(id: $id, title: $title) { id title } }`;
const DELETE_CHAT = `mutation DeleteChat($id: ID!) { deleteChat(id: $id) }`;

const happyChecks = (extra) => ({
  "status is 200": (r) => r.status === 200,
  "no graphql errors": (r) => !hasGraphQLErrors(r),
  ...extra,
});

export function createChat({ baseUrl, apiKey, ownerId, content, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    query: CREATE_CHAT,
    variables: { initialMessage: content },
    apiKey,
    ownerId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "create",
    checks: happyChecks({
      "carries a chat id": (r) => stringField(dataField(r, "createChat"), "id") !== "",
    }),
  });
  result.chatId = result.passed ? stringField(dataField(result.res, "createChat"), "id") || null : null;
  return result;
}

export function saveUserMessage({ baseUrl, apiKey, ownerId, chatId, content, timeout, timeoutMs, metrics, scenario }) {
  const result = call({
    baseUrl,
    query: SAVE_USER_MESSAGE,
    variables: { input: { chatId, content } },
    apiKey,
    ownerId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "save",
    checks: happyChecks({
      "carries a message id": (r) => stringField(dataField(r, "saveUserMessage"), "id") !== "",
    }),
  });
  result.messageId = result.passed ? stringField(dataField(result.res, "saveUserMessage"), "id") || null : null;
  return result;
}

export function getChat({ baseUrl, apiKey, ownerId, chatId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    query: GET_CHAT,
    variables: { id: chatId },
    apiKey,
    ownerId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "get",
    checks: happyChecks({
      "carries the chat id": (r) => stringField(dataField(r, "chat"), "id") === chatId,
    }),
  });
}

export function getChatHistory({ baseUrl, apiKey, ownerId, chatId, cursor = null, limit = 50, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    query: GET_CHAT_HISTORY,
    variables: { chatId, cursor, limit },
    apiKey,
    ownerId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "history",
    checks: happyChecks({
      "carries messages": (r) => Array.isArray(dataField(r, "chatHistory").messages),
    }),
  });
}

export function listChats({ baseUrl, apiKey, ownerId, limit = 50, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    query: LIST_CHATS,
    variables: { limit },
    apiKey,
    ownerId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "list",
    checks: happyChecks({
      "carries chats": (r) => Array.isArray(dataField(r, "chats").chats),
    }),
  });
}

export function renameChat({ baseUrl, apiKey, ownerId, chatId, title, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    query: RENAME_CHAT,
    variables: { id: chatId, title },
    apiKey,
    ownerId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "rename",
    checks: happyChecks({
      "carries the new title": (r) => stringField(dataField(r, "renameChat"), "title") === title,
    }),
  });
}

export function deleteChat({ baseUrl, apiKey, ownerId, chatId, timeout, timeoutMs, metrics, scenario }) {
  return call({
    baseUrl,
    query: DELETE_CHAT,
    variables: { id: chatId },
    apiKey,
    ownerId,
    timeout,
    timeoutMs,
    metrics,
    scenario,
    op: "delete",
    checks: happyChecks({
      "deleted": (r) => fieldValue(r, "deleteChat") === true,
    }),
  });
}

// The burst budget row: the create is accepted until the window is spent
// and refused after it, so both answers are expected and the row scores
// on the refusal it is looking for.
export function createUnderBudget({ baseUrl, apiKey, ownerId, content, timeout, metrics, scenario }) {
  const tags = { scenario, op: "create" };
  const res = graphql({
    baseUrl,
    query: CREATE_CHAT,
    variables: { initialMessage: content },
    apiKey,
    ownerId,
    timeout,
    tags,
  });

  const passed = check(
    res,
    { "the create is accepted or refused": (r) => r.status === 200 && (!hasGraphQLErrors(r) || isRateLimited(r)) },
    tags,
  );
  recordExpectation(metrics, res, passed, tags);
  const chatId = stringField(dataField(res, "createChat"), "id");
  return {
    res,
    passed,
    status: res.status,
    code: errorCode(res),
    refused: isRateLimited(res),
    chatId: chatId !== "" ? chatId : null,
  };
}

// --- Probes ------------------------------------------------------------------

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

// Readiness samples backpressure during a run; a 503 is a not-ready tick, not
// a failure.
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

// --- Response shaping for the scenarios ---------------------------------------

function idsOf(list) {
  return Array.isArray(list) ? list.map((item) => item && item.id).filter(Boolean) : [];
}

export function chatIds(res) {
  return idsOf(dataField(res, "chats").chats);
}

export function messageIds(res) {
  const chat = dataField(res, "chat");
  if (Array.isArray(chat.messages)) {
    return idsOf(chat.messages);
  }
  return idsOf(dataField(res, "chatHistory").messages);
}
