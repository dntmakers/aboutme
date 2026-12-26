#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(cd "$here/../../.." && pwd)
lib=/usr/local/lib/aboutme
umask 077
# shellcheck source=../host/operation-state.sh
source "$here/../host/operation-state.sh"
# shellcheck source=ssh-lib.sh
source "$here/ssh-lib.sh"
# shellcheck source=provenance.sh
source "$here/provenance.sh"
say() { printf '%s\n' refused >&2; }
fail() { printf '%s\n' "$1" >&2; exit "${2:-1}"; }
valid_id() { [[ $1 =~ ^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$ ]]; }
case "$#:${1:-}:${2:-}" in
  3:account-delete:show)
    [[ $3 =~ ^[a-z0-9]+(-[a-z0-9]+)*$ && ${#3} -ge 4 && ${#3} -le 30 ]] || fail invalid_request 2
    envelope=$(jq -cn --arg slug "$3" '{verb:"show",kind:"account-delete",slug:$slug}')
    ;;
  3:account-delete:show-review)
    [[ $3 =~ ^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$ && $3 != 00000000-0000-0000-0000-000000000000 ]] || fail invalid_request 2
    [[ -t 2 ]] || fail refused
    envelope=$(jq -cn --arg review "$3" '{verb:"show-review",kind:"account-delete",reviewId:$review}')
    ;;
  2:plan:totp-rotate | 2:plan:view-pass-rotate) envelope=$(jq -cn --arg kind "$2" '{verb:"plan",kind:$kind}') ;;
  4:apply:* | 4:rebind:*)
    valid_id "$2" && [[ $3 == --confirm && ${#4} -le 160 ]] || fail invalid_request 2
    envelope=$(jq -cn --arg verb "$1" --arg id "$2" --arg text "$4" '{verb:$verb,requestId:$id,confirmation:$text}')
    ;;
  2:status:* | 2:resume:* | 2:verify:* | 2:abort:* | 2:retire:*)
    valid_id "$2" || fail invalid_request 2
    envelope=$(jq -cn --arg verb "$1" --arg id "$2" '{verb:$verb,requestId:$id}')
    ;;
  *) fail invalid_request 2 ;;
esac
envelope=$(operation_envelope "$envelope" 2>/dev/null) || fail invalid_request 2
[[ -n ${DEPLOY_HOST:-} && $DEPLOY_HOST =~ ^[A-Za-z0-9][A-Za-z0-9.:-]*$ ]] || fail invalid_request 2
[[ -z ${DEPLOY_SITE:-} || $DEPLOY_SITE == https://aboutme.vn ]] || fail invalid_request 2
bash "$root/scripts/release-eligibility.sh" --deploy-checkout >/dev/null 2>&1 || fail refused
work=$(mktemp -d) copy=''
trap 'rm -rf "$work" ${copy:+"$copy"}' EXIT
ssh_opts=(-p "$SSH_PORT" -o BatchMode=yes -o StrictHostKeyChecking=yes -o ForwardAgent=no -o ConnectTimeout=10
  -o ServerAliveInterval=15 -o ServerAliveCountMax=4)
remote() { ssh "${ssh_opts[@]}" "aboutme-admin@$DEPLOY_HOST" "$@"; }
files=(
  host/operation-run.sh host/operation-state.sh host/operation-account.sh
  host/operation-keys.sh host/operation-rotation.sh host/operation-archive.sh host/operation-reload.sh host/operation-repair.sh
  scripts/secrets-host.sh host/quadlet/aboutme.network host/quadlet/aboutme-server.container.in host/quadlet/aboutme-web.container.in
  host/quadlet/aboutme-caddy.container.in host/quadlet/aboutme-maintenance.container.in
  host/quadlet/aboutme-migrate.container.in host/quadlet/aboutme-db-setup.container.in
  host/workload-lock.sh host/job-run.sh scripts/fence.sh scripts/deploy-safety.sh scripts/deploy-host.sh scripts/image-prune.sh
  host/etc/systemd/system/aboutme-operation@.service
  host/etc/systemd/system/aboutme-operation-retention.service
  host/etc/systemd/system/aboutme-operation-retention.timer
  host/etc/systemd/system/aboutme-job@.service
  host/etc/systemd/system/aboutme-alert@.service host/bin/alert.sh
  host/bin/alert-telegram.sh host/telegram-state.sh
)
for source in "${files[@]}"; do
  name=${source##*/} target="$lib/$name"
  [[ $source != host/quadlet/* ]] || target="$lib/quadlet/$name"
  [[ $source != *systemd/system* ]] || target="/etc/systemd/system/$name"
  want=$(sha256sum "$here/../$source" | cut -d' ' -f1)
  printf -v command 'sha256sum %q' "$target"
  have=$(remote "$command" 2>/dev/null | cut -d' ' -f1) || fail transport_failed
  [[ $want == "$have" ]] || fail refused
done
release=$(remote "sudo $lib/deploy-host.sh - - release-json" 2>/dev/null) || fail transport_failed
tag=$(jq -er .release_tag <<<"$release") || fail protocol_failed
operation_release_supported "$tag" || fail refused
case $(jq -r .verb <<<"$envelope") in plan | retire | rebind) operation_rotation_supported "$tag" || fail refused ;; esac
commit=$(bash "$root/scripts/release-eligibility.sh" --deploy-checkout "$tag" 2>/dev/null) || fail refused
owner=$(bash "$root/scripts/release-eligibility.sh" --owner "$commit" 2>/dev/null) || fail refused
repo=$owner/aboutme
declare -A pinned
for component in server web caddy; do
  pin=$(jq -er --arg component "$component" '.[$component+"_image"]' <<<"$release") || fail protocol_failed
  [[ $pin =~ ^ghcr\.io/"$owner"/aboutme-$component@(sha256:[0-9a-f]{64})$ ]] || fail protocol_failed
  pinned[$component]=${BASH_REMATCH[1]}
done
for component in server web caddy; do
  digest=${pinned[$component]}
  token=$(curl -fsS --max-time 30 "https://ghcr.io/token?scope=repository:$repo-$component:pull&service=ghcr.io" | jq -er .token) || fail refused
  platform=$(curl -fsS --max-time 30 --config <(printf 'header = "Authorization: Bearer %s"\n' "$token") \
    -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json' \
    "https://ghcr.io/v2/$repo-$component/manifests/$tag" |
    jq -er '[.manifests[]? | select(.platform.os=="linux" and .platform.architecture=="amd64")] | select(length==1) | .[0].digest') || fail refused
  [[ $platform == "$digest" ]] || fail refused
  provenance_verify "$component" "$digest" "$tag" "$commit" >/dev/null 2>&1 || fail refused
done
host_request() {
  local rc=0 limit=16384 review='' reply first LC_ALL=C
  review=$(jq -r 'select(.verb=="show-review") | .reviewId' <<<"$1")
  [[ -z $review ]] || limit=81920
  reply=$(
    status=0
    printf '%s\n' "$1" | remote "sudo $lib/operation-run.sh request" 2>"$work/error" | head -c "$((limit + 1))" || status=$?
    printf x
    exit "$status"
  ) || rc=$?
  reply=${reply%x}
  if ((rc != 0)); then
    case $rc in
      1)
        [[ -z $reply && $(wc -c <"$work/error") -le 32 ]] || fail protocol_failed
        IFS= read -r error <"$work/error" || fail protocol_failed
        [[ $(wc -c <"$work/error") == $((${#error}+1)) ]] || fail protocol_failed
        case $error in
          not_found | refused | protocol_failed) fail "$error" ;;
          *) fail protocol_failed ;;
        esac
        ;;
      2) fail invalid_request 2 ;;
      4) fail not_found 4 ;;
      255) fail transport_failed ;;
      *) fail protocol_failed ;;
    esac
  fi
  ((${#reply} <= limit)) || fail protocol_failed
  review_text=''
  if [[ -n $review && $reply == *$'\n'* ]]; then
    first=${reply%%$'\n'*}
    review_text=${reply#*$'\n'}
    reply=$first$'\n'
    ((${#reply} <= 16384)) || fail protocol_failed
  fi
  operation_state wire '' 3< <(printf '%s' "$reply") >"$work/state" 2>/dev/null || fail protocol_failed
  [[ -z $review ]] || check_review "$review"
}
check_review() {
  if jq -e --arg review "$1" '.phase=="planned" and .action.reviewId==$review' "$work/state" >/dev/null; then
    [[ -z $review_text ]] || operation_review_text_valid "$review_text" "$1" || fail protocol_failed
  else
    [[ -z $review_text ]] && jq -e '.phase!="planned"' "$work/state" >/dev/null || fail protocol_failed
  fi
}
show_review() {
  local text=$review_text line
  while [[ -n $text ]]; do
    line=${text%%$'\n'*} text=${text#*$'\n'}
    while ((${#line} > 72)); do
      printf '| %s\n' "${line:0:72}" >&2 || return 1
      line=${line:72}
    done
    printf '| %s\n' "$line" >&2 || return 1
  done
}
save_recovery_copy() {
  local digest=$1 request=$2 directory name
  [[ ${ABOUTME_INFRA_DIR:-} == /* && -d $ABOUTME_INFRA_DIR && ! -L $ABOUTME_INFRA_DIR ]] || fail refused
  directory=$(cd "$ABOUTME_INFRA_DIR" && pwd -P)
  [[ $directory/ != "$(cd "$root" && pwd -P)"/* ]] || fail refused
  name=$directory/host-operations-$request-$digest.age
  [[ ! -L $name ]] || fail refused
  if [[ ! -e $name ]]; then
    copy=$(mktemp "$directory/.host-operations-XXXXXX") || fail refused
    remote "sudo $lib/secrets-host.sh operation-copy $request" </dev/null 2>/dev/null | head -c 9437184 >"$copy" || fail transport_failed
    [[ $(sha256sum "$copy" | cut -d' ' -f1) == "$digest" ]] || fail protocol_failed
    chmod 0600 "$copy"
    mv "$copy" "$name"
    copy=''
  fi
  [[ -f $name && $(sha256sum "$name" | cut -d' ' -f1) == "$digest" ]] || fail refused
  chmod 0600 "$name"
  python3 - "$name" "$directory" <<'PY' || fail refused
import os, sys
for path in sys.argv[1:]:
    fd = os.open(path, os.O_RDONLY)
    os.fsync(fd)
    os.close(fd)
PY
}
review_text=''
host_request "$envelope"
case $(jq -r .verb <<<"$envelope") in
  show-review)
    if [[ -n $review_text ]]; then
      id=$(jq -r .requestId "$work/state")
      show_review || fail refused
      host_request "$(jq -cn --arg id "$id" '{verb:"shown",requestId:$id}')"
      jq -e --arg id "$id" '.requestId==$id and .phase=="planned"' "$work/state" >/dev/null || fail protocol_failed
    fi
    ;;
  resume | retire)
    if jq -e '.phase!="closed" and .recoveryCopy!=null and .recoveryCopy.received==false' "$work/state" >/dev/null; then
      id=$(jq -r .requestId <<<"$envelope")
      [[ $(jq -r .requestId "$work/state") == "$id" ]] || fail protocol_failed
      digest=$(jq -r .recoveryCopy.sha256 "$work/state")
      save_recovery_copy "$digest" "$id"
      host_request "$(jq -cn --arg id "$id" --arg digest "$digest" '{verb:"recovery-copy",requestId:$id,sha256:$digest}')"
      host_request "$envelope"
    fi
    ;;
esac
cat "$work/state"
