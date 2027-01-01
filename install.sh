#!/bin/sh
# Installs the komence CLI on macOS or Linux, for the person who runs it, without sudo.
#   KOMENCE_VERSION=1.0.0 KOMENCE_BIN=~/.local/bin sh install.sh
set -eu
releases=${KOMENCE_RELEASES:-https://github.com/komence/komence-cli/releases}
folder=${KOMENCE_BIN:-$HOME/.local/bin}
# The script changes folder below.
case $folder in /*) ;; *) folder=$PWD/$folder ;; esac

case $(uname -s) in
  Darwin) system=darwin ;;
  Linux) system=linux ;;
  *) echo "This script is for macOS and Linux. For Windows, download the file from $releases" >&2; exit 1 ;;
esac
case $(uname -m) in
  x86_64 | amd64) processor=amd64 ;;
  arm64 | aarch64) processor=arm64 ;;
  *) echo "No file for this processor: $(uname -m)" >&2; exit 1 ;;
esac

place=$releases/latest/download
[ -n "${KOMENCE_VERSION:-}" ] && place=$releases/download/v$KOMENCE_VERSION
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
curl -fsSL --proto-redir '=https' "$place/SHA256SUMS" -o "$work/SHA256SUMS"
file=$(awk '{print $2}' "$work/SHA256SUMS" | grep "^komence_.*_${system}_${processor}$" || true)
[ -n "$file" ] || { echo "This release has no file for $system $processor" >&2; exit 1; }
curl -fsSL --proto-redir '=https' "$place/$file" -o "$work/$file"

cd "$work"
grep " $file\$" SHA256SUMS > expected
if command -v sha256sum >/dev/null; then sha256sum -c expected >/dev/null; else shasum -a 256 -c expected >/dev/null; fi ||
  { echo "The download does not match its checksum: nothing was installed" >&2; exit 1; }
mkdir -p "$folder"
chmod 755 "$file"
mv "$file" "$folder/komence"
"$folder/komence" version
case ":$PATH:" in *":$folder:"*) ;; *) echo "Add $folder to your PATH to run komence from anywhere." ;; esac
