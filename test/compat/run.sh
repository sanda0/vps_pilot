#!/usr/bin/env bash
# Tests this checkout's hub and agent against a released version (default: the
# latest release), in both directions. Takes up to 90 seconds after the build,
# because it waits for a cron job to run. Needs Node 22 or later.
#   test/compat/run.sh [v0.9.1]
set -euo pipefail
cd "$(dirname "$0")/../.."

releases=https://github.com/sanda0/vps_pilot/releases
version=${1:-}
if [ -z "$version" ]; then
	latest=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest")
	version=${latest##*/}
fi
case "$(uname -m)" in
	x86_64) arch=amd64 ;;
	aarch64) arch=arm64 ;;
	*) echo "no release for $(uname -m)" >&2; exit 1 ;;
esac

old=test/compat/.releases/$version
if [ ! -d "$old" ]; then
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	curl -fsSL -o "$tmp/SHA256SUMS" "$releases/download/$version/SHA256SUMS"
	for name in vps_pilot vps-pilot-agent; do
		archive=$name-$version-linux-$arch.tar.gz
		curl -fsSL -o "$tmp/$archive" "$releases/download/$version/$archive"
		(cd "$tmp" && grep " $archive\$" SHA256SUMS | sha256sum -c --quiet -)
		mkdir -p "$tmp/out"
		tar -xzf "$tmp/$archive" -C "$tmp/out"
	done
	mkdir -p "$(dirname "$old")"
	mv "$tmp/out" "$old"
fi

new=test/compat/.releases/checkout
mkdir -p "$new" server/cmd/app/dist
[ -n "$(ls -A server/cmd/app/dist)" ] || touch server/cmd/app/dist/.gitkeep
(cd server && go build -o "../$new/vps_pilot" .)
(cd agent && cargo build)

echo "Testing this checkout against $version"
node test/compat/compat.mjs "$PWD/$old/vps_pilot" "$PWD/$old/vps-pilot-agent" \
	"$PWD/$new/vps_pilot" "$PWD/agent/target/debug/vps-pilot-agent"
