#!/usr/bin/env bash
set -euo pipefail

version="${1:?uso: $0 vX.Y.Z}"
file="CHANGELOG.md"

grep -q "^## \[$version\]" "$file" 2>/dev/null && exit 0

prev="$(git tag --sort=-v:refname | grep -vx "$version" | head -1 || true)"
range="${prev:+$prev..}$version"

{
  echo "# Changelog"
  echo
  echo "## [$version] - $(date -u +%F)"
  git log --no-merges --pretty='- %s (%h)' "$range"
  echo
  if [[ -f "$file" ]]; then tail -n +3 "$file"; fi
} > "$file.tmp"
mv "$file.tmp" "$file"
