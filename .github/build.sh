#!/usr/bin/env bash
# Builds the command line tool for every supported system.
# Usage: .github/build.sh <version> <empty or new output directory>
set -euo pipefail

version=$1
mkdir -p "$2"
out=$(cd "$2" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
	os=${target%/*} arch=${target#*/}
	name=anonimiza_${version#v}_${os}_${arch}
	binary=anonimiza
	[ "$os" = windows ] && binary=anonimiza.exe
	mkdir "$work/$name"
	CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w" -o "$work/$name/$binary" ./cmd/anonimiza
	cp LICENSE README.md README.pt-BR.md "$work/$name/"
	if [ "$os" = windows ]; then
		(cd "$work" && zip -qr "$out/$name.zip" "$name")
	else
		tar -C "$work" -czf "$out/$name.tar.gz" "$name"
	fi
done
(cd "$out" && sha256sum anonimiza_* > checksums.txt)
