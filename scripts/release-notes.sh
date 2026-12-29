#!/usr/bin/env bash
# Print one version's section of CHANGELOG.md, without its heading.
#
#   scripts/release-notes.sh VERSION
#
# VERSION has no leading "v". Fails if the section is missing or empty, so
# .github/workflows/release.yml stops before it builds anything.
set -euo pipefail

if [ $# -ne 1 ]; then
  echo "usage: $0 VERSION" >&2
  exit 2
fi
version="$1"
cd "$(dirname "${BASH_SOURCE[0]}")/.."

# Command substitution drops the blank lines at the end, awk those at the start.
notes="$(awk -v version="$version" '
  /^## / { found = ($2 == version); next }
  found && (started || NF) { started = 1; print }
' CHANGELOG.md)"
if [ -z "$notes" ]; then
  echo "CHANGELOG.md has no notes for $version" >&2
  exit 1
fi
printf '%s\n' "$notes"
