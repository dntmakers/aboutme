#!/usr/bin/env bash
set -Eeuo pipefail

mobile_root="$(cd "$(dirname "$0")/.." && pwd)"
committed="$mobile_root/lib/api/generated"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

bash "$mobile_root/scripts/api-gen.sh" "$tmp"

if diff -r -u "$tmp" "$committed"; then
  echo "api-drift-check: generated Dart client is up to date."
  exit 0
fi

cat >&2 <<MESSAGE

api-drift-check: apps/mobile/lib/api/generated/ no longer matches its sources.
The diff above reads: '-' fresh output, '+' committed output.
Run 'make api-gen' and commit the result.
MESSAGE
exit 1
