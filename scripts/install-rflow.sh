#!/usr/bin/env bash
# Install ReleaseFlow (rflow) CLI from Azure DevOps (mentat-automation/vorsam/ReleaseFlow).
# Mirrors Fremen-Labs/elastro's release workflow while keeping RFLOW_ADO_PAT out of argv and git configs.
set -euo pipefail

if command -v rflow >/dev/null 2>&1 && [ "${RFLOW_FORCE_REBUILD:-0}" != "1" ]; then
  echo "rflow already installed: $(command -v rflow)"
  rflow --json version 2>/dev/null || rflow version || true
  exit 0
fi

: "${RFLOW_ADO_PAT:?RFLOW_ADO_PAT must be set to build ReleaseFlow from Azure DevOps}"

ORG="${RFLOW_ADO_ORG:-mentat-automation}"
PROJECT="${RFLOW_ADO_PROJECT:-vorsam}"
REPO="${RFLOW_ADO_REPO:-ReleaseFlow}"
BRANCH="${RFLOW_ADO_BRANCH:-master}"
INSTALL_DIR="${RFLOW_INSTALL_DIR:-/usr/local/bin}"

tmp_dir=$(mktemp -d)
askpass="$tmp_dir/git-askpass.sh"
trap 'rm -rf "$tmp_dir"' EXIT

cat > "$askpass" <<'EOF'
#!/bin/sh
case "$1" in
  *Username*) printf '%s\n' "rflow-ci" ;;
  *Password*) printf '%s\n' "$RFLOW_ADO_PAT" ;;
  *) printf '\n' ;;
esac
EOF
chmod 0700 "$askpass"

echo "Cloning ReleaseFlow ($ORG/$PROJECT/$REPO@$BRANCH)..."
GIT_TERMINAL_PROMPT=0 GIT_ASKPASS="$askpass"   git clone --depth 1 -b "$BRANCH"   "https://dev.azure.com/$ORG/$PROJECT/_git/$REPO"   "$tmp_dir/ReleaseFlow"

echo "Building rflow from source..."
(
  cd "$tmp_dir/ReleaseFlow"
  make build
)

mkdir -p "$INSTALL_DIR"
if [ -w "$INSTALL_DIR" ]; then
  cp "$tmp_dir/ReleaseFlow/bin/rflow" "$INSTALL_DIR/rflow"
  chmod 0755 "$INSTALL_DIR/rflow"
else
  sudo cp "$tmp_dir/ReleaseFlow/bin/rflow" "$INSTALL_DIR/rflow"
  sudo chmod 0755 "$INSTALL_DIR/rflow"
fi

echo "Installed rflow to $INSTALL_DIR/rflow"
"$INSTALL_DIR/rflow" version
