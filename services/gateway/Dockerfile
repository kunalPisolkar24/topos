FROM debian:bookworm-slim AS composer

RUN apt-get update && apt-get install -y curl ca-certificates

RUN curl -sSL https://rover.apollo.dev/nix/latest | VERSION=v1.1.0 sh
ENV PATH="/root/.rover/bin:${PATH}"
ENV APOLLO_ELV2_LICENSE=accept
ENV APOLLO_TELEMETRY_DISABLED=true
ENV APOLLO_ROVER_ALLOW_AUTOMATIC_DOWNLOAD=true

WORKDIR /app

COPY --from=users graph/schema.graphqls ./subgraphs/users.graphql
COPY --from=content graph/schema.graphqls ./subgraphs/content.graphql
COPY ./supergraph.yaml ./supergraph.yaml

RUN rover supergraph compose --config ./supergraph.yaml > supergraph.graphql

FROM ghcr.io/apollographql/router:v2.19.2

COPY ./router.yaml /dist/config/router.yaml
COPY --from=composer /app/supergraph.graphql /dist/schema/supergraph.graphql

ENV APOLLO_ROUTER_CONFIG_PATH="/dist/config/router.yaml"
ENV APOLLO_ROUTER_SUPERGRAPH_PATH="/dist/schema/supergraph.graphql"

CMD ["--config", "/dist/config/router.yaml", "--supergraph", "/dist/schema/supergraph.graphql"]
