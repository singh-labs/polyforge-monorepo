# Control Plane — Go Service (single go.mod)
FROM golang:1.23-alpine AS builder
WORKDIR /workspace

# Copy go.mod and go.sum from root for dependency caching
COPY go.mod go.sum* ./

# Download dependencies
RUN go mod download 2>/dev/null || true

# Copy all source (shared libs + service)
COPY libs/ ./libs/
COPY services/control-plane/ ./services/control-plane/

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o /bin/server \
    ./services/control-plane/cmd/server

# Production image — distroless for minimal attack surface
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /bin/server /
EXPOSE 8080
ENTRYPOINT ["/server"]
