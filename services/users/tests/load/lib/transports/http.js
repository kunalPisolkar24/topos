import http from "k6/http";

export function apiHeaders({ apiKey, sessionId }) {
  const headers = { "Content-Type": "application/json" };
  if (apiKey !== undefined && apiKey !== null) {
    headers["x-api-key"] = apiKey;
  }
  if (sessionId !== undefined && sessionId !== null) {
    headers["X-Session-Id"] = sessionId;
  }
  return headers;
}

export function graphqlUrl(baseUrl) {
  return `${baseUrl}/graphql`;
}

export function graphql({ baseUrl, query, variables, apiKey, sessionId, timeout, tags }) {
  return http.post(
    graphqlUrl(baseUrl),
    JSON.stringify({ query, variables: variables || {} }),
    { headers: apiHeaders({ apiKey, sessionId }), timeout, tags },
  );
}

export function getMe({ baseUrl, apiKey, sessionId, timeout, tags }) {
  return http.get(`${baseUrl}/api/v1/me`, {
    headers: apiHeaders({ apiKey, sessionId }),
    timeout,
    tags,
  });
}

export function cleanup({ baseUrl, batchLimit, apiKey, timeout, tags }) {
  return http.post(
    `${baseUrl}/api/v1/sessions/cleanup`,
    JSON.stringify({ batch_limit: batchLimit }),
    { headers: apiHeaders({ apiKey }), timeout, tags },
  );
}

export function postRaw({ url, body, apiKey, sessionId, contentType, timeout, tags }) {
  const headers = apiHeaders({ apiKey, sessionId });
  if (contentType) {
    headers["Content-Type"] = contentType;
  }
  return http.post(url, body, { headers, timeout, tags });
}

export function healthCheck({ baseUrl, timeout, tags }) {
  return http.get(`${baseUrl}/api/v1/health`, { timeout, tags });
}

export function readinessCheck({ baseUrl, timeout, tags }) {
  return http.get(`${baseUrl}/api/v1/ready`, { timeout, tags });
}
