# ============================================
# FinRobot Agent - Multi-stage Dockerfile
# ============================================

# Stage 1: Build stage
FROM golang:1.22-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata make

# Set working directory
WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum* ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.version=$(git describe --tags --always --dirty 2>/dev/null || echo 'dev') \
              -X main.buildTime=$(date -u '+%Y-%m-%dT%H:%M:%SZ')" \
    -o /app/finrobot \
    ./cmd/main.go

# Stage 2: Runtime stage
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1000 finrobot && \
    adduser -u 1000 -G finrobot -s /bin/sh -D finrobot

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/finrobot /app/finrobot

# Copy config example
COPY --from=builder /app/config.yaml.example /app/config.yaml.example

# Create directories for output
RUN mkdir -p /app/output /app/reports && \
    chown -R finrobot:finrobot /app

# Switch to non-root user
USER finrobot

# Environment variables
ENV OPENAI_API_KEY=""
ENV FINNHUB_API_KEY=""
ENV FMP_API_KEY=""
ENV SEC_API_KEY=""

# Expose port (if running as API server in future)
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD ["/app/finrobot", "--help"]

# Default command
ENTRYPOINT ["/app/finrobot"]
CMD ["--help"]
