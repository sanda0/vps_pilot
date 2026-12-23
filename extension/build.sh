#!/bin/sh
# Packs the Claude Desktop extension:
#   extension/build.sh VERSION OUTPUT.mcpb
# VERSION is a release tag, or anything else for a development build.
set -eu

# Checks the manifest and packs. Pinned: it runs in the release workflow.
MCPB="@anthropic-ai/mcpb@2.1.2"

version="${1#v}"
case "$version" in
[0-9]*.[0-9]*.[0-9]*) ;;
*) version="0.0.0" ;;
esac
out="$(realpath -m "$2")"
here="$(cd "$(dirname "$0")" && pwd)"

stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/server"
cp "$here/icon.png" "$here/../LICENSE" "$stage/"
cp "$here/server/index.js" "$stage/server/"
sed "s/\"version\": \"0.0.0\"/\"version\": \"$version\"/" "$here/manifest.json" > "$stage/manifest.json"

mkdir -p "$(dirname "$out")"
npx --yes "$MCPB" pack "$stage" "$out"
