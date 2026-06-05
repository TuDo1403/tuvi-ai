FROM golang:1.23-alpine AS builder

RUN apk add --no-cache ca-certificates git

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/tuvi-api ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/tuvi-mcp ./cmd/mcp

FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget \
    && addgroup -g 1001 -S tuvi \
    && adduser -u 1001 -S tuvi -G tuvi

WORKDIR /app

COPY --from=builder /out/tuvi-api /app/tuvi-api
COPY --from=builder /out/tuvi-mcp /app/tuvi-mcp
COPY db/migrations /app/db/migrations

RUN chown -R tuvi:tuvi /app

USER tuvi

ENV PORT=8081 \
    TUVI_MIGRATIONS_DIR=/app/db/migrations \
    TUVI_AUTO_MIGRATE=true \
    TUVI_OPENCODE_AUTOSTART=false

EXPOSE 8081

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=5 \
    CMD wget -qO- http://localhost:8081/healthz >/dev/null || exit 1

CMD ["/app/tuvi-api"]
