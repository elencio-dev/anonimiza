#!/usr/bin/env bash
# Builds the website. Usage: .github/site.sh <output directory>
# Requires: pip install -r site/requirements.txt
set -euo pipefail
cd "$(dirname "$0")/.."

mkdir -p "$1"
out=$(cd "$1" && pwd)
rm -rf site/.build
zensical build --strict --clean -f site/mkdocs.yml
zensical build --strict --clean -f site/mkdocs.pt-BR.yml
cp -r site/.build/en/. "$out/"
mkdir -p "$out/pt-BR"
cp -r site/.build/pt-BR/. "$out/pt-BR/"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out/anonimiza.wasm" ./site
chmod a+r "$out/anonimiza.wasm"
