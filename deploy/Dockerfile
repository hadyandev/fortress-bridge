# Multi-stage build for SHAMAN
# Spirit Bridge - HTTP to SSH Gateway

# Stage 1: Build the Go binary
FROM golang:1.22-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files first (for caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always 2>/dev/null || echo 'dev') -X main.BuildTime=$(date -u +%Y-%m-%d-%H:%M:%S)" \
    -o bin/shaman \
    ./cmd/bridge

# Stage 2: Minimal runtime image
FROM alpine:3.19

LABEL maintainer="hadyandev"
LABEL description="SHAMAN - HTTP API Gateway to SSH"

# Install runtime dependencies
RUN apk --no-cache add \
    ca-certificates \
    curl \
    openssh-client \
    tzdata \
    && rm -rf /var/cache/apk/*

# Create non-root user for security
RUN addgroup -g 1000 -S shaman && \
    adduser -u 1000 -S shaman -G shaman

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/bin/shaman /usr/local/bin/shaman

# Create data directories
RUN mkdir -p /app/data /app/config /app/logs && \
    chown -R shaman:shaman /app

# Switch to non-root user
USER shaman

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/v1/health || exit 1

# Run the service
ENTRYPOINT ["/usr/local/bin/shaman"]
CMD []
