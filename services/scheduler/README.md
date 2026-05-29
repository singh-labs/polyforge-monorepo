# Scheduler

Periodic task runner that processes scheduled jobs from Firebase/Firestore.

## Dependencies

- `libs/go/logmon` — Structured logging
- `libs/go/dbutils` — Firebase/Firestore access

## Run Locally

```bash
npx nx run scheduler:serve
```

## Build & Test

```bash
npx nx run scheduler:build
npx nx run scheduler:test
```
