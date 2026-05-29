# Contributing to Polyforge

## Prerequisites

| Tool | Version | Purpose |
|------|---------|---------|
| Go | 1.23.x | Backend services & shared libs |
| Node.js | 20.x | Nx, React frontend, Cypress |
| Python | 3.12.x | ML models, API automation |
| Docker | Latest | Container builds (optional for local) |
| kubectl | Latest | K8s deployment (optional for local) |

Version pinning files: `.tool-versions`, `.nvmrc`, `.python-version`

## First-Time Setup

```bash
git clone https://github.com/singhAmandeep007/polyforge.git
cd polyforge
bash scripts/setup-local.sh
```

## Nx Commands Cheatsheet

```bash
# ── Explore ──
npx nx graph                            # Interactive dependency graph
npx nx show projects                    # List all projects
npx nx show project control-plane       # Show project config

# ── Build ──
npx nx run control-plane:build          # Build one project
npx nx run-many -t build                # Build all
npx nx affected -t build                # Build only changed

# ── Test ──
npx nx run logmon:test                  # Test one project
npx nx run-many -t test                 # Test all
npx nx affected -t test                 # Test only changed

# ── By Language ──
npx nx run-many -t test --projects=tag:lang:go       # All Go
npx nx run-many -t test --projects=tag:lang:python   # All Python
npx nx run-many -t test --projects=tag:lang:ts       # All TypeScript

# ── Serve ──
npx nx run control-plane:serve          # Run control plane locally
npx nx run web-app:serve                # Run frontend dev server

# ── Docker ──
npx nx run control-plane:docker         # Build Docker image
```

## Commit Message Format

We use [Conventional Commits](https://www.conventionalcommits.org/) enforced via `commitlint` + `husky`.

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

### Types
- `feat` — New feature
- `fix` — Bug fix
- `chore` — Build, tooling, deps
- `docs` — Documentation only
- `test` — Adding/updating tests
- `refactor` — Code change without feat/fix
- `ci` — CI/CD changes

### Scopes
`control-plane`, `scheduler`, `agent`, `web-app`, `ml-models`, `api-automation`, `ui-automation`, `logmon`, `dbutils`, `infra`, `ci`, `deps`, `release`

### Examples
```bash
feat(control-plane): add rate limiting middleware
fix(logmon): handle nil logger in WithComponent
chore(deps): upgrade Go to 1.23.9
docs(agent): add Wails build instructions
ci: parallelize Docker builds in Jenkinsfile
```

## Pull Request Workflow

1. Create a feature branch: `feat/<scope>/<description>`
2. Make changes and commit with conventional format
3. Push and open a PR against `main`
4. CI runs `nx affected -t lint test build` automatically
5. Get review, merge to `main`
6. CI auto-deploys to DEV

## Adding a New Service

1. Create directory under `services/<name>/`
2. Add a `project.json` with Nx targets
3. Add `implicitDependencies` if it depends on shared libs
4. Add scope to `commitlint.config.js`
5. Add K8s manifests in `infra/k8s/base/<name>/`
6. Add Docker stage in `Jenkinsfile`
7. Update `docs/ARCHITECTURE.md`

## Adding a New Shared Go Library

1. Create directory under `libs/go/<name>/`
2. Write code with package matching directory name
3. Add `project.json` with build/test/lint targets
4. Add `implicitDependencies` in consuming services' `project.json`
5. Import as `github.com/singhAmandeep007/polyforge/libs/go/<name>`
