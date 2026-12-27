#!/usr/bin/env bash
set -euo pipefail

declare -g lib id operations_dir state envelope live_release flags_hash db_secret_id rotation_secrets rotation_flags_file rotation_release_file

rotation_installed_supported() {
  local tag
  tag=$(jq -er .release_tag "$rotation_release_file") || return 1
  operation_rotation_supported "$tag"
}

rotation_is() { [[ $(rotation_get .kind) != account-delete ]]; }

rotation_due() {
  jq -r 'if .phase=="closed" then "" elif .rotation.step=="staged" then "prepared" elif .rotation.step=="quiesced" then "maintenance"
    elif .rotation.step=="waiting" or (.rotation.step=="switched" and .kind=="view-pass-rotate") then "serving"
    elif .rotation.step=="retired" then "retired" else "" end' <<<"$state"
}

rotation_proven() {
  local due=$1
  [[ $(rotation_get ".rotation.proofs.$due") != true ]] || return 0
  jq -e --arg due "$due" '.challenge!=null and .challenge.phase==$due and .proofReceipt!=null and
    .proofReceipt.nonce==.challenge.nonce and .proofReceipt.result=="pass"' <<<"$state" >/dev/null || return 1
  operation_change --arg due "$due" '.rotation.proofs[$due]=true | .challenge=null | .proofReceipt=null'
}

rotation_challenge() {
  local nonce expires
  nonce=$(head -c32 /dev/urandom | basenc --base64url | tr -d '=\n') || return 1
  expires=$(date -u -d '+5 minutes' +%Y-%m-%dT%H:%M:%SZ) || return 1
  operation_change --arg phase "$1" --arg nonce "$nonce" --arg expiry "$expires" '.proofReceipt=null |
    .challenge={requestId,digest:(.release.server_image|split("@")[1]),phase:$phase,nonce:$nonce,expiresAt:$expiry}'
}

rotation_closed() {
  operation_change --arg outcome "$1" '.phase="closed" | .outcome=$outcome | .confirmation=null | .expiresAt=null |
    .challenge=null | .proofReceipt=null | .intent="none" |
    if $outcome=="aborted" then .action.stagedKeyId=null | .recoveryCopy=null else . end'
}

rotation_finish() {
  request_unit_stopped && account_attempts_stopped || return 1
  case $(rotation_get .phase) in
    planned)
      if [[ $(rotation_get .pendingVerb) == abort || $(date -u +%s) -ge $(date -u -d "$(rotation_get .expiresAt)" +%s) ]]; then
        operation_change '.phase="closed" | .outcome="aborted" | .confirmation=null | .expiresAt=null' || return 1
      fi
      ;;
    planning) operation_change '.phase="closed" | .outcome="refused" | .confirmation=null | .expiresAt=null' || return 1 ;;
    closed) [[ $(rotation_get .outcome) == suspended ]] || rotation_custody discard "$id" || return 1 ;;
    *) return 0 ;;
  esac
  request_release
}

rotation_unresolved() {
  local path other record now
  now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  for path in "$operations_dir"/*; do
    [[ -d $path && ! -L $path ]] || continue
    other=${path##*/}
    record=$(operation_state load "$other") || return 0
    ! jq -e --arg now "$now" '.kind!="account-delete" and (.outcome=="suspended" or
      (.phase!="closed" and .phase!="planned" and (.phase!="planning" or .planningDeadline>$now)))' <<<"$record" >/dev/null || return 0
  done
  return 1
}

rotation_new() {
  local kind=$1 ring a b old=null now expiry deadline
  state=''
  account_live || refuse
  [[ $("$lib/fence.sh" read 2>/dev/null | jq -r '.operation_id // "none"') == none ]] || refuse
  grep -qxF 'ConditionPathExists=!/srv/data/host-operations/key-change.json' /etc/containers/systemd/aboutme-caddy.container || refuse
  rotation_marker_absent && rotation_floors "$kind" "$(jq -r .release_tag <<<"$live_release")" || refuse
  rotation_recipient >/dev/null && command -v age >/dev/null || refuse
  rotation_preflight "$(jq -r .release_tag <<<"$live_release")" || refuse
  if rotation_unresolved; then refuse; fi
  ring=$(rotation_ring) || refuse
  [[ $kind != totp-rotate || $(jq -r .previous <<<"$ring") == null ]] || refuse
  a=$(rotation_secret_id totp-key-a | jq -R .) || a=null
  b=$(rotation_secret_id totp-key-b | jq -R .) || b=null
  if [[ $kind == view-pass-rotate ]]; then old=$(rotation_secret_id view-pass-key | jq -R .) || refuse; fi
  id=$(head -c 32 /dev/urandom | basenc --base64url | tr -d '=\n')
  now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  expiry=$(date -u -d '+15 minutes' +%Y-%m-%dT%H:%M:%SZ)
  deadline=$(date -u -d '+60 seconds' +%Y-%m-%dT%H:%M:%SZ)
  state=$(jq -cn --arg id "$id" --arg kind "$kind" --arg now "$now" --arg expiry "$expiry" --arg deadline "$deadline" \
    --argjson live "$live_release" --arg flags "$flags_hash" --arg secret "$db_secret_id" --argjson ring "$ring" \
    --argjson a "$a" --argjson b "$b" --argjson old "$old" '
    {schemaVersion:1,requestId:$id,kind:$kind,phase:"planning",outcome:"pending",createdAt:$now,
     expiresAt:$expiry,confirmation:null,release:$live,planningDeadline:$deadline,flagsHash:$flags,dbSecretId:$secret,
     attemptCount:0,attempts:[],intent:"none",pendingVerb:"plan",fenceHeld:false,reserved:true,closureQuiescent:true,evidenceAt:$now,
     challenge:null,recoveryCopy:null,proofReceipt:null,
     action:(if $kind=="totp-rotate" then
       {activeSlot:$ring.active.slot,previousSlot:null,nextSlot:(if $ring.active.slot=="a" then "b" else "a" end),
        activeKeyId:$ring.active.keyId,previousKeyId:null,stagedKeyId:null,credentialsOffActive:null,enrollmentsOffActive:null}
       else {oldSecretId:$old,newSecretId:null,stagedKeyId:null,witnessVerified:false} end),
     rotation:{step:"plan",purpose:"switch",activeWrites:false,confirmed:null,ringBefore:$ring,ringAfter:$ring,flagsTarget:null,
       secretIds:{a:$a,b:$b},proofs:{prepared:false,maintenance:false,serving:false,retired:false},
       switchBootId:null,switchMonotonic:null,zeroFirst:false,zeroSecond:false,failures:[],failureCount:0,failuresAt:null,repair:null}}') || refuse
  request_plan
}

rotation_dispatch() {
  operation_change --arg verb "$1" '.pendingVerb=$verb | .reserved=true' || refuse
  request_start
  operation_output "$id"
}

rotation_apply() {
  local confirmation=$1
  if [[ $(rotation_get .phase) != planned ]]; then
    [[ $confirmation == "$(rotation_get .rotation.confirmed)" ]] || refuse invalid_request 2
    operation_output "$id"
    return
  fi
  [[ $confirmation == "$(rotation_get .confirmation)" ]] || refuse invalid_request 2
  [[ $(date -u +%s) -lt $(date -u -d "$(rotation_get .expiresAt)" +%s) ]] || refuse
  request_unit_stopped && account_attempts_stopped && rotation_live || refuse
  if rotation_unresolved; then refuse; fi
  rotation_preflight "$(rotation_tag)" || refuse
  request_fence || refuse
  if ! rotation_live; then
    rotation_finish || true
    refuse
  fi
  operation_change '.phase="accepted" | .expiresAt=null | .confirmation=null' || refuse
  rotation_dispatch apply
}

rotation_reacquire() {
  rotation_live && rotation_preflight "$(rotation_tag)" || refuse
  [[ $("$lib/fence.sh" read 2>/dev/null | jq -r '.operation_id // "none"') == none ]] || refuse
  request_fence || refuse
  if ! rotation_live; then
    rotation_finish || true
    refuse
  fi
  operation_set '.outcome="pending" | .recoveryCopy=null | .rotation.purpose="switch" | .rotation.activeWrites=false |
    .rotation.zeroFirst=false | .rotation.zeroSecond=false | .rotation.proofs={prepared:true,maintenance:false,serving:false,retired:false}' || refuse
  rotation_step reencrypting || refuse
  rotation_dispatch resume
}

rotation_rebind() {
  local confirmation=$1 tag saved clock
  [[ $(rotation_get .kind) == totp-rotate && $(rotation_get .outcome) == suspended ]] || refuse
  request_unit_stopped && account_attempts_stopped || refuse
  saved=$state state=''
  account_live || refuse
  state=$saved
  tag=$(jq -r .release_tag <<<"$live_release")
  [[ $confirmation == "resume-totp:$id:$tag:$(rotation_get .action.activeKeyId):$(rotation_get .action.previousKeyId)" ]] || refuse invalid_request 2
  [[ $("$lib/fence.sh" read 2>/dev/null | jq -r '.operation_id // "none"') == none ]] || refuse
  rotation_preflight "$tag" || refuse
  if jq -e --argjson live "$live_release" --arg flags "$flags_hash" --arg secret "$db_secret_id" \
    '.release==$live and .flagsHash==$flags and .dbSecretId==$secret' <<<"$state" >/dev/null; then
    rotation_live || refuse
    operation_output "$id"
    return
  fi
  clock=$(rotation_clock) || refuse
  operation_set --argjson live "$live_release" --arg flags "$flags_hash" --arg secret "$db_secret_id" --arg boot "${clock% *}" \
    --argjson at "${clock#* }" '.release=$live | .flagsHash=$flags | .dbSecretId=$secret | .challenge=null |
    .proofReceipt=null | .action.credentialsOffActive=null | .action.enrollmentsOffActive=null | .rotation.zeroFirst=false |
    .rotation.zeroSecond=false | .rotation.proofs.serving=false | .rotation.switchBootId=$boot | .rotation.switchMonotonic=$at' || refuse
  rotation_live && operation_save || refuse
  operation_output "$id"
}

rotation_complete() {
  rotation_live && rotation_closed "$1" && rotation_finish || refuse
  operation_output "$id"
}

rotation_resume() {
  local verb=$1 step due
  step=$(rotation_get .rotation.step) due=$(rotation_due)
  case $step in
    staged | quiescing | quiesced | switching)
      [[ $(rotation_get .rotation.activeWrites) == true || $(rotation_get .rotation.purpose) == retire ]] || rotation_staged || refuse
      ;;
  esac
  if [[ $step == staged || $step == archived ]] && [[ $(rotation_get .recoveryCopy.received) != true ]]; then
    operation_output "$id"
    return
  fi
  if [[ -n $due ]] && ! rotation_proven "$due"; then
    if [[ $due == maintenance ]] && ! rotation_stopped; then
      rotation_step quiescing || refuse
      rotation_dispatch resume
      return
    fi
    [[ $due == maintenance ]] || rotation_live || refuse
    rotation_challenge "$due" || refuse
    operation_output "$id"
    return
  fi
  case $step in
    staged | archived) rotation_live && rotation_step quiescing || refuse ;;
    quiesced) rotation_step switching || refuse ;;
    switched)
      if [[ $(rotation_get .kind) == view-pass-rotate ]]; then
        operation_set '.action.witnessVerified=true' || refuse
        rotation_complete complete
        return
      fi
      rotation_step reencrypting || refuse
      ;;
    waiting)
      if [[ $(rotation_get .rotation.zeroSecond) == true ]]; then
        [[ $verb == retire ]] || {
          operation_output "$id"
          return
        }
        rotation_step archiving || refuse
      fi
      ;;
    retired)
      rotation_complete complete
      return
      ;;
  esac
  rotation_dispatch resume
}

rotation_abort() {
  local step kind active
  step=$(rotation_get .rotation.step) kind=$(rotation_get .kind) active=$(rotation_get .rotation.activeWrites)
  case $kind:$step in
    view-pass-rotate:switched) rotation_complete unverified ;;
    totp-rotate:switched | totp-rotate:reencrypting | totp-rotate:waiting | totp-rotate:archiving | totp-rotate:archived)
      rotation_complete suspended
      ;;
    *)
      if [[ $active == true ]] || ! rotation_marker_absent; then
        [[ $kind:$step == view-pass-rotate:switching || $kind:$step == view-pass-rotate:starting ]] || refuse
      fi
      rotation_dispatch abort
      ;;
  esac
}

rotation_request() {
  local verb=$1 confirmation=${2:-} due step
  case $verb in
    apply) rotation_apply "$confirmation"; return ;;
    rebind) rotation_rebind "$confirmation"; return ;;
    retire) [[ $(rotation_get .kind) == totp-rotate ]] || refuse invalid_request 2 ;;
  esac
  if [[ $(rotation_get .phase) == closed ]]; then
    request_settle || refuse
    if [[ $(rotation_get .outcome) == suspended ]]; then
      [[ $verb != retire ]] || refuse
      [[ $verb != resume ]] || { request_unit_stopped && account_attempts_stopped && rotation_reacquire || refuse; return; }
    fi
    operation_output "$id"
    return
  fi
  rotation_installed_supported && request_unit_stopped && account_attempts_stopped || refuse
  if [[ $(rotation_get .phase) == planning || $(rotation_get .phase) == planned ]]; then
    [[ $verb == resume || $verb == abort ]] || refuse
    [[ $verb == resume ]] || operation_change '.pendingVerb="abort"' || refuse
    rotation_finish || refuse
    operation_output "$id"
    return
  fi
  case $verb in
    verify)
      due=$(rotation_due)
      [[ -n $due ]] || refuse
      [[ $due == maintenance ]] || rotation_live || refuse
      rotation_challenge "$due" || refuse
      operation_output "$id"
      ;;
    abort) rotation_abort ;;
    retire)
      step=$(rotation_get .rotation.step)
      if [[ $step != waiting && $step != archiving && $(rotation_get .rotation.purpose) != retire ]]; then refuse; fi
      if [[ $step == waiting ]]; then
        rotation_proven serving && [[ $(rotation_get .rotation.zeroSecond) == true ]] || refuse
      fi
      rotation_resume retire
      ;;
    resume) rotation_resume resume ;;
    *) refuse ;;
  esac
}

rotation_proof() {
  local result nonce existing due
  rotation_installed_supported || refuse
  due=$(rotation_due) nonce=$(jq -r .nonce <<<"$envelope") result=$(jq -r .result <<<"$envelope")
  [[ -n $due && $(jq -r .phase <<<"$envelope") == "$due" && $(rotation_get .challenge.phase) == "$due" &&
    $(rotation_get .challenge.nonce) == "$nonce" && $(rotation_get .fenceHeld) == true &&
    $(date -u +%s) -lt $(date -u -d "$(rotation_get .challenge.expiresAt)" +%s) ]] || refuse
  existing=$(rotation_get '.proofReceipt.result // empty')
  [[ -z $existing || $existing == "$result" ]] || refuse
  [[ $due == maintenance ]] || rotation_live || refuse
  if [[ -z $existing ]]; then
    operation_change --arg nonce "$nonce" --arg result "$result" '.proofReceipt={nonce:$nonce,result:$result}' || refuse
  fi
  operation_output "$id"
}

rotation_receipt() {
  local digest
  digest=$(jq -r .sha256 <<<"$envelope")
  [[ $(rotation_get .phase) != closed && $(rotation_get .recoveryCopy) != null && $(rotation_get .recoveryCopy.sha256) == "$digest" &&
    $(rotation_export_digest) == "$digest" ]] || refuse
  if [[ $(rotation_get .recoveryCopy.received) != true ]]; then
    operation_change '.recoveryCopy.received=true' || refuse
  fi
  operation_output "$id"
}

rotation_export_stream() {
  rotation_is || refuse
  [[ $(rotation_get .phase) != closed && $(rotation_get .recoveryCopy) != null &&
    $(rotation_export_digest) == "$(rotation_get .recoveryCopy.sha256)" ]] || refuse
  cat "$rotation_secrets/staging/$id/export-$(rotation_get .rotation.purpose).age"
}

rotation_drain() {
  case $(rotation_get .rotation.step) in
    quiescing | quiesced | switching | starting) ;;
    *) [[ $(rotation_get .pendingVerb) == abort ]] && ! rotation_serving || return 0 ;;
  esac
  rotation_intent quiesce || return 1
  # shellcheck source=deploy/vn/scripts/deploy-safety.sh
  (source "$lib/deploy-safety.sh" && aboutme_stop_jobs 600) >/dev/null 2>&1
}

rotation_backends_stopped() {
  local count attempt
  for ((attempt = 0; attempt < 10; attempt++)); do
    count=$(timeout 30 runuser -u postgres -- psql -XAt -v ON_ERROR_STOP=1 --dbname aboutme <<'SQL'
SELECT count(*) FROM pg_stat_activity WHERE usename = 'aboutme_app';
SQL
    ) || return 1
    [[ $count != 0 ]] || return 0
    sleep 1
  done
  return 1
}

rotation_serving_stopped() {
  local unit unit_state exists
  for unit in aboutme-caddy aboutme-server; do
    unit_state=$(systemctl show --all --property=ActiveState --property=Job "$unit.service" 2>/dev/null) || return 1
    [[ $(wc -l <<<"$unit_state") == 2 ]] && grep -qxE 'ActiveState=(inactive|failed)' <<<"$unit_state" &&
      grep -qxF 'Job=' <<<"$unit_state" || return 1
    exists=0
    podman container exists "$unit" >/dev/null 2>&1 || exists=$?
    ((exists == 1)) || return 1
  done
  rotation_backends_stopped
}

rotation_stopped() { systemctl is-active --quiet aboutme-maintenance && rotation_serving_stopped; }

rotation_quiet() {
  # shellcheck source=deploy/vn/scripts/deploy-safety.sh
  (source "$lib/deploy-safety.sh" && aboutme_assert_jobs_stopped && aboutme_edge_start aboutme-maintenance &&
    aboutme_edge_transition aboutme_stop_edge aboutme-caddy aboutme-server) >/dev/null 2>&1 || return 1
  rotation_stopped
}

rotation_quiesce() {
  if [[ $(rotation_get .rotation.purpose) == retire ]] && account_live; then
    rotation_status || return 1
    if ! rotation_zero; then
      rotation_intent restore && rotation_host maintenance-down && rotation_host timers-start && rotation_regressed
      return
    fi
  fi
  rotation_saved && rotation_intent quiesce && rotation_quiet || return 1
  rotation_step quiesced
}

rotation_marker() {
  local stage=switching record
  [[ $(rotation_get .rotation.purpose) == switch ]] || stage=retiring
  rotation_intent marker || return 1
  record=$(jq -c --arg stage "$stage" '{requestId,release,stage:$stage}' <<<"$state") || return 1
  operation_state marker-write "$id" 3<<<"$record" >/dev/null
}

rotation_secret_replace() {
  local exists=0
  rotation_intent secret || return 1
  podman secret rm "$1" >/dev/null 2>&1 || true
  podman secret exists "$1" >/dev/null 2>&1 || exists=$?
  ((exists == 1)) || return 1
  podman secret create "$1" "$rotation_secrets/$1" >/dev/null 2>&1
}

rotation_flags_render() {
  sed -e "s/^TOTP_ACTIVE_KEY_SLOT=.*/TOTP_ACTIVE_KEY_SLOT=$1/" -e "s/^TOTP_PREVIOUS_KEY_SLOT=.*/TOTP_PREVIOUS_KEY_SLOT=$2/" -e '$a\' "$rotation_flags_file" || return 1
  grep -q '^TOTP_PREVIOUS_KEY_SLOT=' "$rotation_flags_file" || printf 'TOTP_PREVIOUS_KEY_SLOT=%s\n' "$2"
}

rotation_flags_write() {
  local target tmp
  target=$(rotation_flags_render "$1" "$2" | sha256sum | cut -d' ' -f1) || return 1
  [[ $(rotation_get .rotation.flagsTarget) == null || $(rotation_get .rotation.flagsTarget) == "$target" ]] || return 1
  operation_set --arg target "$target" '.rotation.flagsTarget=$target' && rotation_intent flags || return 1
  [[ $(sha256sum "$rotation_flags_file" | cut -d' ' -f1) != "$target" ]] || return 0
  rm -f "${rotation_flags_file%/*}"/.flags.* || return 1
  tmp=$(mktemp "${rotation_flags_file%/*}/.flags.XXXXXX") || return 1
  rotation_flags_render "$1" "$2" >"$tmp" && chmod --reference="$rotation_flags_file" "$tmp" &&
    chown --reference="$rotation_flags_file" "$tmp" && sync "$tmp" && mv -fT "$tmp" "$rotation_flags_file" &&
    sync "${rotation_flags_file%/*}" || return 1
}

rotation_written() {
  jq -e 'if .kind=="view-pass-rotate" then .action.newSecretId!=null elif .rotation.purpose=="retire" then .action.previousSlot==null
    else .action.activeKeyId==.action.stagedKeyId end' <<<"$state" >/dev/null
}

rotation_switch() {
  local next slot secret
  if [[ $(rotation_get .rotation.activeWrites) == false ]] && rotation_marker_absent; then
    if ! rotation_stopped; then
      operation_change '.rotation.proofs.maintenance=false' && rotation_quiesce
      return
    fi
    [[ $(rotation_get .rotation.purpose) == retire ]] || rotation_staged || return 1
  fi
  rotation_saved && rotation_quiet || return 1
  rotation_marker && operation_change '.rotation.activeWrites=true' || return 1
  if rotation_written; then
    rotation_step starting
    return
  fi
  if [[ $(rotation_get .kind) == view-pass-rotate ]]; then
    rotation_intent install && rotation_custody install "$id" view-key view-pass-key || return 1
    rotation_secret_replace view-pass-key && secret=$(rotation_secret_id view-pass-key) || return 1
    operation_set --arg secret "$secret" '.action.newSecretId=$secret' || return 1
  elif [[ $(rotation_get .rotation.purpose) == switch ]]; then
    next=$(rotation_get .action.nextSlot) slot=$(rotation_get .action.activeSlot)
    rotation_intent install && rotation_custody install "$id" totp-key "totp-key-$next" || return 1
    rotation_secret_replace "totp-key-$next" && secret=$(rotation_secret_id "totp-key-$next") || return 1
    rotation_flags_write "$next" "$slot" || return 1
    operation_set --arg next "$next" --arg secret "$secret" '.rotation.secretIds[$next]=$secret | .action.previousSlot=.action.activeSlot |
      .action.previousKeyId=.action.activeKeyId | .action.activeSlot=$next | .action.activeKeyId=.action.stagedKeyId |
      .action.credentialsOffActive=null | .action.enrollmentsOffActive=null | .flagsHash=.rotation.flagsTarget | .rotation.flagsTarget=null' || return 1
  else
    slot=$(rotation_get .action.previousSlot)
    rotation_flags_write "$(rotation_get .action.activeSlot)" '' || return 1
    rotation_intent remove-secret || return 1
    podman secret rm "totp-key-$slot" >/dev/null 2>&1 || true
    ! podman secret exists "totp-key-$slot" >/dev/null 2>&1 || return 1
    operation_set --arg slot "$slot" '.rotation.secretIds[$slot]=null | .action.previousSlot=null | .action.previousKeyId=null |
      .flagsHash=.rotation.flagsTarget | .rotation.flagsTarget=null' || return 1
  fi
  rotation_step starting
}

rotation_start() {
  local clock
  rotation_saved && rotation_configured && rotation_quiet && rotation_marker && rotation_intent reload || return 1
  rotation_host reload-live && rotation_marker_absent || return 1
  rotation_intent maintenance-down && rotation_host maintenance-down || return 1
  rotation_intent timers && rotation_host timers-start && rotation_live || return 1
  if [[ $(rotation_get .rotation.purpose) == retire ]]; then
    rotation_step retired
    return
  fi
  clock=$(rotation_clock) || return 1
  operation_set --arg boot "${clock% *}" --argjson at "${clock#* }" '.rotation.switchBootId=$boot | .rotation.switchMonotonic=$at' &&
    rotation_step switched || return 1
  if [[ $(rotation_get .kind) == view-pass-rotate && $(rotation_get .pendingVerb) == abort ]]; then rotation_closed unverified; fi
}

rotation_restore() {
  rotation_marker_absent && rotation_intent restore || return 1
  if ! rotation_serving; then rotation_quiet && rotation_host app-up || return 1; fi
  rotation_host maintenance-down && rotation_intent timers && rotation_host timers-start && rotation_serving || return 1
  if [[ $(rotation_get .kind) == totp-rotate && $(rotation_get .action.previousSlot) != null ]]; then
    rotation_closed suspended
  else
    rotation_closed aborted
  fi
}

rotation_effect() {
  local verb step rc=0
  verb=$(rotation_get .pendingVerb) step=$(rotation_get .rotation.step)
  request_fence && account_attempts_stopped || return 1
  if [[ $verb == abort && $(rotation_get .rotation.activeWrites) == false ]] && rotation_marker_absent; then
    rotation_restore || return 1
  else
    case $verb:$step in
      plan:plan)
        rotation_plan || {
          operation_set '.phase="closed" | .outcome="refused" | .expiresAt=null | .confirmation=null'
          rc=1
        }
        ;;
      apply:plan | resume:plan) [[ $(rotation_get .phase) == accepted ]] && rotation_prepare || return 1 ;;
      resume:quiescing) rotation_quiesce || return 1 ;;
      resume:switching | abort:switching)
        rotation_switch || return 1
        [[ $(rotation_get .rotation.step) != starting ]] || rotation_start || return 1
        ;;
      resume:starting | abort:starting) rotation_start || return 1 ;;
      resume:reencrypting) rotation_reencrypt || return 1 ;;
      resume:waiting) rotation_snapshot || return 1 ;;
      resume:archiving) rotation_archive || return 1 ;;
      *) return 1 ;;
    esac
  fi
  rm -f "$operations_dir/$id/output"
  operation_change '.pendingVerb="none" | .intent="none"' || return 1
  return "$rc"
}
