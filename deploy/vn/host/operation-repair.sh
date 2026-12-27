#!/usr/bin/env bash
set -euo pipefail
umask 077
ulimit -c 0
lib=/usr/local/lib/aboutme
repair_lib=/usr/local/lib/aboutme
repair_units=/etc/systemd/system
operation_files=(
  host/operation-run.sh host/operation-state.sh host/operation-account.sh host/operation-keys.sh host/operation-rotation.sh
  host/operation-archive.sh host/operation-reload.sh host/operation-repair.sh
  host/workload-lock.sh host/job-run.sh host/telegram-state.sh host/crowdsec-privacy-notice-host.sh host/bin/alert.sh host/bin/alert-telegram.sh
  scripts/fence.sh scripts/deploy-safety.sh scripts/deploy-host.sh scripts/image-prune.sh scripts/secrets-host.sh
  host/quadlet/aboutme.network host/quadlet/aboutme-server.container.in host/quadlet/aboutme-web.container.in
  host/quadlet/aboutme-caddy.container.in host/quadlet/aboutme-maintenance.container.in
  host/quadlet/aboutme-migrate.container.in host/quadlet/aboutme-db-setup.container.in
  host/etc/systemd/system/aboutme-operation@.service host/etc/systemd/system/aboutme-operation-retention.service
  host/etc/systemd/system/aboutme-operation-retention.timer host/etc/systemd/system/aboutme-job@.service
  host/etc/systemd/system/aboutme-alert@.service
)
declare -g id state operations_dir rotation_flags_file rotation_release_file repair bundle

refuse() { printf '%s\n' "${1:-refused}" >&2; exit "${2:-1}"; }
repair_blocked() { printf 'operation-repair: %s\n' "$1" >&2; return 1; }

operation_file_target() {
  case $1 in
    host/quadlet/*) printf '%s\n' "$repair_lib/quadlet/${1##*/}" ;;
    host/etc/systemd/system/*) printf '%s\n' "$repair_units/${1##*/}" ;;
    *) printf '%s\n' "$repair_lib/${1##*/}" ;;
  esac
}

repair_source() {
  # shellcheck source=deploy/vn/host/operation-run.sh
  source <(sed "s|^lib=.*|lib=$1|" "$1/operation-run.sh")
}

repair_read() {
  [[ -f $bundle/repair.json && ! -L $bundle/repair.json && $(stat -c '%u' "$bundle/repair.json") == 0 && $(stat -c %s "$bundle/repair.json") -le 65536 ]] || return 1
  repair=$(jq -ce --args '
    def text($pattern): type=="string" and test("\\A"+$pattern+"\\z");
    def numbers: type=="array" and length==(unique|length) and all(.[]; type=="number" and .>=1 and .==floor);
    select(type=="object" and keys==["files","reason","release"] and (.reason|text("[A-Za-z0-9 ._-]{1,200}")) and
      (.files|type=="array" and all(.[]; keys==["name","sha256"] and (.sha256|text("[0-9a-f]{64}"))) and
        (map(.name)|sort)==($ARGS.positional|sort)) and
      (.release|.==null or (type=="object" and keys==["caddy_image","documents","migrations","release_tag","server_image","web_image"] and
        (.release_tag|text("v[0-9]{1,3}[.][0-9]{1,3}[.][0-9]{1,3}")) and (.migrations|numbers and length>0) and (.documents|numbers))))' \
    "${operation_files[@]##*/}" <"$bundle/repair.json" 2>/dev/null)
}

repair_files_match() {
  local place=$1 files=$2 source path want
  for source in "${operation_files[@]}"; do
    path=$place/${source##*/}
    [[ $place != installed ]] || path=$(operation_file_target "$source")
    want=$(jq -er --arg name "${source##*/}" '.[]|select(.name==$name)|.sha256' <<<"$files") || return 1
    [[ -f $path && ! -L $path && $(stat -c '%u' "$path") == 0 && $(sha256sum "$path" | cut -d' ' -f1) == "$want" ]] || return 1
  done
}

repair_checkpoint() {
  local tmp marker=null
  rm -f "$operations_dir/$id"/.write-repair.* || return 1
  tmp=$(mktemp "$operations_dir/$id/.write-repair.XXXXXX") || return 1
  if ! rotation_marker_absent; then marker=$(operation_state marker-read "$id") || return 1; fi
  jq -cn --argjson state "$state" --argjson marker "$marker" --argjson fence "$("$lib/fence.sh" read | jq -c .)" \
    --rawfile flags "$rotation_flags_file" --arg a "$(rotation_secret_id totp-key-a || true)" \
    --arg b "$(rotation_secret_id totp-key-b || true)" --arg view "$(rotation_secret_id view-pass-key || true)" \
    '{state:$state,marker:$marker,fence:$fence,flags:$flags,secretIds:{a:$a,b:$b,view:$view}}' >"$tmp" || return 1
  sync "$tmp" && mv -fT "$tmp" "$operations_dir/$id/repair-checkpoint.json" && sync "$operations_dir/$id"
}

repair_release() {
  jq -c --argjson live "$(rotation_get '.release|tojson')" '.release as $new | if $new==null then $live else
    $live+($new|{release_tag,server_image,web_image,caddy_image})+
      {release_number:($new.release_tag|ltrimstr("v")|split(".")|map(tonumber)|.[0]*1000000+.[1]*1000+.[2])} end' <<<"$repair"
}

repair_intent() {
  local files reason new old
  files=$(jq -c .files <<<"$repair") reason=$(jq -r .reason <<<"$repair") new=$(repair_release) || return 1
  if jq -e '.rotation.repair!=null and .rotation.repair.stage=="installing"' <<<"$state" >/dev/null; then
    [[ $(rotation_get '.rotation.repair|[.bundle,.newRelease]|tojson' | jq -cS .) == "$(jq -cnS --argjson f "$files" --argjson n "$new" '[$f,$n]')" ]]
    return
  fi
  old=$(jq -ce . "$rotation_release_file") || return 1
  operation_set --argjson files "$files" --argjson old "$old" --argjson new "$new" --arg reason "$reason" --arg at "$(date -u +%Y-%m-%dT%H:%M:%SZ)" '
    .rotation.repair={oldRelease:$old,newRelease:$new,bundle:$files,reason:$reason,at:$at,stage:"installing"}' || return 1
  operation_state "$1" "$id" 3<<<"$state" >/dev/null
}

repair_floors() {
  local minimum number need saved
  minimum=$("$lib/fence.sh" read 2>/dev/null | jq -er .minimum_release) || return 1
  number=$(jq -er .release_number <<<"$1") || return 1
  saved=$(rotation_get .release.release_number)
  ((number >= minimum && number >= saved)) || return 1
  for need in PASSKEY_ENROLLMENT_ENABLED:4002 TOTP_ENROLLMENT_ENABLED:4007 SIGN_IN_TO_VIEW_ENABLED:6026 CHANGE_REVIEW_ENABLED:10007; do
    ! grep -qx "${need%:*}=true" "$rotation_flags_file" || ((number >= ${need#*:} && minimum >= ${need#*:})) || return 1
  done
}

repair_deployer() {
  bash <(sed -e "s|^lib=.*|lib=$bundle|" -e "s|^templates=.*|templates=$bundle|" "$bundle/deploy-host.sh") - "$1" "$2" 2>/dev/null
}

repair_images_present() {
  local image
  while IFS= read -r image; do
    [[ $(podman image inspect --format '{{.Os}}/{{.Architecture}}' "$image" 2>/dev/null) == linux/amd64 ]] || return 1
  done < <(jq -r '.server_image,.web_image,.caddy_image,.maintenance_image' <<<"$1")
}

repair_database_fits() {
  local held
  jq -e '.release!=null' <<<"$repair" >/dev/null || return 0
  held=$(repair_deployer "$1" database-versions) && [[ $held =~ ^migrations=([0-9,]+)\;documents=([0-9,]*)$ ]] || return 1
  jq -e --arg applied "${BASH_REMATCH[1]}" --arg stored "${BASH_REMATCH[2]}" 'def list: split(",")|map(select(.!="")|tonumber);
    (.release.migrations|sort)==($applied|list|sort) and (($stored|list)-.release.documents)==[]' <<<"$repair" >/dev/null
}

repair_check() {
  local new tag
  new=$(repair_release) && (repair_intent check) 2>/dev/null || repair_blocked 'the plan is malformed or differs from the unfinished repair' || return
  tag=$(jq -r .release_tag <<<"$new")
  operation_rotation_supported "$tag" && repair_floors "$new" || repair_blocked 'the release is below a floor or below the saved release' || return
  repair_images_present "$new" || repair_blocked 'an image is not on this host; pull it first' || return
  repair_database_fits "$tag" || repair_blocked 'the release does not fit the database, or the database cannot be read' || return
  rotation_marker_absent || return 0
  rotation_saved || repair_blocked 'the release, flags or database secret changed after the rotation was accepted' || return
  [[ $(rotation_get .rotation.purpose) == retire ]] || rotation_staged || repair_blocked 'the staged key is missing' || return
  repair_deployer "$tag" secrets-check >/dev/null || repair_blocked 'the new deployer refuses flags.env or a secret is missing'
}

repair_hold() {
  if systemctl is-active --quiet aboutme-maintenance || "$repair_lib/fence.sh" check "$(rotation_get .release.maintenance_number)" aboutme-maintenance >/dev/null 2>&1; then
    rotation_quiet
    return
  fi
  # shellcheck source=deploy/vn/scripts/deploy-safety.sh
  (source "$lib/deploy-safety.sh" && aboutme_assert_jobs_stopped &&
    aboutme_edge_transition aboutme_stop_edge aboutme-caddy aboutme-server) >/dev/null 2>&1 || return 1
  rotation_serving_stopped
}

repair_install() {
  local source target tmp mode
  for source in "${operation_files[@]}"; do
    target=$(operation_file_target "$source") mode=0644
    [[ $source != *.sh ]] || mode=0755
    rm -f "${target%/*}"/.repair.* || return 1
    tmp=$(mktemp "${target%/*}/.repair.XXXXXX") || return 1
    cat "$bundle/${source##*/}" >"$tmp" && chmod "$mode" "$tmp" && sync "$tmp" && mv -fT "$tmp" "$target" && sync "${target%/*}" || return 1
  done
  systemctl daemon-reload >/dev/null 2>&1 || return 1
}

repair_owner() {
  local owner kind
  kind=$("$lib/fence.sh" read 2>/dev/null) || return 1
  owner=$(jq -r '.operation_id // "none"' <<<"$kind")
  [[ $owner == "$id" ]] || return 1
  fence_tag=$(jq -r .operation_tag <<<"$kind") fence_kind=$(jq -r .operation_kind <<<"$kind")
}

repair_bind() {
  local old new fence_tag fence_kind
  old=$(rotation_tag) new=$(rotation_get .rotation.repair.newRelease.release_tag)
  repair_owner || return 1
  [[ $fence_tag == "$old" || $fence_tag == "$new" ]] || return 1
  if [[ $fence_tag != "$new" ]]; then
    "$lib/fence.sh" rebind-for "$fence_kind" "$old" "$new" "$id" >/dev/null 2>&1 || return 1
  fi
  operation_change '.release=.rotation.repair.newRelease | .challenge=null | .proofReceipt=null | .rotation.zeroFirst=false |
    .rotation.zeroSecond=false | .rotation.switchBootId=null | .rotation.switchMonotonic=null | .rotation.activeWrites=true |
    .rotation.proofs.maintenance=false | .rotation.proofs.serving=false | .rotation.proofs.retired=false' || return 1
  rotation_marker || return 1
  operation_set '.rotation.repair.stage="bound"' && rotation_step quiesced
}

repair_step() {
  case $(rotation_get .phase):$(rotation_get .rotation.step) in
    maintenance:quiescing | maintenance:quiesced | switching:switching | starting:starting | retiring:switching) ;;
    *) return 1 ;;
  esac
}

repair_apply() {
  local fence_tag fence_kind
  bundle=$1
  [[ -d $bundle && ! -L $bundle && $(stat -c '%u:%a' "$bundle") == 0:700 ]] || refuse
  repair_read || refuse invalid_request 2
  repair_files_match "$bundle" "$(jq -c .files <<<"$repair")" || refuse
  chmod 0700 "${operation_files[@]/#*\//$bundle/}"
  repair_source "$bundle"
  operation_initialize || refuse
  systemctl stop "aboutme-operation@$id.service" >/dev/null 2>&1 || true
  request_lock
  rotation_is && request_unit_stopped && repair_step && repair_owner || refuse
  account_attempts_stopped && repair_check || refuse
  # shellcheck source=deploy/vn/scripts/deploy-safety.sh
  (source "$lib/deploy-safety.sh" && aboutme_stop_jobs 600) >/dev/null 2>&1 || refuse
  # shellcheck disable=SC2016
  "$lib/workload-lock.sh" 60 "$BASH" -c 'source "$1/operation-repair.sh"; id=$2; repair_locked "$1"' bash "$bundle" "$id"
}

repair_locked() {
  local fence_tag fence_kind
  bundle=$1
  repair_read && repair_files_match "$bundle" "$(jq -c .files <<<"$repair")" || refuse
  repair_source "$bundle"
  operation_initialize && operation_load "$id" && rotation_is && repair_step && repair_owner || refuse
  repair_hold && repair_checkpoint && repair_check || refuse
  if rotation_marker_absent; then rotation_marker || refuse; fi
  repair_intent save && operation_load "$id" || refuse
  repair_install || refuse
  repair_files_match installed "$(rotation_get '.rotation.repair.bundle|tojson')" || refuse
  rotation_quiet || repair_blocked 'maintenance did not start; run the same command again in five minutes' || refuse
  repair_bind || refuse
  operation_output "$id"
}

repair_verify() {
  repair_source "$repair_lib"
  operation_initialize || refuse
  request_lock
  rotation_is && [[ $(rotation_get .rotation.repair.stage) == bound ]] || refuse
  request_unit_stopped && repair_files_match installed "$(rotation_get '.rotation.repair.bundle|tojson')" && rotation_live || refuse
  jq -e '.outcome=="complete" or .outcome=="unverified" or (.kind=="totp-rotate" and
    (if .rotation.purpose=="retire" then .rotation.proofs.retired else .rotation.proofs.serving end))' <<<"$state" >/dev/null || refuse
  operation_change '.rotation.repair.stage="verified"' || refuse
  operation_output "$id"
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  [[ $EUID == 0 && ${2:-} =~ ^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$ ]] || refuse invalid_request 2
  id=$2
  case "$#:$1" in
    3:apply)
      [[ $3 =~ ^/[A-Za-z0-9._/-]+$ ]] || refuse invalid_request 2
      repair_apply "$3"
      ;;
    2:verify) repair_verify ;;
    *) refuse invalid_request 2 ;;
  esac
fi
