# Stage 1: Build
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=0 if using modernc.org/sqlite (pure Go)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o spotsync ./cmd/server/main.go

# Stage 2: Final
FROM alpine:3.19

WORKDIR /app

# Install runtime dependencies: yt-dlp, ffmpeg, and ca-certificates for Spotify API
RUN apk add --no-cache \
    ffmpeg \
    ca-certificates \
    python3 \
    curl

# Install yt-dlp
RUN curl -L https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -o /usr/local/bin/yt-dlp && \
    chmod a+rx /usr/local/bin/yt-dlp

# Copy binary from builder
COPY --from=builder /app/spotsync .

# Create storage and download directories
RUN mkdir -p /app/storage /app/downloads

# Environment variables (defaults)
ENV PORT=8080 \
    DB_PATH=/app/storage/spotsync.db \
    DOWNLOAD_ROOT=/app/downloads \
    POLLING_INTERVAL=30m \
    WORKER_COUNT=4

EXPOSE 8080

CMD ["./spotsync"]
