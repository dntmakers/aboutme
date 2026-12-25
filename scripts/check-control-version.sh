#!/usr/bin/env bash

set -Eeuo pipefail

fail() {
  printf 'control version check: %s\n' "$*" >&2
  exit 1
}

[ "$#" -eq 1 ] || fail 'usage: check-control-version.sh <base-commit>'
tool=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
tree=$(git rev-parse --show-toplevel) || fail 'not inside a Git checkout'
base=$(git rev-parse --verify --quiet "$1^{commit}") || fail "base is not a commit: $1"
versions=deploy/vn/pull/control/versions.json
work=$(mktemp -d "${TMPDIR:-/tmp}/aboutme-control-base.XXXXXX")
trap 'rm -rf -- "$work"' EXIT

entry=$(git -C "$tree" ls-tree --name-only "$base" -- "$versions") || fail 'could not read the base tree'
if [ -n "$entry" ]; then
  git -C "$tree" show "$base:$versions" >"$work/base.json" || fail 'could not read the base version list'
else
  printf '[]' >"$work/base.json"
fi

cd "$tool"
env -u GOOS -u GOARCH GOWORK=off go run ./deploy/vn/pull/internal/sourcehash/check \
  -root "$tree" -base "$work/base.json"
