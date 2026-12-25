#!/usr/bin/env bash
set -euo pipefail
umask 077
ulimit -c 0
lib=/usr/local/lib/aboutme
repair_units=/etc/systemd/system
repair_helpers=(operation-run.sh operation-state.sh operation-account.sh operation-keys.sh operation-rotation.sh
  operation-archive.sh operation-reload.sh operation-repair.sh)
repair_optional=(fence.sh deploy-safety.sh deploy-host.sh workload-lock.sh job-run.sh aboutme-operation@.service)
declare -g id state operations_dir rotation_flags_file rotation_release_file repair bundle

refuse() { printf '%s\n' "${1:-refused}" >&2; exit "${2:-1}"; }

repair_source() {
  # shellcheck source=deploy/vn/host/operation-run.sh
  source <(sed "s|^lib=.*|lib=$1|" "$1/operation-run.sh")
  lib=/usr/local/lib/aboutme
}

repair_plan_valid() {
  jq -e '$ARGS.positional as $allowed | type=="object" and keys==["files","reason","release"] and
    (.reason|type=="string" and test("\\A[A-Za-z0-9 ._-]{1,200}\\z")) and (.release==null or (.release|type=="object")) and
    (.files|type=="array" and length>=1 and length<=32 and (map(.name)|length==(unique|length)) and
      all(.[]; keys==["name","sha256"] and (.sha256|type=="string" and test("\\A[0-9a-f]{64}\\z")) and (.name as $n | $allowed|index($n)!=null)))' \
    --args "${repair_helpers[@]}" "${repair_optional[@]}" <<<"$1" >/dev/null
}

repair_target() {
  case $1 in *.service) printf '%s\n' "$repair_units/$1" ;; *) printf '%s\n' "$lib/$1" ;; esac
}

repair_files_match() {
  local place=$1 files=$2 name want path
  while read -r name want; do
    path=$place/$name
    [[ $place != installed ]] || path=$(repair_target "$name")
    [[ -f $path && ! -L $path && $(stat -c '%u' "$path") == 0 && $(sha256sum "$path" | cut -d' ' -f1) == "$want" ]] || return 1
  done < <(jq -r '.[]|[.name,.sha256]|@tsv' <<<"$files")
}

repair_checkpoint() {
  local tmp marker=null
  tmp=$(mktemp "$operations_dir/$id/.write-repair.XXXXXX") || return 1
  if ! rotation_marker_absent; then marker=$(operation_state marker-read "$id") || return 1; fi
  jq -cn --argjson state "$state" --argjson marker "$marker" --argjson fence "$("$lib/fence.sh" read | jq -c .)" \
    --rawfile flags "$rotation_flags_file" --arg a "$(rotation_secret_id totp-key-a || true)" \
    --arg b "$(rotation_secret_id totp-key-b || true)" --arg view "$(rotation_secret_id view-pass-key || true)" \
    '{state:$state,marker:$marker,fence:$fence,flags:$flags,secretIds:{a:$a,b:$b,view:$view}}' >"$tmp" || return 1
  sync "$tmp" && mv -fT "$tmp" "$operations_dir/$id/repair-checkpoint.json" && sync "$operations_dir/$id"
}

repair_intent() {
  local files reason new old
  files=$(jq -c .files <<<"$repair") reason=$(jq -r .reason <<<"$repair")
  new=$(jq -c --argjson live "$(rotation_get '.release|tojson')" '.release // $live' <<<"$repair") || return 1
  if jq -e '.rotation.repair!=null and .rotation.repair.stage=="installing"' <<<"$state" >/dev/null; then
    [[ $(rotation_get '.rotation.repair|[.bundle,.newRelease]|tojson' | jq -cS .) == "$(jq -cnS --argjson f "$files" --argjson n "$new" '[$f,$n]')" ]]
    return
  fi
  old=$(jq -ce . "$rotation_release_file") || return 1
  operation_rotation_supported "$(jq -r .release_tag <<<"$new")" || return 1
  repair_floors "$new" || return 1
  [[ $1 != check ]] || return 0
  rotation_save_with --argjson files "$files" --argjson old "$old" --argjson new "$new" --arg reason "$reason" --arg at "$(date -u +%Y-%m-%dT%H:%M:%SZ)" '
    .rotation.repair={oldRelease:$old,newRelease:$new,bundle:$files,reason:$reason,at:$at,stage:"installing"}'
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

repair_install() {
  local name target tmp mode
  while IFS= read -r name; do
    target=$(repair_target "$name") mode=0755
    [[ $name != *.service ]] || mode=0644
    rm -f "${target%/*}"/.repair.* || return 1
    tmp=$(mktemp "${target%/*}/.repair.XXXXXX") || return 1
    cat "$bundle/$name" >"$tmp" && chmod "$mode" "$tmp" && sync "$tmp" && mv -fT "$tmp" "$target" && sync "${target%/*}" || return 1
  done < <(jq -r '.[].name' <<<"$1")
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
  rotation_save_with '.release=.rotation.repair.newRelease | .challenge=null | .proofReceipt=null | .rotation.zeroFirst=false |
    .rotation.zeroSecond=false | .rotation.switchBootId=null | .rotation.switchMonotonic=null | .rotation.activeWrites=true |
    .rotation.proofs.maintenance=false | .rotation.proofs.serving=false | .rotation.proofs.retired=false' || return 1
  rotation_marker || return 1
  rotation_set '.rotation.repair.stage="bound"' && rotation_step quiesced
}

repair_step() {
  case $(rotation_get .phase):$(rotation_get .rotation.step) in
    maintenance:quiescing | maintenance:quiesced | switching:switching | starting:starting | retiring:switching) ;;
    *) return 1 ;;
  esac
}

repair_apply() {
  local files name fence_tag fence_kind
  repair=$(cat) bundle=$1
  repair_plan_valid "$repair" || refuse invalid_request 2
  files=$(jq -c .files <<<"$repair")
  for name in "${repair_helpers[@]}"; do
    jq -e --arg name "$name" 'any(.[]; .name==$name)' <<<"$files" >/dev/null || refuse invalid_request 2
  done
  [[ -d $bundle && ! -L $bundle && $(stat -c '%u:%a' "$bundle") == 0:700 ]] && repair_files_match "$bundle" "$files" || refuse
  repair_source "$bundle"
  operation_initialize || refuse
  systemctl stop "aboutme-operation@$id.service" >/dev/null 2>&1 || true
  request_lock
  rotation_is && request_unit_stopped && repair_step && repair_owner || refuse
  account_attempts_stopped || refuse
  # shellcheck source=deploy/vn/scripts/deploy-safety.sh
  (source "$lib/deploy-safety.sh" && aboutme_stop_jobs 600) >/dev/null 2>&1 || refuse
  # shellcheck disable=SC2016
  "$lib/workload-lock.sh" 60 "$BASH" -c 'source "$1/operation-repair.sh"; id=$2; repair_locked "$1"' bash "$bundle" "$id" <<<"$repair"
}

repair_locked() {
  local fence_tag fence_kind
  repair=$(cat) bundle=$1
  repair_plan_valid "$repair" && repair_files_match "$bundle" "$(jq -c .files <<<"$repair")" || refuse
  repair_source "$bundle"
  operation_initialize && operation_load "$id" && rotation_is && repair_step && repair_owner || refuse
  rotation_quiet && repair_checkpoint && repair_intent check || refuse
  if rotation_marker_absent; then rotation_marker || refuse; fi
  repair_intent save || refuse
  repair_install "$(rotation_get '.rotation.repair.bundle|tojson')" || refuse
  repair_files_match installed "$(rotation_get '.rotation.repair.bundle|tojson')" || refuse
  repair_bind || refuse
  operation_output "$id"
}

repair_verify() {
  repair_source "$lib"
  operation_initialize || refuse
  request_lock
  rotation_is && [[ $(rotation_get .rotation.repair.stage) == bound ]] || refuse
  request_unit_stopped && repair_files_match installed "$(rotation_get '.rotation.repair.bundle|tojson')" && rotation_live || refuse
  jq -e '.outcome=="complete" or .outcome=="unverified" or (.kind=="totp-rotate" and
    (if .rotation.purpose=="retire" then .rotation.proofs.retired else .rotation.proofs.serving end))' <<<"$state" >/dev/null || refuse
  rotation_save_with '.rotation.repair.stage="verified"' || refuse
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
