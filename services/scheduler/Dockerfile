# Scheduler — Go Service (single go.mod)
FROM golang:1.23-alpine AS builder
WORKDIR /workspace

COPY go.mod go.sum* ./
RUN go mod download 2>/dev/null || true

COPY libs/ ./libs/
COPY services/scheduler/ ./services/scheduler/

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o /bin/scheduler \
    ./services/scheduler/cmd/scheduler

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /bin/scheduler /
ENTRYPOINT ["/scheduler"]
