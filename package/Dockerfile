# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

WORKDIR /workspace

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o fleet-mcp .

# Final stage
FROM alpine:3.19

RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /workspace/fleet-mcp .

# Use non-root user
RUN addgroup -g 1000 fleet && \
    adduser -D -u 1000 -G fleet fleet && \
    chown -R fleet:fleet /app

USER fleet

EXPOSE 8080

ENTRYPOINT ["/app/fleet-mcp"]
