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
  git -C "$repo" config tag.gpgsign false
  git -C "$repo" config tag.forceSignAnnotated false
  printf 'module example.test/control\n\ngo 1.27\n' >"$repo/go.mod"
  printf 'package main\n\nfunc main() {}\n' >"$repo/$COMMAND"
}

event=''
mode=()

run_check() {
  (cd "$1" && GITHUB_EVENT_NAME=$event bash "$ROOT/scripts/check-control-version.sh" "${mode[@]}" "$2") >"$WORK/output" 2>&1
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

history="$WORK/history"
new_repo "$history"
printf '[]' >"$history/$VERSIONS"
commit "$history" "empty list" >/dev/null
accepts "$history" HEAD "empty list at the only commit"
first=$(source_hash)
printf '[%s]' "$(entry "$first" 1)" >"$history/$VERSIONS"
listed=$(commit "$history" "first version")

printf 'package main\n\nfunc main() { println() }\n' >"$history/$COMMAND"
refuses "$history" "$listed" "changed source in the history" 'append a versions.json entry above version 1'
second=$(grep -o 'sha256:[0-9a-f]\{64\}' "$WORK/output")
printf '[%s]' "$(entry "$second" 1)" >"$history/$VERSIONS"
rewritten=$(commit "$history" "rewrite the first version")
refuses "$history" "$listed" "push that rewrites an entry" 'changes or removes an entry'
grep -Fq 'append a new version' "$WORK/output" || fail 'the refused rewrite names no way out'
refuses "$history" HEAD "scheduled run of the rewriting commit" 'changes or removes an entry'
printf 'note\n' >"$history/note"
later=$(commit "$history" "unrelated change")
refuses "$history" "$rewritten" "push after the rewrite" 'changes or removes an entry'
printf '[%s,%s]' "$(entry "$first" 1)" "$(entry "$second" 2)" >"$history/$VERSIONS"
accepts "$history" "$later" "push that restores the entry"

git -C "$history" checkout -q -- "$VERSIONS"
git -C "$history" checkout -q -B released "$listed"
git -C "$history" tag v0.1.0
printf '[]' >"$history/$VERSIONS"
commit "$history" "emptied list" >/dev/null
printf 'note\n' >"$history/note"
emptied=$(commit "$history" "unrelated change")
refuses "$history" "$emptied" "released entry gone from the base" 'changes or removes an entry'
git clone -q --depth 1 "file://$history" "$WORK/shallow"
refuses "$WORK/shallow" HEAD "shallow clone" 'full history'

with_source() {
  printf 'package main\n\nfunc main() { println("%s") }\n' "$2" >"$1/$COMMAND"
}

hash_of() {
  with_source "$1" "$2"
  run_check "$1" HEAD || true
  grep -o 'sha256:[0-9a-f]\{64\}' "$WORK/output" | head -n 1
}

pushed="$WORK/pushed"
new_repo "$pushed"
printf '[]' >"$pushed/$VERSIONS"
commit "$pushed" "empty list" >/dev/null
accepts "$pushed" HEAD "empty list"
one=$(source_hash)
printf '[%s]' "$(entry "$one" 1)" >"$pushed/$VERSIONS"
base=$(commit "$pushed" "first version")
two=$(hash_of "$pushed" two)
three=$(hash_of "$pushed" three)

git -C "$pushed" checkout -q -f -B amended "$base"
with_source "$pushed" two
printf '[%s,%s]' "$(entry "$one" 1)" "$(entry "$two" 2)" >"$pushed/$VERSIONS"
commit "$pushed" "second version" >/dev/null
with_source "$pushed" three
printf '[%s,%s]' "$(entry "$one" 1)" "$(entry "$three" 2)" >"$pushed/$VERSIONS"
commit "$pushed" "amend the second version" >/dev/null
accepts "$pushed" "$base" "branch that amends its own entry"
event=push
refuses "$pushed" "$base" "push of commits that amend an entry" 'changes or removes an entry'
git -C "$pushed" checkout -q main
git -C "$pushed" merge -q --no-ff -m "test: land" amended
accepts "$pushed" "$base" "push of a merge of that branch"
event=''

git -C "$pushed" checkout -q -f -B forked "$base"
with_source "$pushed" two
printf '[%s,%s]' "$(entry "$one" 1)" "$(entry "$two" 2)" >"$pushed/$VERSIONS"
commit "$pushed" "version on the branch" >/dev/null
git -C "$pushed" checkout -q -B moved "$base"
with_source "$pushed" three
printf '[%s,%s]' "$(entry "$one" 1)" "$(entry "$three" 2)" >"$pushed/$VERSIONS"
moved=$(commit "$pushed" "version on main")
git -C "$pushed" checkout -q forked
git -C "$pushed" merge -q --no-ff -X theirs -m "test: merge main" moved
accepts "$pushed" "$moved" "dispatch of a branch that merged main"
mode=(--landing)
refuses "$pushed" "$moved" "landing a head that leaves main's first-parent history" 'first-parent'
mode=()
event=push
refuses "$pushed" "$moved" "fast-forward push through a branch that merged main" 'changes or removes an entry'
event=''
git -C "$pushed" checkout -q moved
git -C "$pushed" merge -q --no-ff -m "test: land" forked
mode=(--landing)
accepts "$pushed" "$moved" "landing with a merge commit on main"

git -C "$pushed" checkout -q -f -B train "$base"
git -C "$pushed" checkout -q -B first-car "$base"
with_source "$pushed" two
printf '[%s,%s]' "$(entry "$one" 1)" "$(entry "$two" 2)" >"$pushed/$VERSIONS"
commit "$pushed" "version of the first branch" >/dev/null
git -C "$pushed" checkout -q -B second-car "$base"
with_source "$pushed" three
printf '[%s,%s]' "$(entry "$one" 1)" "$(entry "$three" 2)" >"$pushed/$VERSIONS"
commit "$pushed" "version of the second branch" >/dev/null
git -C "$pushed" checkout -q train
git -C "$pushed" merge -q --no-ff -m "test: land the first" first-car
git -C "$pushed" merge -q --no-ff -X theirs -m "test: land the second" second-car
refuses "$pushed" "$base" "train that replaces the version of an earlier car" 'changes or removes an entry'
mode=()

printf 'check-control-version-test: passed\n'
