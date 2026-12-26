#!/usr/bin/env bash
# Cross-compile deterministic static llmcake binaries and generate SHA-256 checksums.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="${1:-$(tr -d '[:space:]' < .version 2>/dev/null || echo 0.0.0)}"
VERSION="${VERSION#v}"
TAG="v${VERSION}"
OUT_DIR="${OUT_DIR:-$ROOT/dist}"

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"

if [ ! -d web/dist ] || [ ! -f web/dist/index.html ]; then
  echo "Assembling web assets into web/dist..."
  sh scripts/assemble-web.sh
fi

TARGETS=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
)

export CGO_ENABLED=0
LDFLAGS="-s -w -X main.version=${TAG}"

for target in "${TARGETS[@]}"; do
  GOOS="${target%/*}"
  GOARCH="${target#*/}"
  EXT=""
  if [ "$GOOS" = "windows" ]; then
    EXT=".exe"
  fi

  stage=$(mktemp -d)
  bin_name="llmcake${EXT}"
  echo "Building ${GOOS}/${GOARCH} (${TAG})..."
  GOOS="$GOOS" GOARCH="$GOARCH" go build -trimpath -ldflags="$LDFLAGS" -o "$stage/$bin_name" ./cmd/llmcake
  cp README.md "$stage/"
  cp -R web/dist "$stage/web"

  archive_base="llmcake_${VERSION}_${GOOS}_${GOARCH}"
  if [ "$GOOS" = "windows" ]; then
    (cd "$stage" && zip -qr "$OUT_DIR/${archive_base}.zip" .)
  else
    tar -C "$stage" -czf "$OUT_DIR/${archive_base}.tar.gz" .
  fi
  rm -rf "$stage"
done

echo "Generating SHA256SUMS.txt..."
(
  cd "$OUT_DIR"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum llmcake_* > SHA256SUMS.txt
  else
    shasum -a 256 llmcake_* > SHA256SUMS.txt
  fi
)

if [ -n "${GPG_KEY_ID:-}" ] && command -v gpg >/dev/null 2>&1; then
  echo "Signing SHA256SUMS.txt with GPG key ${GPG_KEY_ID}..."
  if [ -n "${GPG_PASSPHRASE:-}" ]; then
    printf '%s' "$GPG_PASSPHRASE" | gpg --batch --yes --pinentry-mode loopback --passphrase-fd 0       --local-user "$GPG_KEY_ID" --armor --detach-sign --output "$OUT_DIR/SHA256SUMS.txt.asc" "$OUT_DIR/SHA256SUMS.txt"
  else
    gpg --batch --yes --local-user "$GPG_KEY_ID" --armor --detach-sign --output "$OUT_DIR/SHA256SUMS.txt.asc" "$OUT_DIR/SHA256SUMS.txt"
  fi
fi

ls -lh "$OUT_DIR"
