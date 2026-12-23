#!/usr/bin/env bash
# Builds the command line tools for every supported system.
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
	mkdir "$work/$name"
	extension=
	if [ "$os" = windows ]; then extension=.exe; fi
	for command in anonimiza anonimiza-proxy; do
		CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w" \
			-o "$work/$name/$command$extension" "./cmd/$command"
		# The version in the executable must be the one of the commit, without "+dirty".
		if ! go version -m "$work/$name/$command$extension" | grep 'vcs.modified=false' >/dev/null; then
			echo "$name/$command: not built from a clean commit" >&2
			exit 1
		fi
	done
	cp LICENSE README.md README.pt-BR.md "$work/$name/"
	if [ "$os" = windows ]; then
		(cd "$work" && zip -qr "$out/$name.zip" "$name")
	else
		tar -C "$work" -czf "$out/$name.tar.gz" "$name"
	fi
done
(cd "$out" && sha256sum anonimiza_* > checksums.txt)
