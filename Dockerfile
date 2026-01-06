# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install git for fetching dependencies
RUN apk add --no-cache git

# Copy go.mod and go.sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
# CGO_ENABLED=0 creates a statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -o feishu-dice-bot .

# Final stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates for HTTPS/WebSocket connections
RUN apk add --no-cache ca-certificates

# Copy the binary from the builder stage
COPY --from=builder /app/feishu-dice-bot .

# Copy .env.example as a reference (optional, usually env vars are passed at runtime)
# COPY .env.example .env.example

# Run the application
CMD ["./feishu-dice-bot"]
