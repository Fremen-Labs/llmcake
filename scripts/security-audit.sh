#!/usr/bin/env bash
# Reproducible hard-fail security verification harness for llmcake.
# Mirrors Fremen-Labs/elastro's security-audit.sh and enforces CRITICAL + HIGH hard failures.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

IMAGE_TAG=""
REQUIRE_ALL_TOOLS="${SECURITY_REQUIRE_ALL_TOOLS:-0}"
SCAN_GIT_HISTORY="${SECURITY_SCAN_GIT_HISTORY:-1}"

while [ "$#" -gt 0 ]; do
  case "$1" in
    --with-image)
      IMAGE_TAG="${2:?--with-image requires an image tag}"
      shift 2
      ;;
    --require-all-tools)
      REQUIRE_ALL_TOOLS=1
      shift
      ;;
    --no-git-history)
      SCAN_GIT_HISTORY=0
      shift
      ;;
    *)
      echo "Unknown argument: $1" >&2
      exit 2
      ;;
  esac
done

echo "=== llmcake Security Harness (Hard Fail: CRITICAL & HIGH) ==="
echo "Root: $ROOT"
echo

echo ">> [1/7] Dependency allowlist & zero third-party Go invariant"
sh scripts/check-deps.sh
echo

echo ">> [2/7] Forbidden json.Marshal check"
make no-marshal
echo

echo ">> [3/7] Go SAST (gosec)"
make gosec
echo

echo ">> [4/7] Go binary vulnerability scan (govulncheck)"
make vuln
echo

echo ">> [5/7] Frontend npm audit (web & site, hard fail on HIGH+)"
if [ ! -d web/node_modules ]; then
  echo "web/node_modules is missing; run 'npm ci --prefix web' first." >&2
  exit 1
fi
npm --prefix web audit --audit-level=high
if [ ! -d site/node_modules ]; then
  echo "site/node_modules is missing; run 'npm ci --prefix site' first." >&2
  exit 1
fi
npm --prefix site audit --omit=dev --audit-level=high
echo

echo ">> [6/7] Secret scanning (gitleaks)"
if command -v gitleaks >/dev/null 2>&1; then
  if [ "$SCAN_GIT_HISTORY" = "1" ] && [ -d .git ]; then
    gitleaks detect --source "$ROOT" --no-banner --redact --exit-code 1
  else
    gitleaks detect --source "$ROOT" --no-git --no-banner --redact --exit-code 1
  fi
elif [ "$REQUIRE_ALL_TOOLS" = "1" ]; then
  echo "ERROR: gitleaks is required in strict mode but not installed." >&2
  exit 1
else
  echo "WARN: gitleaks not installed locally; skipping (enforced in CI/release)."
fi
echo

echo ">> [7/7] Trivy filesystem, secret & IaC misconfig scan (CRITICAL,HIGH)"
if command -v trivy >/dev/null 2>&1; then
  trivy fs     --severity CRITICAL,HIGH     --scanners vuln,secret,misconfig     --skip-version-check     --skip-dirs "$ROOT/web/node_modules"     --skip-dirs "$ROOT/site/node_modules"     --skip-dirs "$ROOT/.tools"     --skip-dirs "$ROOT/docker-data"     --skip-dirs "$ROOT/dist"     --ignorefile "$ROOT/security/trivyignore.yaml"     --exit-code 1     "$ROOT"
elif [ "$REQUIRE_ALL_TOOLS" = "1" ]; then
  echo "ERROR: trivy is required in strict mode but not installed." >&2
  exit 1
else
  echo "WARN: trivy not installed locally; skipping (enforced in CI/release)."
fi

if [ -n "$IMAGE_TAG" ]; then
  echo
  echo ">> [Bonus] Trivy container image scan ($IMAGE_TAG, CRITICAL,HIGH)"
  if ! command -v trivy >/dev/null 2>&1; then
    echo "ERROR: trivy is required for --with-image." >&2
    exit 1
  fi
  trivy image     --severity CRITICAL,HIGH     --scanners vuln,secret,misconfig     --skip-version-check     --ignorefile "$ROOT/security/trivyignore.yaml"     --exit-code 1     "$IMAGE_TAG"
fi

echo
echo "=== Security harness passed (0 CRITICAL, 0 HIGH) ==="
