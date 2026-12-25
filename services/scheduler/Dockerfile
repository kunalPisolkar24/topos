FROM golang:1.27-bookworm AS builder
ENV GOTOOLCHAIN=local \
    GOFLAGS=-mod=readonly
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o scheduler ./cmd/scheduler
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o healthcheck ./cmd/healthcheck

FROM gcr.io/distroless/static-debian12:nonroot
ENV PORT=8095
WORKDIR /app
COPY --from=builder --chown=65532:65532 /app/scheduler scheduler
COPY --from=builder --chown=65532:65532 /app/healthcheck healthcheck
USER 65532:65532
EXPOSE 8095
ENTRYPOINT ["/app/scheduler"]
