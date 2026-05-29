# Agent — Desktop Application (Wails)

Cross-platform desktop agent built with [Wails](https://wails.io/) (Go + Web UI).

## Platforms

- macOS (arm64, amd64)
- Windows (amd64)
- Linux (amd64)

## Dependencies

- `libs/go/logmon` — Structured logging

## Build

```bash
# Current platform
npx nx run agent:build

# All platforms
npx nx run agent:build-all-platforms
```

## Development

With Wails CLI installed:
```bash
cd services/agent
wails dev
```

## Architecture

The agent uses Wails v2 to provide a native desktop application:
- **Backend (Go)**: System operations, logging, API communication
- **Frontend (Web)**: UI rendered in a native webview
- **Bindings**: Go methods are exposed to the frontend via Wails bindings
