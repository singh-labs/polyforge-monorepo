# Polyforge Architecture

## Overview

Polyforge is a polyglot monorepo consolidating 9 product components across Go, Python, TypeScript, and web technologies. It uses **Nx** for task orchestration and **a single `go.mod`** for Go dependency management.

## Components

| # | Component | Language | Type | Location |
|---|-----------|----------|------|----------|
| 1 | API Automation Suite | Python | Test Suite | `api-automation/` |
| 2 | Control Plane | Go | Service | `services/control-plane/` |
| 3 | Agent (Desktop) | Go + Wails | Application | `services/agent/` |
| 4 | Scheduler | Go | Service | `services/scheduler/` |
| 5 | Web App | React + TypeScript | Frontend | `services/web-app/` |
| 6 | UI Automation Suite | Cypress + TypeScript | Test Suite | `ui-automation/` |
| 7 | Logmon Tooling | Go | Shared Library | `libs/go/logmon/` |
| 8 | DB Utils | Go | Shared Library | `libs/go/dbutils/` |
| 9 | ML Models | Python | Service | `services/ml-models/` |

## Dependency Graph

```mermaid
graph TD
    CP["Control Plane<br/>(Go)"] --> LM["Logmon<br/>(Go lib)"]
    CP --> DB["DB Utils<br/>(Go lib)"]
    SCH["Scheduler<br/>(Go)"] --> LM
    SCH --> DB
    AGT["Agent<br/>(Go + Wails)"] --> LM
    WEB["Web App<br/>(React/TS)"] -.->|REST API| CP
    UI["UI Automation<br/>(Cypress)"] -.->|tests| WEB
    API["API Automation<br/>(Python)"] -.->|tests| CP
    API -.->|tests| SCH
    ML["ML Models<br/>(Python)"]

    style LM fill:#4CAF50,color:#fff
    style DB fill:#4CAF50,color:#fff
    style CP fill:#2196F3,color:#fff
    style SCH fill:#2196F3,color:#fff
    style AGT fill:#FF9800,color:#fff
    style WEB fill:#F44336,color:#fff
    style ML fill:#795548,color:#fff
    style UI fill:#607D8B,color:#fff
    style API fill:#607D8B,color:#fff
```

**Legend:** Solid arrows = compile-time dependency. Dashed arrows = runtime/test dependency.

## How It Works

### Single `go.mod` (Go)

All Go code lives under a single module `github.com/singhAmandeep007/polyforge`. Shared libraries are standard packages:

```go
import "github.com/singhAmandeep007/polyforge/libs/go/logmon"
import "github.com/singhAmandeep007/polyforge/libs/go/dbutils"
```

No `replace` directives or `go.work` needed. `go build ./...` and `go test ./...` work from root.

### Nx Orchestration

Nx provides cross-language task orchestration:

- **Affected detection**: `npx nx affected -t test` only tests projects impacted by changes
- **Dependency propagation**: Changing `logmon` triggers rebuilds of `control-plane`, `scheduler`, and `agent` (via `implicitDependencies`)
- **Parallel execution**: Independent tasks run concurrently
- **Computation caching**: Skips unchanged tasks

Each project has a `project.json` defining Nx targets that wrap native CLI commands (`go build`, `npm run build`, `pytest`).

### CI/CD Flow

```
Push to main
    │
    ▼
┌─────────────────────────────────┐
│ Jenkins: Detect Changes (Nx)    │
│ npx nx show projects --affected │
└─────────────┬───────────────────┘
              │
    ┌─────────┼─────────┐
    ▼         ▼         ▼
┌───────┐ ┌───────┐ ┌───────┐
│ Go    │ │ TS    │ │ Python│   ← Parallel
│ lint  │ │ lint  │ │ lint  │
│ test  │ │ test  │ │ test  │
│ build │ │ build │ │ build │
└───┬───┘ └───┬───┘ └───┬───┘
    │         │         │
    └─────────┼─────────┘
              ▼
    ┌─────────────────────┐
    │ Docker Build (Kaniko)│
    │ Push to GCP Artifact │
    │ Registry             │
    └─────────┬───────────┘
              ▼
    ┌─────────────────────┐
    │ Deploy to GKE DEV   │
    │ (Kustomize)         │
    └─────────────────────┘
```

### GKE Deployment Topology

| Environment | Cluster | Namespace | Replicas | Purpose |
|-------------|---------|-----------|----------|---------|
| DEV | `polyforge-dev` | `polyforge-dev` | 1 | Auto-deploy from `main` |
| QA | `polyforge-qa` | `polyforge-qa` | 2 | RC testing, manual trigger |
| PROD | `polyforge-prod` | `polyforge-prod` | 3 | Production, canary deploys |

Kubernetes manifests use **Kustomize** with a base + overlays pattern (`infra/k8s/`).

## Directory Structure

```
polyforge/
├── go.mod                    # Single Go module
├── nx.json                   # Nx workspace config
├── package.json              # Root npm (Nx + tooling)
├── Jenkinsfile               # Primary CI pipeline
├── Jenkinsfile.release       # Release promotion pipeline
├── libs/go/                  # Shared Go libraries
│   ├── logmon/               # Structured logging
│   └── dbutils/              # Firebase/Firestore bindings
├── services/                 # Deployable services
│   ├── control-plane/        # Go REST API
│   ├── scheduler/            # Go cron runner
│   ├── agent/                # Wails desktop app
│   ├── web-app/              # React frontend
│   └── ml-models/            # Python ML (placeholder)
├── api-automation/           # Python API tests
├── ui-automation/            # Cypress E2E tests
├── infra/k8s/                # Kustomize manifests
│   ├── base/                 # Base deployments
│   └── overlays/{dev,qa,prod}
├── scripts/                  # Automation helpers
└── docs/                     # Documentation
```
