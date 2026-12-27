#!/usr/bin/env bash
# Build the universal (Apple silicon and Intel) macmix binary for a release.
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

# The oldest macOS that Go 1.26 supports. Without it the binary only runs on
# the build machine's macOS version or later.
min_macos=12.0

mkdir -p "$outdir"
outdir="$(cd "$outdir" && pwd)"
cd "$(dirname "${BASH_SOURCE[0]}")/.."

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

for arch in arm64 amd64; do
  # Flags rather than MACOSX_DEPLOYMENT_TARGET: Go's build cache tracks them.
  # The -Werror flag rejects calls that need a newer macOS than min_macos.
  GOOS=darwin GOARCH="$arch" CGO_ENABLED=1 \
    CGO_CFLAGS="-O2 -mmacosx-version-min=$min_macos -Werror=unguarded-availability" \
    CGO_LDFLAGS="-mmacosx-version-min=$min_macos" \
    go build -trimpath -ldflags "-s -w -X main.version=v$version" \
    -o "$work/$arch" ./cmd/macmix

  got="$(otool -l "$work/$arch" | awk '$1 == "minos" {print $2}')"
  if [ "$got" != "$min_macos" ]; then
    echo "$arch: minimum macOS is ${got:-unknown}, want $min_macos" >&2
    exit 1
  fi
done

lipo -create -output "$outdir/macmix" "$work/arm64" "$work/amd64"

got="$("$outdir/macmix" --version)"
if [ "$got" != "macmix v$version" ]; then
  echo "unexpected version output: $got" >&2
  exit 1
fi
echo "built $outdir/macmix ($got, universal, macOS $min_macos or later)"
