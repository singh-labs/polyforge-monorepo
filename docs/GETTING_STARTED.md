# Polyforge: Complete Getting Started & Architecture Guide

Welcome to **Polyforge**, an enterprise-grade polyglot monorepo demonstrating a unified architectural approach to distributed product engineering. This document outlines the architecture, tooling, continuous integration strategies, and industry best practices utilized in this project.

---

## 1. What Our App Does
Polyforge is a comprehensive **Task Management & Orchestration Proof-of-Concept (POC)**. It allows users to create tasks, assign priorities, and orchestrate their execution in the background using heuristic/ML analysis.

### Core Components
1. **Control Plane (Go):** Exposes a secure REST API for task CRUD operations.
2. **Scheduler (Go):** A background worker that polls for pending scheduled tasks and processes them.
3. **ML Models (Python/Flask):** Evaluates tasks (title/description) using heuristics to automatically assign a priority (`critical`, `high`, `medium`, `low`).
4. **Web App (React/TypeScript):** A modern, responsive Kanban board to view and manage tasks in real-time.
5. **Agent (Go/Wails):** A cross-platform desktop application bridging local system metrics with cloud orchestration.
6. **Database (Firebase/Firestore):** A highly scalable NoSQL database utilizing the Firebase Local Emulator for local parity.
7. **Test Suites:** Python/pytest (API Automation) and Cypress (UI Automation).

---

## 2. Monorepo Orchestration with Nx

We manage our polyglot services (Go, Python, TypeScript) within a single repository using **Nx**, a next-generation build system.

### Why We Use Nx & Its Advantages
- **Unified Developer Experience:** Whether building a Go backend, a React frontend, or a Python script, developers use the same command (e.g., `npx nx run <project>:build`).
- **Dependency Graph:** Nx automatically analyzes our workspace and builds a directed acyclic graph (DAG) of dependencies.
- **Affected Builds:** Nx computes what changed in a given PR and *only* rebuilds, tests, and lints the affected applications and their dependents (`npx nx affected -t build`). This drastically reduces CI execution time.
- **Task Caching:** Nx aggressively caches task results (like builds and tests) locally and remotely, meaning you never compile the same code twice.

### New Project/Package Setup
Adding a new package to the monorepo is heavily standardized:
1. Create the project directory (e.g., `services/new-api`).
2. Add a `project.json` file to the root of the new directory.
3. Define the project's metadata, language tags, and target executors (`build`, `serve`, `lint`, `test`, `docker`).
4. Declare any `implicitDependencies` so Nx knows what packages must be built prior to this one.

---

## 3. Interdependency Architecture

Managing a polyglot monorepo requires careful handling of shared code to prevent spaghetti dependencies.

- **Shared Libraries (`libs/`):** Code reused across multiple services is placed in `libs/` (e.g., `libs/go/dbutils` and `libs/go/logmon`).
- **Single Source of Truth:** All Go services share a single `go.mod` at the root of the repository. This guarantees that every microservice utilizes the exact same version of third-party dependencies and internal shared libraries.
- **Nx Enforced Boundaries:** The `project.json` files map dependencies logically. For instance, the `scheduler` and `control-plane` explicitly declare an implicit dependency on `dbutils` and `logmon`. If a developer alters `dbutils`, Nx knows to automatically rebuild the `control-plane` and `scheduler` in CI.

---

## 4. How It Works Locally

We have established strict environment parity. Developing locally feels exactly like running in production.

### Using the Bootstrap Script
You can spin up the entire application stack natively on your machine using:
```bash
./scripts/start-all-local.sh
```
**What happens under the hood?**
1. The script utilizes the **Firebase Local Emulator Suite** to spin up an in-memory, local version of Firestore on port `8082`.
2. It launches the Python Flask API.
3. It launches the Go Control Plane and Go Scheduler, injecting `FIRESTORE_EMULATOR_HOST=localhost:8082` so they bind to the local database without needing GCP credentials.
4. It starts the Vite development server for the React web app.

*To tear down the environment, simply press `Ctrl+C`.*

---

## 5. How It Works in Docker Containers

To rigorously test production-like behavior, we containerize the entire stack using `docker-compose`.

```bash
docker compose up --build -d
```
**Container Architecture:**
- **Firebase Emulator:** Built on an `eclipse-temurin:21-jre-jammy` base image (providing Java 21) with Node 20. Binds to `0.0.0.0:8082`.
- **ML Models:** Runs inside a lightweight `python:3.12-slim` container.
- **Control Plane & Scheduler:** Compiled using a multi-stage `golang:1.25-alpine` builder and deployed in a scratch-like `gcr.io/distroless/static-debian12:nonroot` container for maximum security.
- **Web App:** Compiled using a `node:20-alpine` builder and served via an `nginx:alpine` container. Nginx acts as a reverse proxy, seamlessly routing `/api/*` traffic to the `control-plane` container.

---

## 6. Complete CI/CD Pipeline

Our deployment pipeline is orchestrated via Jenkins Declarative Pipelines (`Jenkinsfile`).

### Continuous Integration (CI)
When a developer opens a Pull Request:
1. Jenkins executes `npx nx show projects --affected`.
2. Parallel stages execute `lint` and `test` strictly for the modified projects.
3. If successful, Jenkins executes the `build` target for the affected apps.

### Continuous Deployment (CD)
When a PR merges to `main`:
1. Jenkins calculates the affected projects.
2. For each affected service, it triggers the `docker` target defined in `project.json` (e.g., `docker build -t control-plane -f services/control-plane/Dockerfile .`).
3. Images are tagged with the short Git SHA and pushed to the **GCP Artifact Registry**.
4. Jenkins utilizes Kustomize (`infra/k8s/overlays/dev`) to dynamically patch the deployment manifests with the new image tags and applies them to the **GKE DEV Cluster**.

---

## 7. Release Planning, Tagging, and RC Creation

Releases are promoted across environments (DEV -> QA -> PROD) securely and methodically using a dedicated Jenkins pipeline (`Jenkinsfile.release`).

### Release Workflow
1. **Create Release Candidate (RC):** A release manager triggers the pipeline, selecting a service (e.g., `control-plane`) and a target version (e.g., `1.2.0`). The pipeline grabs the latest stable DEV image, retags it as `control-plane/v1.2.0-rc.1`, pushes it, and deploys it to the **QA Cluster**.
2. **Promote to Prod:** After QA signs off, the pipeline is run with `promote-to-prod`. It retags the RC image as the official `control-plane/v1.2.0`, pushes it, and executes a **canary rollout** to the **PROD Cluster**.
3. **Rollback:** In the event of an anomaly, the pipeline provides a `rollback` action which securely executes `kubectl rollout undo` on the GKE cluster.

---

## 8. Use of Husky (Git Hooks)

To prevent bad code from ever reaching the CI pipeline (which costs time and compute resources), we leverage **Husky**.

- **Pre-commit Hook:** Automatically formats code (`gofmt`, `prettier`) and runs basic static analysis/linting on the staged files.
- **Commit-msg Hook:** Enforces **Conventional Commits** (e.g., `feat: add task model`, `fix: resolve pointer panic`). This standardization allows us to auto-generate changelogs and strictly adhere to Semantic Versioning (SemVer) during releases.

---

## 9. Industry Best Practices Followed

The Polyforge monorepo is engineered adhering strictly to top-tier enterprise patterns:

1. **Distroless Docker Images:** Production Go services utilize Google's `distroless` base images. By excluding shells and package managers, we drastically reduce the attack surface area and eliminate unnecessary CVEs.
2. **Infrastructure as Code (IaC):** Kubernetes configurations are managed hierarchically using **Kustomize**, enforcing the DRY (Don't Repeat Yourself) principle between DEV, QA, and PROD environments.
3. **Dependency Pinning & Immutability:** Multi-stage Docker builds ensure that what is tested locally is exactly what is shipped. `npm ci` is used exclusively over `npm install`.
4. **Least Privilege Principles:** All application containers execute as `nonroot` users.
5. **Observability & Tracing:** The `logmon` shared library injects standardized structured logging (JSON) and correlation middleware into all incoming HTTP requests.
6. **Graceful Degradation:** Microservices define explicit health and readiness probes (`/health`, `/ready`) to interface cleanly with Kubernetes self-healing mechanisms.
7. **Polyglot Monorepo Segregation:** Utilizing a single `go.mod` prevents circular dependency loops in Go while allowing independent TS and Python dependency graphs. 

---
*Happy Engineering!*
