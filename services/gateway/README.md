# Gateway

Apollo Router (stock binary, no source code) composing the `users` and
`content` GraphQL subgraphs into one endpoint at `:4000/graphql`. The
supergraph is composed at image build time from
`services/users/graph/schema.graphqls` and
`services/content/graph/schema.graphqls`; the previous gateway under
[`slop/`](slop/) is kept only as a stale reference.

## Run

```sh
cp infra/environments/.env.example infra/environments/.env
docker compose -f infra/compose/compose.yml up -d --build
curl -s http://localhost:4000/graphql -H 'content-type: application/json' -d '{"query":"{ __typename }"}'
```

The build context is this directory; the two subgraph schemas arrive as
named build contexts (wired by the compose file). A manual
`docker build` needs them explicitly:

```sh
docker build --build-context users=services/users --build-context content=services/content -f services/gateway/Dockerfile services/gateway
```

The subgraphs are reached at `host.docker.internal:8090` (users) and
`host.docker.internal:8091` (content), so run those stacks first and publish
their ports, as their own compose files do. Port `8088` serves `/health` and
`/metrics` inside the container network only.

## Header routing

Identity is split per subgraph; the router forwards nothing by default.

| Subgraph | Propagated from client | Injected by router |
| --- | --- | --- |
| users | `X-Session-Id` | `x-api-key` from `USERS_API_KEY` |
| content | `X-User-Id` | `x-api-key` from `CONTENT_API_KEY` |

Users validates the session itself. Content never verifies sessions: it
trusts `X-User-Id` asserted by its caller, behind the injected api key.

## Trust boundary

The router cannot verify that `X-User-Id` was asserted honestly, so the
gateway must only be reachable from the web service, which validates the
session against users' `GET /api/v1/me` and asserts the user id. A client
that can reach `:4000` directly can impersonate any user to content.

## Observability

Metrics and traces push over OTLP/gRPC directly to New Relic
(`NEW_RELIC_OTLP_ENDPOINT`, `NEW_RELIC_LICENSE_KEY`), like the other
services — no collector in between. Both exporters default to enabled;
the local compose stack disables them. The endpoint variable is
New Relic–named because the Router refuses to boot when the standard
`OTEL_EXPORTER_OTLP_ENDPOINT` environment variable is set.

## Configuration

| Setting | Value | Where |
| --- | --- | --- |
| Router image | `ghcr.io/apollographql/router:v2.19.2` | `Dockerfile` |
| Federation version | `=2.10.3` (exact) | `supergraph.yaml` |
| Rover | `v1.1.0` (pinned installer) | `Dockerfile` |
| GraphQL listen | `0.0.0.0:4000/graphql` | `router.yaml` |
| Health/metrics | `0.0.0.0:8088` | `router.yaml` |
| Subgraph keys | `USERS_API_KEY`, `CONTENT_API_KEY` | `infra/environments/.env` |
| New Relic OTLP | `NEW_RELIC_OTLP_ENDPOINT`, `NEW_RELIC_LICENSE_KEY` | `router.yaml`, `infra/environments/.env` |
