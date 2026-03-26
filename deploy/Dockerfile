# Multi-stage build for Fortress Bridge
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
    -o bin/fortress-bridge \
    ./cmd/bridge

# Stage 2: Minimal runtime image
FROM alpine:3.19

LABEL maintainer="hadyandev"
LABEL description="Fortress Bridge - HTTP API Gateway to Tailscale SSH"

# Install runtime dependencies
RUN apk --no-cache add \
    ca-certificates \
    curl \
    tzdata \
    && rm -rf /var/cache/apk/*

# Create non-root user for security
RUN addgroup -g 1000 -S fortress && \
    adduser -u 1000 -S fortress -G fortress

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/bin/fortress-bridge /usr/local/bin/fortress-bridge

# Ensure tailscale binary exists (will be volume-mounted from host)
RUN ln -sf /usr/local/bin/tailscale /app/tailscale || true

# Create data directories
RUN mkdir -p /app/data /app/config && \
    chown -R fortress:fortress /app

# Switch to non-root user
USER fortress

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/v1/health || exit 1

# Run the service
ENTRYPOINT ["/usr/local/bin/fortress-bridge"]
CMD []
