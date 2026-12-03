# Stage 1: Build Go Core Orchestration Binary
FROM golang:1.24-alpine AS builder
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/jobtex ./cmd/jobtex && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/taskctl ./cmd/taskctl

# Stage 2: Minimal Hardened Runtime
FROM alpine:3.21
LABEL org.opencontainers.image.title="Jobtex-Finder" \
      org.opencontainers.image.description="Autonomous multi-agent AI job discovery, CV/LinkedIn intelligence, and verifiable application platform (Backend API & Orchestrator)" \
      org.opencontainers.image.source="https://github.com/PipetteGh/jobtex-finder" \
      org.opencontainers.image.url="https://github.com/PipetteGh/jobtex-finder" \
      org.opencontainers.image.licenses="MIT"

RUN apk add --no-cache ca-certificates tzdata curl poppler-utils && \
    addgroup -S -g 10001 jobtex && \
    adduser -S -u 10001 -G jobtex jobtex
WORKDIR /app
COPY --from=builder /out/jobtex /app/jobtex
COPY --from=builder /out/taskctl /app/taskctl
COPY skills/ /app/skills/
COPY LOOPS.md /app/LOOPS.md
RUN mkdir -p /app/data /app/keys /app/skills && chown -R jobtex:jobtex /app
USER 10001:10001
EXPOSE 9387
HEALTHCHECK --interval=15s --timeout=5s --start-period=15s --retries=5 \
  CMD curl -fsS http://127.0.0.1:9387/api/health || exit 1
ENTRYPOINT ["/app/jobtex"]
