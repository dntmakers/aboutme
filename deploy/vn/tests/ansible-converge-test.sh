#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C
umask 022
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)

if [[ $(uname -s) != Linux || $(id -u) != 0 || ${GITHUB_ACTIONS:-} != true || $# != 2 ]]; then
  echo "ansible-converge-test: skipped, it overwrites /etc files on a disposable hosted runner"
  exit 0
fi
binary=$1 wheels=$2
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT

while IFS=$'\t' read -r source path owner group mode; do
  install -D -o "$owner" -g "$group" -m "$mode" "$root/deploy/vn/$source" "$path"
done < <(jq -r '.files[] | select(.converge) | [.source, .path, .owner, .group, .mode] | @tsv' \
  "$root/deploy/vn/ansible/managed.json")

# The checkout belongs to the runner user, which git refuses to read as root.
printf '[safe]\n\tdirectory = *\n' >"$work/gitconfig"
export GIT_CONFIG_GLOBAL=$work/gitconfig
state=/var/lib/aboutme-deploy
install -d -m 0700 "$state"
git init --quiet --bare --initial-branch=main "$state/source.git"
git --git-dir="$state/source.git" fetch --quiet "file://$root" HEAD:refs/heads/main
commit=$(git --git-dir="$state/source.git" rev-parse refs/heads/main)

# A new network namespace holds loopback only, as PrivateNetwork=yes does.
ABOUTME_CONVERGE_REPO=$root ABOUTME_CONVERGE_WHEELS=$wheels ABOUTME_CONVERGE_COMMIT=$commit \
  unshare --net "$binary" -test.run '^TestHosted_' -test.v | tee "$work/out"
grep -q '^--- PASS: TestHosted_ConvergesWithThePinnedToolchain' "$work/out"
echo "ansible-converge-test: ok"
