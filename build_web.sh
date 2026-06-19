#!/usr/bin/env bash
# Builds the WebAssembly version into ./web (game.wasm + wasm_exec.js).
# Serve that folder over HTTP, e.g.:  (cd web && python3 -m http.server 8080)
set -euo pipefail

cd "$(dirname "$0")"

GOROOT="$(go env GOROOT)"

cat "$GOROOT/lib/wasm/wasm_exec.js" > web/wasm_exec.js

GOOS=js GOARCH=wasm go build -o web/game.wasm .

wasm-opt -Os --no-validation --enable-bulk-memory --strip-debug web/game.wasm -o web/game.wasm

rm -f web.zip
zip -9r web.zip web
