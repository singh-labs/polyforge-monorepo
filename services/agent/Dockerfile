FROM golang:1.25-bookworm AS builder

# Install dependencies required by Wails
RUN apt-get update && apt-get install -y \
    libgtk-3-dev \
    libwebkit2gtk-4.0-dev \
    build-essential \
    pkg-config \
    npm \
    && rm -rf /var/lib/apt/lists/*

# Install Wails CLI
RUN go install github.com/wailsapp/wails/v2/cmd/wails@latest

WORKDIR /app

# Copy root modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY libs/ libs/
COPY services/agent/ services/agent/

WORKDIR /app/services/agent

# We can run the Makefile which automatically finds Wails
RUN make build

# If you wanted to run it (headless not usually supported for UI apps, but we copy the binary)
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y \
    libgtk-3-0 \
    libwebkit2gtk-4.0-37 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /app/services/agent/build/bin/polyforge-agent .

# Default command
CMD ["./polyforge-agent"]
