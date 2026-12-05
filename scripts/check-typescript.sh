#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

count=0
for golden in "$root"/testdata/*/output.ts.golden; do
  name="$(basename "$(dirname "$golden")")"
  out="$tmp/$name"
  mkdir -p "$out"
  cp "$golden" "$out/index.ts"
  count=$((count + 1))
done
if [ "$count" -eq 0 ]; then
  echo "no golden files found"
  exit 0
fi

if command -v tsc >/dev/null 2>&1; then
  for d in "$tmp"/*/; do
    (cd "$d" && tsc --noEmit --target ES2020 --strict --skipLibCheck index.ts)
  done
  echo "TypeScript check passed"
  exit 0
fi

if command -v npx >/dev/null 2>&1 && command -v node >/dev/null 2>&1; then
  for d in "$tmp"/*/; do
    (cd "$d" && npx --yes -p typescript tsc --noEmit --target ES2020 --strict --skipLibCheck index.ts)
  done
  echo "TypeScript check passed"
  exit 0
fi

echo "TypeScript compiler unavailable, skipping"
exit 0
