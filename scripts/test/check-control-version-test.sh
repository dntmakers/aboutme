#!/usr/bin/env bash

set -Eeuo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/aboutme-control-version.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT
VERSIONS=deploy/vn/pull/control/versions.json
COMMAND=deploy/vn/pull/cmd/aboutme-deploy/main.go

fail() {
  printf 'check-control-version-test: %s\n' "$*" >&2
  exit 1
}

commit() {
  git -C "$1" add -A -- .
  git -C "$1" commit -qm "test: $2"
  git -C "$1" rev-parse HEAD
}

new_repo() {
  local repo=$1
  mkdir -p "$repo/$(dirname "$COMMAND")" "$repo/$(dirname "$VERSIONS")"
  git -C "$repo" init -q -b main
  git -C "$repo" config user.email test@example.invalid
  git -C "$repo" config user.name "control version test"
  git -C "$repo" config commit.gpgsign false
  printf 'module example.test/control\n\ngo 1.27\n' >"$repo/go.mod"
  printf 'package main\n\nfunc main() {}\n' >"$repo/$COMMAND"
}

run_check() {
  (cd "$1" && bash "$ROOT/scripts/check-control-version.sh" "$2") >"$WORK/output" 2>&1
}

accepts() {
  run_check "$1" "$2" || {
    cat "$WORK/output" >&2
    fail "refused: $3"
  }
}

refuses() {
  if run_check "$1" "$2"; then fail "accepted: $3"; fi
  grep -Fq -- "$4" "$WORK/output" || {
    cat "$WORK/output" >&2
    fail "wrong diagnostic: $3"
  }
}

source_hash() {
  sed -n 's/^control version check passed; source hash \(sha256:[0-9a-f]\{64\}\)$/\1/p' "$WORK/output"
}

entry() {
  printf '{"source_hash":"%s","version":%s}' "$1" "$2"
}

repo="$WORK/repo"
new_repo "$repo"
empty_tree=$(commit "$repo" "no version list")
printf '[]' >"$repo/$VERSIONS"
accepts "$repo" "$empty_tree" "empty list on a base without the file"
empty=$(commit "$repo" "empty list")
printf 'package main\n\nfunc main() { println() }\n' >"$repo/$COMMAND"
accepts "$repo" "$empty" "changed source while both lists are empty"
first=$(source_hash)
[ -n "$first" ] || fail 'the check did not print the source hash'

printf '[%s]' "$(entry "$first" 1)" >"$repo/$VERSIONS"
accepts "$repo" "$empty" "first entry"
listed=$(commit "$repo" "first version")

printf 'package main\n\nfunc main() { print() }\n' >"$repo/$COMMAND"
refuses "$repo" "$listed" "changed source without a new entry" 'append a versions.json entry above version 1'
second=$(grep -o 'sha256:[0-9a-f]\{64\}' "$WORK/output")
printf '[%s,%s]' "$(entry "$first" 1)" "$(entry "$second" 2)" >"$repo/$VERSIONS"
accepts "$repo" "$listed" "new entry for changed source"

printf '[%s]' "$(entry "$second" 1)" >"$repo/$VERSIONS"
refuses "$repo" "$listed" "edited entry" 'changes or removes an entry'
printf '[%s]' "$(entry "$second" 2)" >"$repo/$VERSIONS"
refuses "$repo" "$listed" "removed entry" 'changes or removes an entry'
printf '[]' >"$repo/$VERSIONS"
refuses "$repo" "$listed" "emptied list" 'changes or removes an entry'
rm "$repo/$VERSIONS"
refuses "$repo" "$listed" "deleted list" 'versions.json'
printf '[%s,%s]' "$(entry "$first" 2)" "$(entry "$second" 1)" >"$repo/$VERSIONS"
refuses "$repo" "$empty" "descending versions" 'versions.json'
printf '[]' >"$repo/$VERSIONS"
printf 'true\n' >"$repo/deploy/vn/pull/install-control.sh"
refuses "$repo" "$empty" "installer without a first entry" 'needs a first entry'
refuses "$repo" no-such-commit "unresolved base" 'not a commit'

printf 'check-control-version-test: passed\n'
