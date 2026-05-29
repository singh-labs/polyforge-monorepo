# Logmon — Structured Logging Library

Shared structured logging package used across all Go services in the monorepo.

## Usage

```go
import "github.com/singhAmandeep007/polyforge/libs/go/logmon"

log := logmon.NewLogger("my-service")
log.Info("server started", "port", 8080)

// Scoped sub-logger
handler := log.WithComponent("http")
handler.Info("request received", "method", "GET", "path", "/api/v1/health")
```

## Features

- JSON-structured output (production-ready)
- Zero external dependencies (uses `log/slog`)
- Service and component scoping
- Arbitrary field enrichment via `WithField`

## Consumers

- `services/control-plane`
- `services/scheduler`
- `services/agent`
