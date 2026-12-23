#!/usr/bin/env bash
# Checks that the packages of this system open and work.
# Usage: .github/start.sh <version> <directory with the packages>
set -euo pipefail

version=$1 packages=$2
work=$(mktemp -d)
proxy=
# Windows does not remove the current directory, nor a program that is still open.
trap 'cd /; if [ -n "$proxy" ]; then kill "$proxy" 2>/dev/null || true; fi; rm -rf "$work" || true' EXIT

case "$(uname -s)" in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) os=windows ;;
esac
case "$(uname -m)" in
arm64 | aarch64) arch=arm64 ;;
*) arch=amd64 ;;
esac
name=anonimiza_${version#v}_${os}_${arch}
if [ "$os" = windows ]; then
	# The tar of Windows reads zip files; the one of Git does not, and there is no unzip.
	"$SYSTEMROOT/System32/tar.exe" -C "$work" -xf "$packages/$name.zip"
else
	tar -C "$work" -xzf "$packages/$name.tar.gz"
fi
cd "$work/$name"

shown=$(./anonimiza -version)
echo "$shown"
./anonimiza-proxy -version
if [ "$version" != v0.0.0 ] && [[ "$shown" != "anonimiza $version ("* ]]; then
	echo "expected $version" >&2
	exit 1
fi
safe=$(echo "Cliente Zuleica Prado, CPF 529.982.247-25" | ./anonimiza -context)
if [ "${safe%$'\r'}" != "Cliente [NOME_1], CPF [CPF_1]" ]; then
	echo "unexpected result: $safe" >&2
	exit 1
fi
./anonimiza-proxy -to http://127.0.0.1:1 -listen 127.0.0.1:0 >listening.txt 2>&1 &
proxy=$!
for _ in $(seq 50); do
	if grep -q '^listening on' listening.txt; then
		echo "$name: ok"
		exit 0
	fi
	sleep 0.2
done
cat listening.txt >&2
exit 1
