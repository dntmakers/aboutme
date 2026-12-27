# shellcheck shell=bash
# shellcheck disable=SC2154 # The sourcing script sets repo.

release_image_digest() {
  local component=$1 tag=$2 commit=$3 token digest
  token=$(curl -fsS --max-time 30 "https://ghcr.io/token?scope=repository:$repo-$component:pull&service=ghcr.io" | jq -er .token) || return 1
  digest=$(curl -fsS --max-time 30 --config <(printf 'header = "Authorization: Bearer %s"\n' "$token") \
    -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json' \
    "https://ghcr.io/v2/$repo-$component/manifests/$tag" |
    jq -er '[.manifests[]? | select(.platform.os=="linux" and .platform.architecture=="amd64")] | select(length==1) | .[0].digest') || return 1
  provenance_verify "$component" "$digest" "$tag" "$commit" >/dev/null || return 1
  printf '%s\n' "$digest"
}
