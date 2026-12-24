import http from "k6/http";

export function apiHeaders({ apiKey, ownerId }) {
  const headers = { "Content-Type": "application/json" };
  if (apiKey !== undefined && apiKey !== null) {
    headers["x-api-key"] = apiKey;
  }
  if (ownerId !== undefined && ownerId !== null) {
    headers["x-user-id"] = ownerId;
  }
  return headers;
}

export function graphqlUrl(baseUrl) {
  return `${baseUrl}/graphql`;
}

export function graphql({ baseUrl, query, variables, apiKey, ownerId, timeout, tags }) {
  return http.post(
    graphqlUrl(baseUrl),
    JSON.stringify({ query, variables: variables || {} }),
    { headers: apiHeaders({ apiKey, ownerId }), timeout, tags },
  );
}

export function healthCheck({ baseUrl, timeout, tags }) {
  return http.get(`${baseUrl}/api/v1/health`, { timeout, tags });
}

export function readinessCheck({ baseUrl, timeout, tags }) {
  return http.get(`${baseUrl}/api/v1/ready`, { timeout, tags });
}
