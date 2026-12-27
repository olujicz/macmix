#!/usr/bin/env bash
# Build the macmix binary for a release, for Apple silicon.
#
#   scripts/build-release.sh VERSION OUTDIR
#
# VERSION has no leading "v". The binary is not signed with a Developer ID;
# .github/workflows/release.yml does that.
set -euo pipefail

if [ $# -ne 2 ]; then
  echo "usage: $0 VERSION OUTDIR" >&2
  exit 2
fi
version="$1"
outdir="$2"
if [[ ! "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "invalid version: $version (want MAJOR.MINOR.PATCH, for example 1.2.3)" >&2
  exit 2
fi

# The oldest macOS that Blood's binaries run on. The README names it too.
min_macos=15.0

mkdir -p "$outdir"
outdir="$(cd "$outdir" && pwd)"
cd "$(dirname "${BASH_SOURCE[0]}")/.."

# Build a copy, so stamping the version leaves the checkout alone.
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cp -R package.blood package.lock src "$work/"
sed "s/(devel)/v$version/" src/version.blood > "$work/src/version.blood"
(cd "$work" && blood build --release -o "$outdir/macmix")

arch="$(lipo -archs "$outdir/macmix")"
if [ "$arch" != "arm64" ]; then
  echo "architecture is $arch, want arm64" >&2
  exit 1
fi
got="$(otool -l "$outdir/macmix" | awk '$1 == "minos" {print $2}')"
if [ "$got" != "$min_macos" ]; then
  echo "minimum macOS is ${got:-unknown}, want $min_macos" >&2
  exit 1
fi
got="$("$outdir/macmix" --version)"
if [ "$got" != "macmix v$version" ]; then
  echo "unexpected version output: $got" >&2
  exit 1
fi
echo "built $outdir/macmix ($got, $arch, macOS $min_macos or later)"
