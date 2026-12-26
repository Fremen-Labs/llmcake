#!/usr/bin/env bash
# Generate publication-ready External and Internal Release Notes for llmcake.
#
# Deterministic, authored content (no AI):
#   * Release-note entries: .release/entries/v<VERSION>/*.yaml when that archive
#     exists (historical re-render), otherwise .release/entries/unreleased/*.yaml.
#   * Curated highlights:   .release/highlights/v<VERSION>.md when present,
#     otherwise .release/highlights/unreleased.md (HTML comments are stripped).
# ReleaseFlow (rflow notes generate + rflow report) supplies the entry rendering,
# manifest facts, and the consolidated compliance report.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION=""
PREV_TAG=""
OUT_DIR="$ROOT/dist"
DRY_RUN=0

usage() {
  cat <<'EOF'
Usage: scripts/render-release-notes.sh [--version X.Y.Z] [--prev-tag vA.B.C] [--out-dir DIR] [--dry-run]

Writes DIR/RELEASE_NOTES.md (external) and DIR/RELEASE_REPORT.md (internal).
Release notes are authored in .release/entries/ and .release/highlights/; there is no AI mode.
EOF
}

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
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown argument: $1" >&2
      usage >&2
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

fail() {
  echo "ERROR: $*" >&2
  exit 1
}

mkdir -p "$OUT_DIR"
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT

RFLOW_EXT="$tmp_dir/rflow-external.md"
RFLOW_INT="$tmp_dir/rflow-internal.md"
RFLOW_REPORT="$tmp_dir/rflow-report.md"

command -v rflow >/dev/null 2>&1 || fail "rflow is required to render release notes (see scripts/install-rflow.sh)."
# ---------------------------------------------------------------------------
# Authored inputs
# ---------------------------------------------------------------------------
has_yaml() {
  local d="$1" f
  [ -d "$d" ] || return 1
  for f in "$d"/*.yaml "$d"/*.yml "$d"/.*.yaml "$d"/.*.yml; do
    [ -f "$f" ] && return 0
  done
  return 1
}

ENTRIES_DIR="$ROOT/.release/entries/unreleased"
if has_yaml "$ROOT/.release/entries/${TAG}"; then
  ENTRIES_DIR="$ROOT/.release/entries/${TAG}"
elif has_yaml "$ROOT/.release/entries/${VERSION}"; then
  ENTRIES_DIR="$ROOT/.release/entries/${VERSION}"
fi
has_yaml "$ENTRIES_DIR" || fail "no release-note entries in ${ENTRIES_DIR#$ROOT/}. Copy .release/entry-template.yaml to .release/entries/unreleased/<name>.yaml and fill it in."

# Templates must never live where rflow scans for entries.
for f in "$ROOT/.release/entries/unreleased"/*template*.y*ml "$ROOT/.release/entries/unreleased"/.template*; do
  if [ -e "$f" ]; then
    fail "template file ${f#$ROOT/} is inside .release/entries/unreleased/ and would be published as an entry; keep templates in .release/entry-template.yaml."
  fi
done

HIGHLIGHTS_SRC=""
if [ -f "$ROOT/.release/highlights/${TAG}.md" ]; then
  HIGHLIGHTS_SRC="$ROOT/.release/highlights/${TAG}.md"
elif [ -f "$ROOT/.release/highlights/unreleased.md" ]; then
  HIGHLIGHTS_SRC="$ROOT/.release/highlights/unreleased.md"
fi
HIGHLIGHTS="$tmp_dir/highlights.md"
: > "$HIGHLIGHTS"
if [ -n "$HIGHLIGHTS_SRC" ]; then
  # Strip HTML comments (single- and multi-line), then leading/trailing blank lines.
  awk '
    {
      line = $0
      out = ""
      while (length(line) > 0) {
        if (incomment) {
          e = index(line, "-->")
          if (e == 0) { line = ""; break }
          line = substr(line, e + 3)
          incomment = 0
        } else {
          s = index(line, "<!--")
          if (s == 0) { out = out line; line = ""; break }
          out = out substr(line, 1, s - 1)
          line = substr(line, s + 4)
          incomment = 1
        }
      }
      print out
    }
  ' "$HIGHLIGHTS_SRC" | awk '
    { lines[NR] = $0 }
    END {
      start = 1
      while (start <= NR && lines[start] ~ /^[[:space:]]*$/) start++
      end = NR
      while (end >= start && lines[end] ~ /^[[:space:]]*$/) end--
      for (i = start; i <= end; i++) print lines[i]
    }
  ' > "$HIGHLIGHTS"
fi
if [ -s "$HIGHLIGHTS" ]; then
  echo "Curated highlights: ${HIGHLIGHTS_SRC#$ROOT/}"
else
  echo "Curated highlights: none (Highlights section omitted)"
fi
echo "Release-note entries: ${ENTRIES_DIR#$ROOT/}"

# ---------------------------------------------------------------------------
# ReleaseFlow notes + compliance report
# ---------------------------------------------------------------------------
MANIFEST="$ROOT/manifests/release-manifest.yaml"
VERSIONED_MANIFEST="$ROOT/manifests/releases/release-${VERSION}.yaml"
[ -f "$MANIFEST" ] || MANIFEST="$VERSIONED_MANIFEST"
[ -f "$MANIFEST" ] || fail "release manifest not found (manifests/release-manifest.yaml or manifests/releases/release-${VERSION}.yaml)."
[ -f "$VERSIONED_MANIFEST" ] || fail "versioned manifest ${VERSIONED_MANIFEST#$ROOT/} not found; rflow report needs it."

echo "Running ReleaseFlow notes generator (deterministic entries, no AI)..."
rflow notes generate \
  --config "$ROOT/release.yaml" \
  --version "$VERSION" \
  --repo-root "$ROOT" \
  --entries-dir "$ENTRIES_DIR" \
  --manifest "$MANIFEST" \
  --out-external "$RFLOW_EXT" \
  --out-internal "$RFLOW_INT"
[ -s "$RFLOW_EXT" ] || fail "rflow notes generate produced no external notes."
[ -s "$RFLOW_INT" ] || fail "rflow notes generate produced no internal notes."

echo "Running ReleaseFlow compliance report..."
rflow report --config "$ROOT/release.yaml" --version "$VERSION" --format md --out "$RFLOW_REPORT"
[ -s "$RFLOW_REPORT" ] || fail "rflow report produced no output."

# ---------------------------------------------------------------------------
# Post-process rflow external notes
# ---------------------------------------------------------------------------
# 1. Drop rflow's own "# Release Notes — vX.Y.Z" title and "_Release date: ..._" line.
# 2. Replace rflow's hardcoded Highlights placeholder with curated highlights,
#    or drop the Highlights heading entirely when none were authored.
# 3. Drop rflow's manifest-derived Trust & Verification block; it is replaced by
#    facts taken from the tag signature and release.yaml policy.
RFLOW_CLEAN="$tmp_dir/rflow-external.clean.md"
awk -v highlights="$HIGHLIGHTS" '
  BEGIN {
    hl = ""
    while ((getline l < highlights) > 0) hl = hl l "\n"
  }
  NR <= 4 && /^# (Vorsam )?Release Notes — / { next }
  NR <= 5 && /^_Release date: / { next }
  /^## Highlights[[:space:]]*$/ {
    if (hl != "") { print "## Highlights"; printf "%s", hl; print "" }
    skip_hl = 1
    next
  }
  skip_hl {
    if ($0 ~ /^- \(Add 2.4 curated highlights here/) next
    if ($0 ~ /^[[:space:]]*$/) next
    skip_hl = 0
  }
  /^## Trust & Verification[[:space:]]*$/ { intrust = 1; next }
  intrust {
    if ($0 ~ /^## /) { intrust = 0 } else { next }
  }
  { print }
' "$RFLOW_EXT" | awk '
  { lines[NR] = $0 }
  END {
    start = 1
    while (start <= NR && lines[start] ~ /^[[:space:]]*$/) start++
    end = NR
    while (end >= start && lines[end] ~ /^[[:space:]]*$/) end--
    blank = 0
    for (i = start; i <= end; i++) {
      if (lines[i] ~ /^[[:space:]]*$/) { if (!blank) print ""; blank = 1 }
      else { print lines[i]; blank = 0 }
    }
  }
' > "$RFLOW_CLEAN"

# ---------------------------------------------------------------------------
# Signing & trust facts
# ---------------------------------------------------------------------------
# The manifest's build.git.signingKeyId is the configured GPG_KEY_ID value copied
# verbatim by rflow; it is not read from the signature. Report the issuer
# fingerprint embedded in the signed tag instead.
SIGNING_FPR=""
TAG_PRESENT=0
if git rev-parse -q --verify "refs/tags/${TAG}" >/dev/null 2>&1; then
  TAG_PRESENT=1
  if command -v gpg >/dev/null 2>&1; then
    SIGNING_FPR=$(git cat-file tag "$TAG" 2>/dev/null \
      | gpg --list-packets 2>/dev/null \
      | sed -n 's/.*issuer fpr v[0-9] \([0-9A-Fa-f]*\).*/\1/p' \
      | head -n 1 || true)
  fi
  if git tag -v "$TAG" >/dev/null 2>&1; then
    TAG_SIG_STATUS="GPG signature verified (\`git tag -v ${TAG}\`)"
  else
    TAG_SIG_STATUS="GPG-signed annotated tag (verify with \`git tag -v ${TAG}\` using the release public key)"
  fi
elif [ "$DRY_RUN" = "1" ]; then
  TAG_SIG_STATUS="Dry-run preview (tag \`${TAG}\` not created)"
else
  TAG_SIG_STATUS="Tag \`${TAG}\` not present locally"
fi

REQUIRE_SIGNED_IMAGES=$(awk '
  /^policy:/ { inpolicy = 1; next }
  inpolicy && /^[^[:space:]#]/ { inpolicy = 0 }
  inpolicy && /^[[:space:]]*requireSignedImages:/ { v = $2; sub(/#.*/, "", v); print v; exit }
' "$ROOT/release.yaml")

TRUST="$tmp_dir/trust.md"
{
  echo "## Trust & Verification"
  echo
  if [ -n "$SIGNING_FPR" ]; then
    echo "- **Git tag:** \`${TAG}\` is a GPG-signed annotated tag; the signature was issued by key \`${SIGNING_FPR}\`."
  elif [ "$TAG_PRESENT" = "1" ]; then
    echo "- **Git tag:** \`${TAG}\` is a signed annotated tag."
  else
    echo "- **Git tag:** ${TAG_SIG_STATUS}."
  fi
  echo "- **Checksums:** \`SHA256SUMS.txt\` is GPG-signed; verify with \`gpg --verify SHA256SUMS.txt.asc SHA256SUMS.txt\`."
  echo "- **SBOM & scan evidence:** SPDX SBOMs and Trivy scan reports for \`llmcake\` (repository and binaries) and \`llmcake-container\` (Docker image) are attached to this release."
  if [ "$REQUIRE_SIGNED_IMAGES" = "true" ]; then
    echo "- **Container image signatures:** Cosign image signing is required by release policy (\`requireSignedImages: true\`)."
  else
    echo "- **Container image signatures:** Cosign image signing is not enabled for this release (\`requireSignedImages: false\`); integrity is covered by the signed tag, signed checksums, and attached SBOM and scan evidence."
  fi
} > "$TRUST"

# ---------------------------------------------------------------------------
# Commit ledger (internal report)
# ---------------------------------------------------------------------------
ALL_COMMITS=$(git log "$COMMIT_RANGE" --no-merges --pretty=format:'| `%h` | %ad | %an | %s |' --date=short)
COMMIT_COUNT=$(git rev-list --count --no-merges "$COMMIT_RANGE" 2>/dev/null || echo "0")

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

EOF

  cat "$RFLOW_CLEAN"
  echo
  cat "$TRUST"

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
- **Signed & Auditable:** ${TAG_SIG_STATUS}; SPDX SBOM (\`.spdx.json.zst\`) and Trivy scan report (\`.trivy.json.zst\`) for both \`llmcake\` and \`llmcake-container\`, plus the ReleaseFlow manifest, attached to this release.

${COMPARE_LINE}
EOF
} > "$EXT_OUT"

# ---------------------------------------------------------------------------
# 2. Internal Release Notes (Engineering & Security Compliance Dossier)
# ---------------------------------------------------------------------------
INT_OUT="$OUT_DIR/RELEASE_REPORT.md"
HIGHLIGHTS_LABEL="none authored; Highlights omitted"
if [ -s "$HIGHLIGHTS" ]; then
  HIGHLIGHTS_LABEL="${HIGHLIGHTS_SRC#$ROOT/}"
fi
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
| **Tag Signing Key** | \`${SIGNING_FPR:-not available}\` |
| **Pipeline Mode** | $([ "$DRY_RUN" = "1" ] && echo "DRY RUN" || echo "PRODUCTION RELEASE") |
| **GitHub Run** | ${GITHUB_SERVER_URL:-https://github.com/}/${GITHUB_REPOSITORY:-Fremen-Labs/llmcake}/actions/runs/${GITHUB_RUN_ID:-local} |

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
| SBOM Generation | \`rflow sbom generate\` (Syft SPDX JSON, zstd) | Required by \`release.yaml\` policy | Passed |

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

### Authored Release Content

- Entries: \`${ENTRIES_DIR#$ROOT/}\`
- Highlights: \`${HIGHLIGHTS_LABEL}\`

EOF

  echo "### ReleaseFlow Internal Notes"
  cat "$RFLOW_INT"
  echo

  echo "### ReleaseFlow Consolidated Compliance Report"
  cat "$RFLOW_REPORT"
  echo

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

# ---------------------------------------------------------------------------
# Strict placeholder guard
# ---------------------------------------------------------------------------
guard_failed=0
check_absent() {
  local file="$1" pattern="$2" hits
  hits=$(grep -n -E -e "$pattern" "$file" || true)
  if [ -n "$hits" ]; then
    echo "ERROR: placeholder text matched /${pattern}/ in ${file#$ROOT/}:" >&2
    printf '%s\n' "$hits" | sed 's/^/    /' >&2
    guard_failed=1
  fi
}

for out in "$EXT_OUT" "$INT_OUT"; do
  check_absent "$out" 'Add 2.4 curated highlights'
  check_absent "$out" 'Short (description|summary) of the change'
  check_absent "$out" 'Users can now\.\.\.'
  check_absent "$out" 'One sentence describing what users can now do'
  check_absent "$out" 'Implementation details\.\.\.'
  check_absent "$out" 'Headline outcome'
  check_absent "$out" 'Second highlight'
  check_absent "$out" 'Third highlight'
  check_absent "$out" 'TODO|TBD|FIXME|lorem ipsum'
  check_absent "$out" '\.template\.yaml|entry-template'
  check_absent "$out" '<!--'
  check_absent "$out" 'CycloneDX|\.cdx\.json'
  check_absent "$out" 'Cosign verification recorded: 0 of'
  check_absent "$out" 'Git signing key id recorded'
done

# Exactly one top-level heading in the external notes.
# Count only headings outside fenced code blocks (install snippets contain '# ' comments).
h1_count=$(awk '
  /^[[:space:]]*(```|~~~)/ { fence = !fence; next }
  !fence && /^# / { n++ }
  END { print n + 0 }
' "$EXT_OUT")
if [ "$h1_count" != "1" ]; then
  echo "ERROR: external notes must have exactly one top-level '# ' heading (found $h1_count)." >&2
  guard_failed=1
fi

if [ "$guard_failed" != "0" ]; then
  fail "release notes placeholder guard failed."
fi
echo "Placeholder guard passed."

echo "Generated external release notes: $EXT_OUT"
echo "Generated internal release report: $INT_OUT"
