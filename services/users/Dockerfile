FROM golang:1.27-bookworm AS builder

# A go.mod bump fails the build here instead of silently pulling a new toolchain.
ENV GOTOOLCHAIN=local \
    GOFLAGS=-mod=readonly

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
# Pinned with MIGRATE_VERSION in mk/migrate.mk; static so it runs on the distroless stage.
RUN CGO_ENABLED=0 GOBIN=/app go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
COPY cmd cmd
COPY internal internal
COPY proto proto
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o users ./cmd/api

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o healthcheck ./cmd/healthcheck

# Distroless static ships the CA roots the postgres, redis and AWS clients need.
FROM gcr.io/distroless/static-debian12:nonroot

ENV PORT=8090

WORKDIR /app

COPY --from=builder --chown=65532:65532 /app/users users
COPY --from=builder --chown=65532:65532 /app/healthcheck healthcheck
COPY --from=builder --chown=65532:65532 /app/migrate migrate
COPY database/migrations /migrations

USER 65532:65532

EXPOSE 8090

CMD ["/app/users"]
