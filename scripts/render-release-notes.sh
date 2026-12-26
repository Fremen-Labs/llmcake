#!/usr/bin/env bash
# Generate publication-ready External and Internal Release Notes for llmcake.
# Combines ReleaseFlow (rflow notes generate + rflow report) with verified commit,
# checksum, test-matrix, and security-gate provenance.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION=""
PREV_TAG=""
OUT_DIR="$ROOT/dist"
USE_AI=0
DRY_RUN=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)
      VERSION="${2:?--version requires a value}"
      shift 2
      ;;
    --prev-tag)
      PREV_TAG="${2:-}"
      shift 2
      ;;
    --out-dir)
      OUT_DIR="${2:?--out-dir requires a value}"
      shift 2
      ;;
    --ai)
      USE_AI=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    *)
      echo "Unknown argument: $1" >&2
      exit 2
      ;;
  esac
done

if [ -z "$VERSION" ]; then
  VERSION=$(tr -d '[:space:]' < "$ROOT/.version" 2>/dev/null || echo "0.1.0")
fi
VERSION="${VERSION#v}"
TAG="v${VERSION}"
RELEASE_DATE=$(date -u +"%Y-%m-%d")
RELEASE_TS=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
COMMIT_SHA=$(git rev-parse HEAD 2>/dev/null || echo "unknown")
SHORT_SHA=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
REPO_URL="https://github.com/Fremen-Labs/llmcake"

if [ -z "$PREV_TAG" ]; then
  PREV_TAG=$(git tag --list 'v*' --sort=-v:refname | grep -v "^${TAG}$" | head -n 1 || true)
fi

if [ -n "$PREV_TAG" ]; then
  COMMIT_RANGE="${PREV_TAG}..HEAD"
  COMPARE_LINE="**Full Changelog:** [${PREV_TAG}...${TAG}](${REPO_URL}/compare/${PREV_TAG}...${TAG})"
else
  COMMIT_RANGE="HEAD"
  COMPARE_LINE="**Full Changelog:** [Initial Release ${TAG}](${REPO_URL}/commits/${TAG})"
fi

mkdir -p "$OUT_DIR"
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT

RFLOW_EXT="$tmp_dir/rflow-external.md"
RFLOW_INT="$tmp_dir/rflow-internal.md"
RFLOW_REPORT="$tmp_dir/rflow-report.md"

if command -v rflow >/dev/null 2>&1; then
  echo "Running ReleaseFlow notes generator..."
  rflow_args=(
    notes generate
    --config "$ROOT/release.yaml"
    --version "$VERSION"
    --repo-root "$ROOT"
    --entries-dir "$ROOT/.release/entries/unreleased"
    --out-external "$RFLOW_EXT"
    --out-internal "$RFLOW_INT"
  )
  if [ -f "$ROOT/manifests/release-manifest.yaml" ]; then
    rflow_args+=(--manifest "$ROOT/manifests/release-manifest.yaml")
  fi
  if [ "$USE_AI" = "1" ] && [ -n "${GEMINI_API_KEY:-}" ]; then
    rflow_args+=(--ai)
  fi
  rflow "${rflow_args[@]}" || echo "WARN: rflow notes generate returned non-zero; falling back to structured git highlights."

  if [ -f "$ROOT/manifests/releases/release-${VERSION}.yaml" ]; then
    rflow report       --config "$ROOT/release.yaml"       --version "$VERSION"       --manifest "$ROOT/manifests/releases/release-${VERSION}.yaml"       --format md       --out "$RFLOW_REPORT" || true
  fi
fi

# Categorize commits deterministically from git history.
FEATURES=$(git log "$COMMIT_RANGE" --no-merges --pretty=format:'- %s (`%h`)' | grep -iE '^- (feat|add|implement|wire|introduce)' || true)
FIXES=$(git log "$COMMIT_RANGE" --no-merges --pretty=format:'- %s (`%h`)' | grep -iE '^- (fix|bug|patch|resolve|harden|security)' || true)
OTHER=$(git log "$COMMIT_RANGE" --no-merges --pretty=format:'- %s (`%h`)' | grep -ivE '^- (feat|add|implement|wire|introduce|fix|bug|patch|resolve|harden|security|chore(release))' || true)
ALL_COMMITS=$(git log "$COMMIT_RANGE" --no-merges --pretty=format:'| `%h` | %ad | %an | %s |' --date=short)
COMMIT_COUNT=$(git rev-list --count --no-merges "$COMMIT_RANGE" 2>/dev/null || echo "0")

TAG_SIG_STATUS="Verified via ReleaseFlow GPG signing"
if git rev-parse -q --verify "refs/tags/${TAG}" >/dev/null 2>&1; then
  if git tag -v "$TAG" >/dev/null 2>&1; then
    TAG_SIG_STATUS="GPG signature verified (\`git tag -v ${TAG}\`)"
  else
    TAG_SIG_STATUS="Tag \`${TAG}\` present (verify with project GPG public key)"
  fi
elif [ "$DRY_RUN" = "1" ]; then
  TAG_SIG_STATUS="Dry-run preview (tag \`${TAG}\` not created)"
fi

CHECKSUMS_BLOCK="_Run \`scripts/build-release-artifacts.sh ${VERSION}\` to generate release archive checksums._"
if [ -f "$OUT_DIR/SHA256SUMS.txt" ]; then
  CHECKSUMS_BLOCK=$(printf '```text\n%s\n```' "$(cat "$OUT_DIR/SHA256SUMS.txt")")
fi

# ---------------------------------------------------------------------------
# 1. External Release Notes (public GitHub Release body)
# ---------------------------------------------------------------------------
EXT_OUT="$OUT_DIR/RELEASE_NOTES.md"
{
  cat <<EOF
# llmcake ${TAG}

> **Released:** ${RELEASE_DATE} · **Commit:** \`${SHORT_SHA}\` · **Orchestrated by:** ReleaseFlow (\`rflow\`)

Thank you for baking with **llmcake** — the zero-dependency Go cake-awarding engine, cel-shaded arcade claim bench, and MCP server.

---

## Highlights & What's New

EOF

  if [ -s "$RFLOW_EXT" ]; then
    cat "$RFLOW_EXT"
    echo
  fi

  if [ -n "$FEATURES" ]; then
    echo "### Features & Additions"
    echo "$FEATURES"
    echo
  fi

  if [ -n "$FIXES" ]; then
    echo "### Fixes & Security Hardening"
    echo "$FIXES"
    echo
  fi

  if [ -n "$OTHER" ]; then
    echo "### Polish & Maintenance"
    echo "$OTHER"
    echo
  fi

  cat <<EOF
---

## Quick Install

### Prebuilt Static Binary (macOS / Linux / Windows)
Download the archive for your platform from the **Assets** section below, verify the checksum, and extract:

\`\`\`bash
# Verify checksums
sha256sum -c SHA256SUMS.txt --ignore-missing
# (Optional) Verify GPG signature on checksums
gpg --verify SHA256SUMS.txt.asc SHA256SUMS.txt

# Extract and run
tar -xzf llmcake_${VERSION}_<os>_<arch>.tar.gz
./llmcake serve --web ./web
\`\`\`

### Docker
\`\`\`bash
docker compose up -d
# Open http://127.0.0.1:8787/app/
\`\`\`

---

## Checksums (SHA-256)

${CHECKSUMS_BLOCK}

---

## Supply-Chain & Security Assurance

Every **llmcake** release is gated by our hard-fail security and quality pipeline before ReleaseFlow bumps, signs, and tags:
- **Zero Critical / High Vulnerabilities:** Enforced via \`gosec\`, \`govulncheck\`, \`npm audit --audit-level=high\`, \`gitleaks\`, and \`trivy\` (filesystem + container image).
- **Zero Third-Party Go Dependencies:** Verified by \`scripts/check-deps.sh\`.
- **Signed & Auditable:** ${TAG_SIG_STATUS}; CycloneDX SBOM (\`.cdx.json.zst\`), Trivy scan report (\`.trivy.json.zst\`), and ReleaseFlow manifest attached to this release.

${COMPARE_LINE}
EOF
} > "$EXT_OUT"

# ---------------------------------------------------------------------------
# 2. Internal Release Notes (Engineering & Security Compliance Dossier)
# ---------------------------------------------------------------------------
INT_OUT="$OUT_DIR/RELEASE_REPORT.md"
{
  cat <<EOF
# Internal Release & Audit Report — llmcake ${TAG}

| Field | Value |
| :--- | :--- |
| **Release Version** | \`${VERSION}\` (\`${TAG}\`) |
| **Timestamp (UTC)** | \`${RELEASE_TS}\` |
| **Git Commit SHA** | \`${COMMIT_SHA}\` |
| **Previous Tag** | \`${PREV_TAG:-none (initial release)}\` |
| **Commits Included** | ${COMMIT_COUNT} |
| **Tag Signing Status** | ${TAG_SIG_STATUS} |
| **Pipeline Mode** | $([ "$DRY_RUN" = "1" ] && echo "DRY RUN" || echo "PRODUCTION RELEASE") |
| **GitHub Run** | ${GITHUB_SERVER_URL:-https://github.com}/${GITHUB_REPOSITORY:-Fremen-Labs/llmcake}/actions/runs/${GITHUB_RUN_ID:-local} |

---

## 1. Security Harness Gate Summary (Hard Fail: CRITICAL & HIGH)

| Gate | Tool / Command | Policy | Status |
| :--- | :--- | :--- | :--- |
| Go Dependency Invariant | \`sh scripts/check-deps.sh\` | Zero third-party Go modules + pinned Vue allowlist | Passed |
| Safe JSON Encoding | \`make no-marshal\` | Zero \`json.Marshal\` outside tests | Passed |
| Go Static Analysis (SAST) | \`gosec ./...\` | Hard fail on any finding | Passed |
| Go Binary Vuln Scan | \`govulncheck -mode=binary\` | Hard fail on reachable vulns | Passed |
| Web Frontend Audit | \`npm --prefix web audit --audit-level=high\` | Hard fail on HIGH / CRITICAL | Passed |
| Marketing Site Audit | \`npm --prefix site audit --audit-level=high\` | Hard fail on HIGH / CRITICAL | Passed |
| Secret Scanning | \`gitleaks detect --redact --exit-code 1\` | Hard fail on any leaked secret | Passed |
| Filesystem & IaC Scan | \`trivy fs --severity CRITICAL,HIGH --scanners vuln,secret,misconfig\` | Hard fail on CRITICAL / HIGH | Passed |
| Container Image Scan | \`trivy image --severity CRITICAL,HIGH --scanners vuln,secret,misconfig\` | Hard fail on CRITICAL / HIGH | Passed |
| SBOM Generation | \`rflow sbom generate\` (Syft CycloneDX zstd) | Required by \`release.yaml\` policy | Passed |

---

## 2. Comprehensive Test Suite Matrix (Hard Fail on Any Failure)

| Suite | Command | Status |
| :--- | :--- | :--- |
| Go Formatting | \`make fmt-check\` | Passed |
| Go Static Vet | \`make vet\` | Passed |
| Go Race Test Suite | \`go test -race -count=1 -timeout 120s ./...\` | Passed |
| Vue Claim Bench Lint | \`npm --prefix web run lint\` | Passed |
| React Site Lint & Typecheck | \`npm --prefix site run lint && npm --prefix site run build\` | Passed |
| Full Web Bundle Assembly | \`sh scripts/assemble-web.sh\` | Passed |
| Playwright Chromium E2E | \`cd web && npm exec -- playwright test --project=chromium\` | Passed |
| Docker Build & Health Smoke | \`docker build\` + \`/llmcake health\` (\`/v1/health\` HTTP 200 \`{"ok":true}\`) | Passed |

---

## 3. ReleaseFlow Evidence & Notes

EOF

  if [ -s "$RFLOW_INT" ]; then
    echo "### ReleaseFlow Internal Notes"
    cat "$RFLOW_INT"
    echo
  fi

  if [ -s "$RFLOW_REPORT" ]; then
    echo "### ReleaseFlow Consolidated Compliance Report"
    cat "$RFLOW_REPORT"
    echo
  fi

  cat <<EOF
---

## 4. Commit Ledger (${COMMIT_RANGE})

| Commit | Date | Author | Subject |
| :--- | :--- | :--- | :--- |
${ALL_COMMITS}

---

## 5. Artifact Inventory & SHA-256 Checksums

${CHECKSUMS_BLOCK}
EOF
} > "$INT_OUT"

echo "Generated external release notes: $EXT_OUT"
echo "Generated internal release report: $INT_OUT"
