#!/usr/bin/env bash
# ============================================================================
# Polyforge Monorepo — Local Development Setup
# ============================================================================
# One-command setup for new developers. Run from repo root:
#   bash scripts/setup-local.sh
# ============================================================================
set -euo pipefail

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

info()  { echo -e "${GREEN}✓${NC} $1"; }
warn()  { echo -e "${YELLOW}⚠${NC} $1"; }
fail()  { echo -e "${RED}✗${NC} $1"; exit 1; }

echo ""
echo "╔══════════════════════════════════════════╗"
echo "║  Polyforge — Local Development Setup     ║"
echo "╚══════════════════════════════════════════╝"
echo ""

# ── Prerequisites ────────────────────────────────────────
echo "Checking prerequisites..."

command -v go >/dev/null 2>&1     || fail "Go not found. Install via https://go.dev or asdf"
command -v node >/dev/null 2>&1   || fail "Node not found. Install via nvm (see .nvmrc)"
command -v python3 >/dev/null 2>&1 || fail "Python3 not found. Install via pyenv (see .python-version)"

info "Go:      $(go version | awk '{print $3}')"
info "Node:    $(node --version)"
info "Python:  $(python3 --version 2>&1 | awk '{print $2}')"

# Optional tools
command -v docker >/dev/null 2>&1  && info "Docker:  $(docker --version | awk '{print $3}' | tr -d ',')" || warn "Docker not found (optional for local dev)"
command -v kubectl >/dev/null 2>&1 && info "kubectl: $(kubectl version --client --short 2>/dev/null || echo 'installed')" || warn "kubectl not found (optional for local dev)"

# ── Node Setup ───────────────────────────────────────────
echo ""
echo "Setting up Node dependencies..."

# Source nvm if available
if [ -f "$HOME/.nvm/nvm.sh" ]; then
    source "$HOME/.nvm/nvm.sh"
    nvm use 2>/dev/null || nvm install
fi

npm install
info "Node dependencies installed"

# ── Go Build ─────────────────────────────────────────────
echo ""
echo "Verifying Go build..."
go build ./...
info "All Go packages build successfully"

# ── Go Tests ─────────────────────────────────────────────
echo ""
echo "Running Go tests..."
go test ./libs/go/... ./services/... 2>&1 | tail -5
info "Go tests passed"

# ── Summary ──────────────────────────────────────────────
echo ""
echo "╔══════════════════════════════════════════╗"
echo "║  Setup Complete!                         ║"
echo "╚══════════════════════════════════════════╝"
echo ""
echo "Available Nx commands:"
echo ""
echo "  npx nx graph                       # Visualize project dependencies"
echo "  npx nx run control-plane:build     # Build a single project"
echo "  npx nx run control-plane:serve     # Run a service locally"
echo "  npx nx run-many -t test            # Test all projects"
echo "  npx nx affected -t test            # Test only changed projects"
echo "  npx nx run-many -t build --projects=tag:lang:go  # Build all Go projects"
echo ""
echo "Git commit format (enforced by commitlint):"
echo "  feat(control-plane): add rate limiting"
echo "  fix(logmon): handle nil logger"
echo "  chore(ci): update base images"
echo ""
