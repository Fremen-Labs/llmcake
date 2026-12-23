#!/bin/sh
# Fail if the Go module or the Vue app gains a dependency outside the allowlist.
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$root"

if grep -E '^(require[[:space:]]|require \()' go.mod >/dev/null 2>&1; then
  echo "go.mod must not require third-party modules" >&2
  exit 1
fi

node --input-type=module <<'EOF'
import { readFileSync } from 'node:fs'

const pkg = JSON.parse(readFileSync('web/package.json', 'utf8'))
const deps = Object.keys(pkg.dependencies ?? {}).sort()
const dev = Object.keys(pkg.devDependencies ?? {}).sort()
const wantDeps = ['vue']
const wantDev = [
  '@eslint/js',
  '@playwright/test',
  '@vitejs/plugin-vue',
  'eslint',
  'eslint-plugin-vue',
  'vite',
]
const same = (a, b) => a.length === b.length && a.every((v, i) => v === b[i])
if (!same(deps, wantDeps) || !same(dev, wantDev)) {
  console.error('npm direct dependencies do not match the allowlist')
  console.error('dependencies', deps)
  console.error('devDependencies', dev)
  process.exit(1)
}
for (const [name, ver] of [
  ...Object.entries(pkg.dependencies ?? {}),
  ...Object.entries(pkg.devDependencies ?? {}),
]) {
  if (typeof ver !== 'string' || ver.startsWith('^') || ver.startsWith('~') || ver.includes(' ')) {
    console.error(`${name} must be an exact version, got ${ver}`)
    process.exit(1)
  }
}
EOF
