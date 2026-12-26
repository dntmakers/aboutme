#!/usr/bin/env bash

set -Eeuo pipefail

fail() {
  printf 'control version check: %s\n' "$*" >&2
  exit 1
}

landing=false
if [ "${1:-}" = --landing ]; then
  landing=true
  shift
fi
[ "$#" -eq 1 ] || fail 'usage: check-control-version.sh [--landing] <base-commit>'
tool=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
tree=$(git rev-parse --show-toplevel) || fail 'not inside a Git checkout'
base=$(git rev-parse --verify --quiet "$1^{commit}") || fail "base is not a commit: $1; fetch it, for example with git fetch origin main"

if "$landing" && ! git rev-list --first-parent HEAD | grep -x "$base" >/dev/null; then
  fail "$1 is not on the first-parent history of HEAD; run this on a --no-ff merge of the branch into $1"
fi

compare() {
  (cd "$tool" && env -u GOOS -u GOARCH GOWORK=off go run ./deploy/vn/pull/internal/sourcehash/check \
    -root "$tree" -base "$1")
}

compare "$base"
# GitHub Actions names the triggering event in GITHUB_EVENT_NAME (GitHub Actions variables reference).
if "$landing" || [ "${GITHUB_EVENT_NAME:-}" = push ]; then
  compare "$(git rev-parse HEAD)"
fi
