# Control Plane

REST API service that manages system configuration and orchestrates backend operations.

## Dependencies

- `libs/go/logmon` — Structured logging
- `libs/go/dbutils` — Firebase/Firestore access

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/ready` | K8s readiness probe |
| GET | `/api/v1/config` | Fetch system config |

## Run Locally

```bash
npx nx run control-plane:serve
```

## Build & Test

```bash
npx nx run control-plane:build
npx nx run control-plane:test
```

## Docker

```bash
npx nx run control-plane:docker
docker run -p 8080:8080 control-plane
```
