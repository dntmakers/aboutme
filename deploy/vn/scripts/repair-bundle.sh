#!/usr/bin/env bash
set -euo pipefail
umask 077
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(cd "$here/../../.." && pwd)
# shellcheck source=deploy/vn/host/operation-repair.sh
source "$here/../host/operation-repair.sh"
# shellcheck source=provenance.sh
source "$here/provenance.sh"
# shellcheck source=deploy/vn/scripts/release-image.sh
source "$here/release-image.sh"
# shellcheck source=deploy/vn/scripts/database-check.sh
source "$here/database-check.sh"
say() { printf 'repair-bundle: %s\n' "$*" >&2; }
stop() { say "$1"; exit "${2:-1}"; }

[[ $# == 2 || $# == 3 ]] || stop 'usage: repair-bundle.sh <empty-directory> <reason> [<new-tag>]' 2
directory=$1 reason=$2 tag=${3:-}
[[ $reason =~ ^[A-Za-z0-9\ ._-]{1,200}$ ]] || stop 'the reason holds 1 to 200 letters, digits, spaces, dots, underscores or hyphens' 2
[[ -d $directory && ! -L $directory && -z $(ls -A "$directory") ]] || stop 'the bundle directory must exist and be empty'
bash "$root/scripts/release-eligibility.sh" --deploy-checkout >/dev/null || stop 'the checkout is not clean, current main'

release=null
if [[ -n $tag ]]; then
  commit=$(bash "$root/scripts/release-eligibility.sh" --deploy-checkout "$tag") || stop "$tag is not eligible"
  owner=$(bash "$root/scripts/release-eligibility.sh" --owner "$commit") || stop "cannot read the owner of $tag"
  repo=$owner/aboutme
  read_known_versions || exit 1
  release=$(jq -cn --arg tag "$tag" --arg migrations "$known_migrations" --arg documents "$known_documents" \
    'def list: split(" ")|map(select(.!="")|tonumber); {release_tag:$tag,migrations:($migrations|list),documents:($documents|list)}')
  for component in server web caddy; do
    digest=$(release_image_digest "$component" "$tag" "$commit") || stop "cannot verify the $component image of $tag"
    release=$(jq -c --arg key "${component}_image" --arg image "ghcr.io/$repo-$component@$digest" '.[$key]=$image' <<<"$release")
  done
fi

chmod 0700 "$directory"
files='[]'
for source in "${operation_files[@]}"; do
  name=${source##*/}
  install -m 0600 "$here/../$source" "$directory/$name"
  files=$(jq -c --arg name "$name" --arg sha "$(sha256sum "$directory/$name" | cut -d' ' -f1)" '.+[{name:$name,sha256:$sha}]' <<<"$files")
done
jq -n --argjson files "$files" --argjson release "$release" --arg reason "$reason" '{files:$files,reason:$reason,release:$release}' >"$directory/repair.json"
say "wrote ${#operation_files[@]} files and repair.json"
