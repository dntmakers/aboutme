#!/usr/bin/env bash
set -Eeuo pipefail
command -v python3 >/dev/null || {
  printf 'run-owned: refused: python3 is required\n' >&2
  exit 125
}
exec "$(command -v python3)" -B "$(dirname "${BASH_SOURCE[0]}")/lib/run-owned.py" "$@"
