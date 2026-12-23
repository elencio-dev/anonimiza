#!/usr/bin/env bash
# Builds the website. Usage: .github/site.sh <output directory>
# Requires: pip install -r site/requirements.txt
set -euo pipefail
cd "$(dirname "$0")/.."

export NO_MKDOCS_2_WARNING=1 # Zensical, the successor, reads the same files
mkdir -p "$1"
out=$(cd "$1" && pwd)
mkdocs build --quiet --strict --clean -f site/mkdocs.yml -d "$out"
mkdocs build --quiet --strict --clean -f site/mkdocs.pt-BR.yml -d "$out/pt-BR"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out/anonimiza.wasm" ./site
chmod a+r "$out/anonimiza.wasm"
