import http from "k6/http";

export function apiHeaders({ apiKey, idempotencyKey }) {
  const headers = { "Content-Type": "application/json" };
  if (apiKey !== undefined && apiKey !== null) {
    headers["x-api-key"] = apiKey;
  }
  if (idempotencyKey !== undefined && idempotencyKey !== null) {
    headers["Idempotency-Key"] = idempotencyKey;
  }
  return headers;
}

export function apiUrl(baseUrl, path) {
  return `${baseUrl}/api/v1${path}`;
}

export function get({ baseUrl, path, apiKey, idempotencyKey, timeout, tags }) {
  return http.get(apiUrl(baseUrl, path), {
    headers: apiHeaders({ apiKey, idempotencyKey }),
    timeout,
    tags,
  });
}

export function post({ baseUrl, path, body, apiKey, idempotencyKey, timeout, tags }) {
  return http.post(apiUrl(baseUrl, path), JSON.stringify(body || {}), {
    headers: apiHeaders({ apiKey, idempotencyKey }),
    timeout,
    tags,
  });
}

export function put({ baseUrl, path, body, apiKey, idempotencyKey, timeout, tags }) {
  return http.put(apiUrl(baseUrl, path), JSON.stringify(body || {}), {
    headers: apiHeaders({ apiKey, idempotencyKey }),
    timeout,
    tags,
  });
}

export function del({ baseUrl, path, apiKey, idempotencyKey, timeout, tags }) {
  return http.del(apiUrl(baseUrl, path), null, {
    headers: apiHeaders({ apiKey, idempotencyKey }),
    timeout,
    tags,
  });
}

export function postRaw({ url, body, apiKey, timeout, tags }) {
  return http.post(url, body, { headers: apiHeaders({ apiKey }), timeout, tags });
}

export function healthCheck({ baseUrl, timeout, tags }) {
  return http.get(`${baseUrl}/api/v1/health`, { timeout, tags });
}

export function readinessCheck({ baseUrl, timeout, tags }) {
  return http.get(`${baseUrl}/api/v1/ready`, { timeout, tags });
}
