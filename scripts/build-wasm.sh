#!/bin/sh
# Compile the Go praise matcher + anti-gaming engine AND the lazily-loaded
# Cartridge Arcade engine to WebAssembly under web/public/wasm/.
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$root"

out_dir="web/public/wasm"
mkdir -p "$out_dir"

goroot=$(go env GOROOT)
wasm_exec=""
for candidate in "$goroot/lib/wasm/wasm_exec.js" "$goroot/misc/wasm/wasm_exec.js"; do
  if [ -f "$candidate" ]; then
    wasm_exec="$candidate"
    break
  fi
done
if [ -z "$wasm_exec" ]; then
  echo "error: wasm_exec.js not found under GOROOT ($goroot)" >&2
  exit 1
fi

rm -f "$out_dir/wasm_exec.js"
cp "$wasm_exec" "$out_dir/wasm_exec.js"
chmod 0644 "$out_dir/wasm_exec.js"

GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$out_dir/llmcake.wasm" ./cmd/llmcake-wasm
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$out_dir/arcade.wasm" ./cmd/llmcake-arcade-wasm
ls -lh "$out_dir/llmcake.wasm" "$out_dir/arcade.wasm" "$out_dir/wasm_exec.js"
