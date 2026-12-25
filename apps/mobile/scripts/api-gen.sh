#!/usr/bin/env bash
set -Eeuo pipefail

out="${1:-}"
if [ -z "$out" ]; then
  echo "usage: $(basename "$0") <output-directory>" >&2
  exit 2
fi

mobile_root="$(cd "$(dirname "$0")/.." && pwd)"
repo_root="$(cd "$mobile_root/../.." && pwd)"

if [ ! -d "$repo_root/node_modules/yaml" ]; then
  echo "api-gen: run 'pnpm install --frozen-lockfile' at the repository root" >&2
  exit 1
fi

exec node "$mobile_root/scripts/openapi-dart/main.mjs" "$out"
