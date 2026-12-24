import { fail } from "k6";

import { getRuntimeConfig } from "../lib/config.js";
import { createExpectationMetrics, createRpcMetrics } from "../lib/metrics.js";
import {
  chatIds,
  checkHealth,
  createChat,
  createUnderBudget,
  dataField,
  deleteChat,
  expectGateRejection,
  expectGraphQLRejection,
  getChat,
  getChatHistory,
  listChats,
  messageIds,
  renameChat,
  saveUserMessage,
} from "../lib/graphql.js";
import { chatTitle, messageContent, oversizedContent, ownerId, runSuffix } from "../lib/data.js";

const metrics = createRpcMetrics("chats_smoke");
const expectations = createExpectationMetrics("chats_smoke");

export const options = {
  vus: 1,
  iterations: 1,
  thresholds: {
    // One pass ticks every row below; any unexpected answer ends the run.
    checks: ["rate==1"],
  },
  tags: {
    service: "chats",
    test_type: "smoke",
  },
};

const SCENARIO = "smoke";

// The lifecycle row: create, write, read back, rename, delete, verify gone.
function lifecycle(config, owner) {
  const createdChat = createChat({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    content: messageContent(config.contentBytes),
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!createdChat.passed) {
    fail(`Smoke create failed: status=${createdChat.status} code=${createdChat.code}`);
  }
  const chatId = createdChat.chatId;

  const saved = saveUserMessage({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    chatId,
    content: messageContent(config.contentBytes),
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!saved.passed) {
    fail(`Smoke save failed: status=${saved.status} code=${saved.code}`);
  }

  const fetched = getChat({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    chatId,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!fetched.passed) {
    fail(`Smoke get failed: status=${fetched.status} code=${fetched.code}`);
  }
  if (!messageIds(fetched.res).includes(saved.messageId)) {
    fail("Smoke get did not carry the saved message");
  }

  const history = getChatHistory({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    chatId,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!history.passed) {
    fail(`Smoke history failed: status=${history.status} code=${history.code}`);
  }
  if (!messageIds(history.res).includes(saved.messageId)) {
    fail("Smoke history did not carry the saved message");
  }

  const listed = listChats({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!listed.passed) {
    fail(`Smoke list failed: status=${listed.status} code=${listed.code}`);
  }
  if (!chatIds(listed.res).includes(chatId)) {
    fail("Smoke list did not carry the chat");
  }

  const title = chatTitle();
  const renamed = renameChat({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    chatId,
    title,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!renamed.passed) {
    fail(`Smoke rename failed: status=${renamed.status} code=${renamed.code}`);
  }

  const refetched = getChat({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    chatId,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!refetched.passed) {
    fail(`Smoke get after rename failed: status=${refetched.status} code=${refetched.code}`);
  }
  if (dataField(refetched.res, "chat").title !== title) {
    fail("Smoke rename did not change the chat title");
  }

  const deleted = deleteChat({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    chatId,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!deleted.passed) {
    fail(`Smoke delete failed: status=${deleted.status} code=${deleted.code}`);
  }

  const gone = expectGraphQLRejection({
    baseUrl: config.baseUrl,
    query: `query($id: ID!) { chat(id: $id) { id } }`,
    variables: { id: chatId },
    apiKey: config.apiKey,
    ownerId: owner,
    expectedCode: "not_found",
    timeout: config.requestTimeout,
    metrics: expectations,
    scenario: SCENARIO,
    op: "get",
  });
  if (!gone.passed) {
    fail(`Smoke delete left the chat readable: status=${gone.status} code=${gone.code}`);
  }

  const goneHistory = expectGraphQLRejection({
    baseUrl: config.baseUrl,
    query: `query($chatId: ID!) { chatHistory(chatId: $chatId) { messages { id } } }`,
    variables: { chatId },
    apiKey: config.apiKey,
    ownerId: owner,
    expectedCode: "not_found",
    timeout: config.requestTimeout,
    metrics: expectations,
    scenario: SCENARIO,
    op: "history",
  });
  if (!goneHistory.passed) {
    fail(`Smoke delete left the history readable: status=${goneHistory.status} code=${goneHistory.code}`);
  }

  const relisted = listChats({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!relisted.passed) {
    fail(`Smoke list after delete failed: status=${relisted.status} code=${relisted.code}`);
  }
  if (chatIds(relisted.res).includes(chatId)) {
    fail("Smoke delete left the chat listed");
  }
}

// The contract matrix: one row per guard, each on its own owner where the
// guard needs one.
function contractMatrix(config, owner, foreignOwner) {
  const matrixChat = createChat({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    content: messageContent(config.contentBytes),
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!matrixChat.passed) {
    fail(`Smoke matrix setup failed: status=${matrixChat.status} code=${matrixChat.code}`);
  }
  const chatId = matrixChat.chatId;

  const CREATE = `mutation($initialMessage: String!) { createChat(initialMessage: $initialMessage) { id } }`;
  const SAVE_USER = `mutation($input: SaveUserMessageInput!) { saveUserMessage(input: $input) { id } }`;
  const SAVE_ASSISTANT = `mutation($input: SaveAssistantMessageInput!) { saveAssistantMessage(input: $input) { id } }`;
  const GET_CHAT = `query($id: ID!) { chat(id: $id) { id } }`;
  const HISTORY = `query($chatId: ID!, $cursor: String) { chatHistory(chatId: $chatId, cursor: $cursor) { messages { id } } }`;

  // Gate rows are refused by the API-key middleware before GraphQL (real
  // HTTP status); field rows answer HTTP 200 with the wire code.
  const rows = [
    {
      case: "missing-api-key",
      gate: true,
      query: CREATE,
      variables: { initialMessage: "guarded" },
      apiKey: undefined,
      ownerId: owner,
      expectedStatus: 401,
      expectedCode: "unauthenticated",
      op: "create",
    },
    {
      case: "wrong-api-key",
      gate: true,
      query: CREATE,
      variables: { initialMessage: "guarded" },
      apiKey: "wrong-key-0123456789abcd",
      ownerId: owner,
      expectedStatus: 401,
      expectedCode: "unauthenticated",
      op: "create",
    },
    {
      case: "missing-user-id",
      query: CREATE,
      variables: { initialMessage: "guarded" },
      apiKey: config.apiKey,
      ownerId: undefined,
      expectedCode: "unauthenticated",
      op: "create",
    },
    {
      case: "empty-content",
      query: CREATE,
      variables: { initialMessage: "" },
      apiKey: config.apiKey,
      ownerId: owner,
      expectedCode: "invalid_argument",
      op: "create",
    },
    {
      case: "oversized-content",
      query: SAVE_USER,
      variables: { input: { chatId, content: oversizedContent() } },
      apiKey: config.apiKey,
      ownerId: owner,
      expectedCode: "invalid_argument",
      op: "save",
    },
    {
      case: "unknown-chat",
      query: GET_CHAT,
      variables: { id: "chat_that_does_not_exist" },
      apiKey: config.apiKey,
      ownerId: owner,
      expectedCode: "not_found",
      op: "get",
    },
    {
      case: "foreign-owner",
      query: GET_CHAT,
      variables: { id: chatId },
      apiKey: config.apiKey,
      ownerId: foreignOwner,
      expectedCode: "not_found",
      op: "get",
    },
    {
      case: "invalid-cursor",
      query: HISTORY,
      variables: { chatId, cursor: "not-a-cursor" },
      apiKey: config.apiKey,
      ownerId: owner,
      expectedCode: "invalid_argument",
      op: "history",
    },
    {
      case: "assistant-without-content",
      query: SAVE_ASSISTANT,
      variables: { input: { chatId, content: "" } },
      apiKey: config.apiKey,
      ownerId: owner,
      expectedCode: "invalid_argument",
      op: "save",
    },
  ];

  for (const row of rows) {
    const base = {
      baseUrl: config.baseUrl,
      query: row.query,
      variables: row.variables,
      apiKey: row.apiKey,
      ownerId: row.ownerId,
      expectedCode: row.expectedCode,
      timeout: config.requestTimeout,
      metrics: expectations,
      scenario: SCENARIO,
      op: row.op,
    };
    const result = row.gate
      ? expectGateRejection({ ...base, expectedStatus: row.expectedStatus })
      : expectGraphQLRejection(base);
    if (!result.passed) {
      fail(`Smoke case ${row.case} answered status=${result.status} code=${result.code}`);
    }
  }

  const deleted = deleteChat({
    baseUrl: config.baseUrl,
    apiKey: config.apiKey,
    ownerId: owner,
    chatId: chatId,
    timeout: config.requestTimeout,
    timeoutMs: config.requestTimeoutMs,
    metrics,
    scenario: SCENARIO,
  });
  if (!deleted.passed) {
    fail(`Smoke matrix cleanup failed: status=${deleted.status} code=${deleted.code}`);
  }
}

// The burst budget row: the create scope refuses once its window is spent.
function burstBudget(config, owner, accepted) {
  const limit = config.createLimit;
  for (let attempt = 0; attempt < limit * 3; attempt += 1) {
    const result = createUnderBudget({
      baseUrl: config.baseUrl,
      apiKey: config.apiKey,
      ownerId: owner,
      content: messageContent(64),
      timeout: config.requestTimeout,
      metrics: expectations,
      scenario: SCENARIO,
    });
    if (result.refused) {
      return true;
    }
    if (result.chatId) {
      accepted.push(result.chatId);
    }
  }
  return false;
}

// The functional gate: a healthy deployment, one full lifecycle, the
// rejection matrix, and the burst budget — every request of this single pass
// is asserted, so any surprise fails the run.
export default function () {
  const config = getRuntimeConfig();
  const suffix = runSuffix();
  const budgetOwner = ownerId(`smoke_budget_${suffix}`);
  const accepted = [];

  if (!checkHealth({ baseUrl: config.baseUrl, timeout: config.requestTimeout, scenario: SCENARIO })) {
    fail("Smoke health check failed");
  }

  lifecycle(config, ownerId(`smoke_owner_${suffix}`));
  contractMatrix(config, ownerId(`smoke_matrix_${suffix}`), ownerId(`smoke_foreign_${suffix}`));
  const refused = burstBudget(config, budgetOwner, accepted);

  // The budget row's accepted creates leave the datastore clean.
  for (const chatId of accepted) {
    deleteChat({
      baseUrl: config.baseUrl,
      apiKey: config.apiKey,
      ownerId: budgetOwner,
      chatId,
      timeout: config.requestTimeout,
      timeoutMs: config.requestTimeoutMs,
      metrics,
      scenario: SCENARIO,
    });
  }

  if (!refused) {
    fail("Smoke burst budget was never refused");
  }
}
