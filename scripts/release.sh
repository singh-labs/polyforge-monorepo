#!/usr/bin/env bash
# ============================================================================
# Polyforge — Release Candidate Creator
# ============================================================================
# Usage: bash scripts/release.sh <service> <version>
# Example: bash scripts/release.sh control-plane 1.2.0
# ============================================================================
set -euo pipefail

if [ $# -lt 2 ]; then
    echo "Usage: $0 <service> <version>"
    echo "Example: $0 control-plane 1.2.0"
    echo ""
    echo "Services: control-plane, scheduler, agent, web-app, ml-models"
    exit 1
fi

SERVICE="$1"
VERSION="$2"

# Validate semver format
if ! [[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "Error: VERSION must be valid semver (e.g. 1.2.0), got: $VERSION"
    exit 1
fi

BRANCH="release/${SERVICE}/v${VERSION}"
RC_NUMBER=1

# Check for existing RC tags
LATEST_RC=$(git tag -l "${SERVICE}/v${VERSION}-rc.*" | sort -V | tail -1 || true)
if [ -n "$LATEST_RC" ]; then
    CURRENT=$(echo "$LATEST_RC" | grep -oP 'rc\.\K\d+')
    RC_NUMBER=$((CURRENT + 1))
    echo "Found existing RC: $LATEST_RC — creating rc.${RC_NUMBER}"
fi

RC_TAG="${SERVICE}/v${VERSION}-rc.${RC_NUMBER}"

echo ""
echo "╔══════════════════════════════════════════╗"
echo "║  Release Candidate                       ║"
echo "╠══════════════════════════════════════════╣"
echo "  Service:  $SERVICE"
echo "  Version:  v$VERSION"
echo "  RC Tag:   $RC_TAG"
echo "  Branch:   $BRANCH"
echo "╚══════════════════════════════════════════╝"
echo ""

read -p "Continue? (y/N) " confirm
if [[ "$confirm" != [yY] ]]; then
    echo "Aborted."
    exit 0
fi

# Create release branch from main (if it doesn't exist)
if git show-ref --verify --quiet "refs/heads/$BRANCH" 2>/dev/null; then
    echo "Branch $BRANCH already exists, switching to it..."
    git checkout "$BRANCH"
else
    echo "Creating release branch from main..."
    git checkout main
    git pull origin main
    git checkout -b "$BRANCH"
fi

# Tag the RC
git tag -a "$RC_TAG" -m "Release candidate $RC_TAG"
git push origin "$BRANCH" --tags

echo ""
echo "✅ Release candidate created!"
echo ""
echo "Next steps:"
echo "  1. Jenkins will build and deploy to QA automatically"
echo "  2. QA verifies at the staging environment"
echo "  3. If bug found:"
echo "     - Fix on main first"
echo "     - Cherry-pick to $BRANCH"
echo "     - Run: bash scripts/release.sh $SERVICE $VERSION  (auto-increments RC)"
echo "  4. When QA approves, run the Jenkinsfile.release pipeline:"
echo "     - ACTION=promote-to-prod, SERVICE=$SERVICE, VERSION=$VERSION"
echo ""
