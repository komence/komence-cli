#!/bin/sh
# Builds the CLI for every system, with its checksums, in dist/. The same commit and the same
# Go give the same files.
#   scripts/build.sh 1.0.0
set -eu
version=${1:?usage: scripts/build.sh <version>}
case $version in
  *[!0-9A-Za-z.-]*) echo "This is not a version: $version" >&2; exit 2 ;;
esac
cd "$(dirname "$0")/.."
rm -rf dist
mkdir dist
for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64; do
  system=${target%/*}
  processor=${target#*/}
  file=dist/komence_${version}_${system}_${processor}
  [ "$system" = windows ] && file=$file.exe
  CGO_ENABLED=0 GOOS=$system GOARCH=$processor go build -trimpath -buildvcs=false \
    -ldflags "-s -w -X github.com/komence/komence-cli/internal/cli.Version=$version" -o "$file" ./cmd/komence
done
cd dist
sha256sum komence_* > SHA256SUMS
