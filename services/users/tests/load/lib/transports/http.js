import http from "k6/http";

export function procedureUrl(baseUrl, service, method) {
  return `${baseUrl}/${service}/${method}`;
}

export function connectHeaders({ apiKey, sessionId, contentType }) {
  const headers = {
    "Content-Type": contentType || "application/json",
    "Connect-Protocol-Version": "1",
  };
  if (apiKey !== undefined && apiKey !== null) {
    headers["x-api-key"] = apiKey;
  }
  if (sessionId !== undefined && sessionId !== null) {
    headers["X-Session-Id"] = sessionId;
  }
  return headers;
}

export function request({ baseUrl, service, method, body, apiKey, sessionId, timeout, tags }) {
  return http.post(procedureUrl(baseUrl, service, method), JSON.stringify(body || {}), {
    headers: connectHeaders({ apiKey, sessionId }),
    timeout,
    tags,
  });
}

export function postRaw({ url, body, apiKey, sessionId, contentType, timeout, tags }) {
  return http.post(url, body, {
    headers: connectHeaders({ apiKey, sessionId, contentType }),
    timeout,
    tags,
  });
}

export function healthCheck({ baseUrl, timeout, tags }) {
  return http.get(`${baseUrl}/api/v1/health`, { timeout, tags });
}

export function readinessCheck({ baseUrl, timeout, tags }) {
  return http.get(`${baseUrl}/api/v1/ready`, { timeout, tags });
}
