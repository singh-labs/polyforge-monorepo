# Release Process

## Version Tagging Format

| Type | Format | Example |
|------|--------|---------|
| Release Candidate | `<service>/v<semver>-rc.<n>` | `control-plane/v1.2.0-rc.1` |
| Production Release | `<service>/v<semver>` | `control-plane/v1.2.0` |
| Hotfix | `<service>/v<semver>` (patch bump) | `control-plane/v1.2.1` |

## Release Lifecycle

```
main ──────────●──────────●───────────────●──────────────────►
               │          │               ▲
               │     (dev continues)      │ (cherry-pick)
               │                          │
               └── release/control-plane/v1.2.0 ──●──●──► tag
                                                RC1  RC2
```

### Step 1: Create Release Candidate

```bash
bash scripts/release.sh control-plane 1.2.0
```

This:
- Creates branch `release/control-plane/v1.2.0`
- Tags `control-plane/v1.2.0-rc.1`
- Pushes to origin
- Jenkins builds and deploys RC to QA

### Step 2: QA Verification

- QA tests against the RC deployment in `polyforge-qa` namespace
- Development continues on `main` without blocking

### Step 3: Bug Found During QA

```bash
# Fix on main first (never lose a fix)
git checkout main
# ... make fix, commit, push ...

# Cherry-pick to release branch
git checkout release/control-plane/v1.2.0
git cherry-pick <commit-sha>

# Create next RC (auto-increments)
bash scripts/release.sh control-plane 1.2.0
# → Tags control-plane/v1.2.0-rc.2
```

### Step 4: Promote to Production

Run the `Jenkinsfile.release` pipeline with:
- **SERVICE**: `control-plane`
- **VERSION**: `1.2.0`
- **ACTION**: `promote-to-prod`

This:
1. Requires manual approval
2. Re-tags QA image to PROD registry
3. Canary deploys (25% traffic)
4. Pauses for verification
5. Full rollout on approval
6. Tags `control-plane/v1.2.0` in Git

### Step 5: Cleanup

```bash
git branch -d release/control-plane/v1.2.0
git push origin --delete release/control-plane/v1.2.0
```

## Rollback Procedures

### Tier 1: GKE Rollback (Seconds)

Fastest — reverts to the previous GKE deployment revision:

```bash
# Via Jenkins pipeline
# ACTION=rollback, SERVICE=control-plane, ROLLBACK_ENV=prod

# Or manually
kubectl rollout undo deployment/control-plane -n polyforge-prod
kubectl rollout status deployment/control-plane -n polyforge-prod
```

### Tier 2: Redeploy Known-Good Image (Minutes)

If Tier 1 is insufficient (config drift, etc.):

```bash
# Find the last good image tag
gcloud artifacts docker tags list \
  us-central1-docker.pkg.dev/PROJECT/polyforge-prod/control-plane

# Deploy specific image
kubectl set image deployment/control-plane \
  control-plane=us-central1-docker.pkg.dev/PROJECT/polyforge-prod/control-plane:v1.1.0 \
  -n polyforge-prod
```

### Tier 3: Git Revert (10+ min)

For code-level defects requiring a CI rebuild:

```bash
# Revert the bad commit
git revert <bad-commit-sha>
git push origin main
# CI rebuilds and redeploys to DEV → promote through pipeline
```

## Hotfix Workflow

```bash
# Branch from the production tag
git checkout -b hotfix/control-plane/fix-auth control-plane/v1.2.0

# Make fix
git commit -m "fix(control-plane): resolve auth token expiry crash"

# Tag as patch release
git tag control-plane/v1.2.1
git push origin hotfix/control-plane/fix-auth --tags

# Merge fix back to main
git checkout main
git cherry-pick <hotfix-commit-sha>
git push origin main

# Cleanup
git branch -d hotfix/control-plane/fix-auth
```

## Artifact Registry Image Layout

```
us-central1-docker.pkg.dev/PROJECT/
├── polyforge-dev/          # CI builds from main
│   ├── control-plane:v42-abc12345
│   ├── scheduler:v42-abc12345
│   └── web-app:v42-abc12345
├── polyforge-qa/           # Release candidates
│   ├── control-plane:v1.2.0-rc.1
│   └── control-plane:v1.2.0-rc.2
└── polyforge-prod/         # Production (immutable tags)
    ├── control-plane:v1.2.0
    └── control-plane:v1.1.0
```

**Rules:**
- DEV images: `v<build>-<git-sha>` — auto-pushed on merge to `main`
- QA images: `v<semver>-rc.<n>` — created by `Jenkinsfile.release`
- PROD images: `v<semver>` — promoted from QA, never rebuilt
- **Never use `latest` in QA or PROD**
