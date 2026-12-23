#!/usr/bin/env bash
# Builds the website. Usage: .github/site.sh <output directory>
set -euo pipefail

mkdir -p "$1"
cp -r site/public/. "$1/"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$1/"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$1/anonimiza.wasm" ./site
chmod a+r "$1/anonimiza.wasm"
