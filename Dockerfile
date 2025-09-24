# Multi-stage Docker build for Go Todo API microservice
# Stage 1: Build the Go application
FROM golang:1.25-alpine AS builder

# Install build dependencies required for CGO and SQLite
# gcc and musl-dev are needed to compile SQLite driver
RUN apk add --no-cache gcc musl-dev

# Set working directory for build
WORKDIR /app

# Copy dependency files first for better Docker layer caching
# This allows Docker to cache the dependency download step
COPY go.mod go.sum ./
RUN go mod download

# Copy application source code
COPY . .

# Build the Go application with CGO enabled for SQLite support
# Creates a statically linked binary for Linux
RUN CGO_ENABLED=1 GOOS=linux go build -o main .

# Stage 2: Create minimal runtime image
FROM alpine:latest

# Install runtime dependencies for SQLite
# libc6-compat provides compatibility for the compiled binary
RUN apk add --no-cache libc6-compat

# Set working directory for runtime
WORKDIR /app

# Copy the compiled binary from builder stage
COPY --from=builder /app/main .

# Create volume mount point for persistent database storage
VOLUME ["/app"]

# Expose port 8080 for HTTP API
EXPOSE 8080

# Run the application
CMD ["./main"]
