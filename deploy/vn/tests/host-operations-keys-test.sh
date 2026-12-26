#!/usr/bin/env bash
set -euo pipefail
# shellcheck source=deploy/vn/tests/host-operations-rotation-fixture.sh
source "$(dirname "${BASH_SOURCE[0]}")/host-operations-rotation-fixture.sh"

section=${1:-all}
case $section in
  all | plan | abort | quiesce | switch | reencrypt | suspend | retire | archive | repair) ;;
  *) fail "unknown section: $section" ;;
esac
in_section() { [[ $section == all || $section == "$1" ]]; }

fixture_new main
old_key=$(derived_id totp-key-a)
old_text=$(<"$FIXTURE/etc/secrets/totp-key-a")
retired=$(derived_id totp-key-b)

if in_section plan; then
for reason in previous off-active enrollment floor release-6 release-8 recipient marker status old-caddy; do
  (
    fixture_copy "plan-$reason"
    case $reason in
      previous) sed -i 's/^TOTP_PREVIOUS_KEY_SLOT=/&b/' "$FIXTURE/etc/flags.env" ;;
      off-active) echo '1 0' >"$FIXTURE/off-active" ;;
      enrollment) echo '0 1' >"$FIXTURE/off-active" ;;
      floor) fixture_floor v0.4.2 4002 ;;
      old-caddy) sed -i /^ConditionPathExists=/d "$FIXTURE/quadlets/aboutme-caddy.container" ;;
      release-*) install_release "v0.10.${reason#release-}" "1000${reason#release-}" a ;;
      recipient) printf '{"ageRecipient":"REPLACE_WITH_AGE_RECIPIENT"}\n' >"$FIXTURE/etc/operations.json" ;;
      marker) printf '{}\n' >"$FIXTURE/records/key-change.json" ;;
      status) touch "$FIXTURE/status-broken" ;;
    esac
    if plan totp-rotate; then fail "plan accepted: $reason"; fi
    [[ $(fence_owner) == none && $(<"$FIXTURE/error") == refused ]] || fail "refused plan kept the fence: $reason"
    [[ $reason != release-* || -z $(find "$FIXTURE/records" -name state.json) ]] || fail "refused plan wrote state: $reason"
  )
done
(
  fixture_copy plan-crash
  echo 4 >"$FIXTURE/crash"
  if plan totp-rotate; then fail 'interrupted planning produced a plan'; fi
  [[ $(fence_owner) == none ]] || fail 'interrupted planning kept the fence'
)
fi
other=BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA
hold_fence() { bash "$FIXTURE/lib/fence.sh" lock-for totp_reencrypt v0.10.9 "$other" >/dev/null || fail 'fixture lock'; }
only_record() { basename "$(dirname "$(find "$FIXTURE/records" -name state.json)")"; }
if in_section plan; then
(
  fixture_copy plan-owned
  hold_fence
  if plan totp-rotate; then fail 'plan accepted while another operation owns the fence'; fi
  [[ $(fence_owner) == "$other" && -z $(find "$FIXTURE/records" -name state.json) ]] || fail 'blocked plan left a record'
)
for loss in owner start; do
  (
    fixture_copy "plan-$loss"
    if [[ $loss == owner ]]; then echo "$other" >"$FIXTURE/race-owner"; else touch "$FIXTURE/start-broken"; fi
    if plan totp-rotate; then fail "plan accepted: $loss"; fi
    id=$(only_record)
    [[ $(saved .phase):$(saved .outcome):$(saved .reserved) == closed:refused:false ]] || fail "refused dispatch kept a plan: $loss"
    if [[ $loss == owner ]]; then [[ $(fence_owner) == "$other" ]] || fail 'refused plan released another owner'
    else [[ $(fence_owner) == none ]] || fail 'refused plan kept the fence'; fi
    rm -f "$FIXTURE/race-owner" "$FIXTURE/start-broken"
    fixture_floor v0.9.8 9008
    plan totp-rotate || fail "refused dispatch blocked the next plan: $loss"
  )
done
(
  fixture_copy plan-stale
  echo 1 >"$FIXTURE/crash"
  echo request >"$FIXTURE/crash-side"
  FIXTURE_UNIT=request new-session bash "$FIXTURE/lib/operation-run.sh" request <<<'{"verb":"plan","kind":"totp-rotate"}' >/dev/null 2>&1 || true
  rm "$FIXTURE/crash" "$FIXTURE/crash-side"
  id=$(only_record) stale=$id
  [[ $(saved .phase) == planning ]] || fail 'interrupted plan request state'
  if plan totp-rotate; then fail 'plan accepted while another is planning'; fi
  edit_saved '.planningDeadline="2000-01-01T00:00:00Z"'
  plan totp-rotate || fail 'expired planning blocked the next plan'
  bash "$FIXTURE/lib/operation-run.sh" prune || fail 'prune refused'
  [[ $(saved .phase) == planned ]] || fail 'prune closed a current plan'
  id=$stale
  [[ $(saved .phase):$(saved .outcome):$(saved .reserved) == closed:refused:false ]] || fail 'prune kept expired planning'
)
fi
plan totp-rotate || fail "plan refused: $(cat "$FIXTURE/error" "$FIXTURE/unit-errors" 2>/dev/null)"
[[ $(fence_owner) == none && $(saved .phase) == planned ]] || fail 'plan state'
[[ $(saved .action.nextSlot):$(saved .action.activeKeyId):$(saved .action.credentialsOffActive) == "b:$old_key:0" ]] || fail 'plan fields'
confirmation="rotate-totp:$id:v0.10.9:a:b"
[[ $(saved .confirmation) == "$confirmation" ]] || fail 'confirmation text'
for text in "rotate-totp:$id:v0.10.9:b:a" "rotate-totp:$id:v0.10.10:a:b" "end-all-view-passes:$id:v0.10.9" "$confirmation:x"; do
  if confirm apply "$text"; then fail "wrong confirmation accepted: $text"; fi
done
if in_section plan; then
for old in 6 8; do
  (
    fixture_copy "floor-$old"
    install_release "v0.10.$old" "1000$old" a
    before=$(sha256sum <"$FIXTURE/records/$id/state.json")
    if confirm apply "$confirmation"; then fail "apply accepted on v0.10.$old"; fi
    for verb in resume verify abort; do
      if request "$verb"; then fail "$verb accepted on v0.10.$old"; fi
    done
    [[ $before == "$(sha256sum <"$FIXTURE/records/$id/state.json")" && $(fence_owner) == none ]] || fail "v0.10.$old changed state"
  )
done
for drift in flags release secret expiry off-active; do
  (
    fixture_copy "drift-$drift"
    case $drift in
      flags) echo 'MCP_ENABLED=true' >>"$FIXTURE/etc/flags.env" ;;
      release) install_release v0.10.10 10010 b ;;
      secret) echo secret99 >"$FIXTURE/podman/totp-key-a.id" ;;
      expiry) edit_saved '.expiresAt="2000-01-01T00:00:00Z"' ;;
      off-active) echo '1 0' >"$FIXTURE/off-active" ;;
    esac
    confirm apply "$confirmation" || true
    [[ $(saved .rotation.step) == plan && ! -e $FIXTURE/etc/secrets/staging ]] || fail "stale plan staged a key: $drift"
  )
done
(
  fixture_copy apply-owned
  hold_fence
  if confirm apply "$confirmation"; then fail 'apply accepted while another operation owns the fence'; fi
  [[ $(saved .phase) == planned && $(fence_owner) == "$other" ]] || fail 'apply was accepted without the fence'
)
(
  fixture_copy apply-race
  touch "$FIXTURE/drift-on-lock"
  if confirm apply "$confirmation"; then fail 'apply accepted a change made before the lock'; fi
  [[ $(saved .phase) == planned && $(fence_owner) == none ]] || fail 'refused apply kept the fence'
)
(
  fixture_copy apply-origin
  # shellcheck disable=SC2329
  apply_crash() { request_crash apply "$confirmation"; }
  # shellcheck disable=SC2329
  accepted_owned() {
    [[ $(saved .phase) != accepted || $(fence_owner) == "$id" ]] || return 1
    [[ $(saved .phase) != planned ]] || confirm apply "$confirmation" || return 1
    [[ $(saved .phase) != accepted ]] || request resume || return 1
    [[ $(saved .rotation.step) == staged && $(fence_owner) == "$id" ]]
  }
  crash_each apply apply_crash accepted_owned
)
echo 'TOTP plan and confirmation passed'
fi

abort_closed() {
  request abort && request abort || return 1
  [[ $(saved .phase):$(saved .outcome) == closed:aborted && $(fence_owner) == none && ! -e $FIXTURE/etc/secrets/staging/$id ]] || return 1
  [[ -e $FIXTURE/units/aboutme-server && -e $FIXTURE/units/timers && ! -e $FIXTURE/units/aboutme-maintenance && $(derived_id totp-key-a) == "$old_key" ]]
}
if in_section abort; then
(
  fixture_copy stage-origin
  # shellcheck disable=SC2329
  apply_plan() { confirm apply "$confirmation"; }
  # shellcheck disable=SC2329
  staged_same() {
    local before=''
    if [[ -e $FIXTURE/etc/secrets/staging/$id/totp-key ]]; then before=$(sha256sum <"$FIXTURE/etc/secrets/staging/$id/totp-key"); fi
    [[ $(saved .rotation.step) != plan ]] || request resume || return 1
    [[ $(saved .rotation.step) == staged && $(saved .recoveryCopy.received) == false ]] || return 1
    [[ -z $before || $before == "$(sha256sum <"$FIXTURE/etc/secrets/staging/$id/totp-key")" ]] || return 1
    [[ $(export_copy | sha256sum | cut -d' ' -f1) == "$(saved .recoveryCopy.sha256)" ]]
  }
  crash_each stage apply_plan staged_same
)
echo 'TOTP staging crash boundaries passed'

(
  fixture_copy early-abort
  confirm apply "$confirmation" || fail 'apply refused'
  request abort || fail 'staged abort refused'
  request abort || fail 'abort release refused'
  [[ $(saved .phase):$(saved .outcome) == closed:aborted && $(fence_owner) == none ]] || fail 'abort did not close'
  [[ ! -e $FIXTURE/etc/secrets/staging/$id && -e $FIXTURE/units/timers && $(derived_id totp-key-a) == "$old_key" ]] || fail 'abort kept staging or lost the key'
  if request retire; then [[ $(saved .outcome) == aborted ]] || fail 'aborted request restarted'; fi
)
for drift in flags release secret; do
  (
    fixture_copy "abort-$drift"
    confirm apply "$confirmation" || fail 'apply refused'
    take_copy
    case $drift in
      flags) echo 'MCP_ENABLED=true' >>"$FIXTURE/etc/flags.env" ;;
      release) install_release v0.10.10 10010 b ;;
      secret) echo secret99 >"$FIXTURE/podman/db-app-password.id" ;;
    esac
    if request resume; then fail "resume accepted drift: $drift"; fi
    abort_closed || fail "drift blocked an abort before active writes: $drift"
  )
done
for verb in resume abort; do
  (
    fixture_copy "abort-save-$verb"
    confirm apply "$confirmation" || fail 'apply refused'
    staged=$(saved .action.stagedKeyId)
    echo '.phase=="closed"' >"$FIXTURE/fail-save"
    request abort || fail 'abort dispatch refused'
    [[ $(saved .phase) == prepared && $(fence_owner) == "$id" && -e $FIXTURE/etc/secrets/staging/$id/totp-key ]] || fail 'failed closing save discarded staging'
    rm "$FIXTURE/fail-save"
    if [[ $verb == abort ]]; then abort_closed || fail 'abort after a failed save'
    else
      advance quiesced
      [[ $(saved .action.stagedKeyId) == "$staged" ]] || fail 'resume after a failed save changed the staged key'
    fi
  )
done
(
  fixture_copy missing-staged
  confirm apply "$confirmation" || fail 'apply refused'
  take_copy
  rm -f "$FIXTURE/etc/secrets/staging/$id/totp-key"
  if request resume; then fail 'resume accepted a missing staged key'; fi
  [[ $(saved .rotation.step):$(saved .rotation.activeWrites) == staged:false && ! -e $FIXTURE/records/key-change.json ]] || fail 'missing staged key advanced'
  abort_closed || fail 'missing staged key blocked abort'
)
echo 'TOTP abort before active writes passed'
fi

confirm apply "$confirmation" || fail 'apply refused'
[[ $(saved .rotation.step) == staged && $(saved .recoveryCopy.received) == false && $(fence_owner) == "$id" ]] || fail 'staging state'
[[ -f $FIXTURE/etc/secrets/archive/$retired ]] || fail 'retired slot contents not archived before reuse'
confirm apply "$confirmation" || fail 'duplicate apply refused'
[[ $(saved .rotation.step) == staged ]] || fail 'duplicate apply restarted work'
staged=$(saved .action.stagedKeyId)
request resume || fail 'resume without a receipt refused'
[[ $(saved .challenge) == null && $(saved .rotation.step) == staged ]] || fail 'missing recovery receipt advanced'
if receipt "$(printf '%064d' 0)"; then fail 'wrong recovery digest accepted'; fi
export_copy >"$FIXTURE/copy-1"
export_copy >"$FIXTURE/copy-2"
cmp -s "$FIXTURE/copy-1" "$FIXTURE/copy-2" || fail 'lost reply produced another export'
take_copy
receipt "$(sha256sum "$FIXTURE/copy-1" | cut -d' ' -f1)" || fail 'duplicate receipt refused'
echo 'TOTP staging and recovery receipt passed'

ready_proof prepared
prove pass || fail 'identical proof refused'
if prove fail; then fail 'contradictory proof accepted'; fi
if in_section quiesce; then
(
  fixture_copy quiesce-origin
  # shellcheck disable=SC2329
  quiesced() {
    [[ $(saved .rotation.step) != quiescing ]] || request resume || return 1
    [[ $(saved .rotation.step) == quiesced && -e $FIXTURE/units/aboutme-maintenance && ! -e $FIXTURE/units/aboutme-server &&
      ! -e $FIXTURE/units/aboutme-caddy && ! -e $FIXTURE/units/timers && $(fence_owner) == "$id" ]]
  }
  crash_each quiesce resume_unit quiesced
  : >"$FIXTURE/order"
  request resume || fail 'quiescence refused'
  [[ $(grep -xE 'drain|workload' "$FIXTURE/order" | head -n2 | tr '\n' ' ') == 'drain workload ' ]] || fail 'jobs drained after the workload lock'
  ! grep -q nested "$FIXTURE/order" || fail 'nested lock'
  # shellcheck disable=SC2329
  abort_unit() { request abort; }
  # shellcheck disable=SC2329
  resumed_after_abort() {
    if [[ $(saved .phase) == closed ]]; then abort_closed; return; fi
    request resume || return 1
    [[ $(saved .rotation.step) == quiesced && $(saved .action.stagedKeyId) == "$staged" ]] || return 1
    [[ -f $FIXTURE/etc/secrets/staging/$id/totp-key && -e $FIXTURE/units/aboutme-maintenance && ! -e $FIXTURE/units/aboutme-server ]]
  }
  crash_each interrupted-abort abort_unit resumed_after_abort
  (
    fixture_copy quiesced-drift
    echo 'MCP_ENABLED=true' >>"$FIXTURE/etc/flags.env"
    abort_closed || fail 'drift blocked an abort under maintenance'
  )
  request abort || fail 'maintenance abort refused'
  request abort || fail 'maintenance abort release refused'
  [[ $(saved .outcome) == aborted && -e $FIXTURE/units/aboutme-server && -e $FIXTURE/units/timers && ! -e $FIXTURE/units/aboutme-maintenance ]] ||
    fail 'abort did not restore serving'
  [[ $(<"$FIXTURE/etc/secrets/totp-key-a") == "$old_text" ]] || fail 'abort changed the active key'
)
(
  fixture_copy backend-alive
  echo 1 >"$FIXTURE/backends"
  request resume || fail 'resume with a live backend refused'
  [[ $(saved .rotation.step) == quiescing && $(fence_owner) == "$id" ]] || fail 'live backend proved quiescence'
)
fi
advance quiesced
if in_section quiesce; then
(
  fixture_copy maintenance-reboot
  ready_proof maintenance
  rm "$FIXTURE/units/aboutme-maintenance" || fail 'maintenance was not running before the reboot'
  edit_saved '.rotation.proofs.maintenance=false | .challenge=null | .proofReceipt=null'
  for unit in aboutme-web aboutme-server aboutme-caddy; do cat "$FIXTURE/release.json" >"$FIXTURE/units/$unit"; done
  request resume || fail 'reboot before the switch refused'
  [[ $(saved .rotation.step) == quiesced && ! -e $FIXTURE/units/aboutme-server ]] || fail 'reboot before the switch kept serving'
)
(
  fixture_copy switching-reboot
  ready_proof maintenance
  edit_saved '.rotation.step="switching" | .phase="switching" | .rotation.proofs.maintenance=true | .challenge=null | .proofReceipt=null'
  fixture_boot
  [[ -e $FIXTURE/units/aboutme-server ]] || fail 'reboot without a marker did not serve'
  request resume || fail 'reboot at the switch refused'
  [[ $(saved .rotation.step):$(saved .rotation.proofs.maintenance):$(saved .rotation.activeWrites) == quiesced:false:false ]] || fail 'old maintenance proof reused after serving'
  [[ ! -e $FIXTURE/records/key-change.json && ! -e $FIXTURE/units/aboutme-server && $(derived_id totp-key-b) == "$retired" ]] || fail 'keys changed without a new proof'
  request resume || fail 'resume after a second quiescence refused'
  [[ $(saved .challenge.phase) == maintenance ]] || fail 'no new maintenance challenge'
)
echo 'TOTP quiescence passed'
fi

ready_proof maintenance
# shellcheck disable=SC2329
switched() {
  local verb
  if [[ $(saved .rotation.step) != switched ]]; then
    if [[ $(saved .rotation.activeWrites) == true ]] && request abort; then return 1; fi
    for verb in resume resume; do [[ $(saved .rotation.step) == switched ]] || request "$verb" || return 1; done
  fi
  [[ $(saved .rotation.step) == switched && ! -e $FIXTURE/records/key-change.json && $(fence_owner) == "$id" ]] || return 1
  [[ $(derived_id totp-key-b) == "$staged" && $(derived_id totp-key-a) == "$old_key" ]] || return 1
  cmp -s "$FIXTURE/etc/secrets/totp-key-b" "$FIXTURE/podman/totp-key-b" || return 1
  grep -qx TOTP_ACTIVE_KEY_SLOT=b "$FIXTURE/etc/flags.env" && grep -qx TOTP_PREVIOUS_KEY_SLOT=a "$FIXTURE/etc/flags.env" || return 1
  [[ $(<"$FIXTURE/state/flags.served.sha256") == "$(sha256sum "$FIXTURE/etc/flags.env" | cut -d' ' -f1)" ]] || return 1
  grep -qx 'Secret=totp-key-b,type=env,target=TOTP_ACTIVE_KEY' "$FIXTURE/quadlets/aboutme-server.container" || return 1
  [[ -e $FIXTURE/units/aboutme-server && -e $FIXTURE/units/timers && ! -e $FIXTURE/units/aboutme-maintenance ]]
}
if in_section switch; then
(
  fixture_new flags-ending
  printf 'TOTP_ENROLLMENT_ENABLED=true\nTOTP_ACTIVE_KEY_SLOT=a\nSIGN_IN_TO_VIEW_ENABLED=true' >"$FIXTURE/etc/flags.env"
  fixture_served
  (
    fixture_copy flags-writer
    sed -i '/TOTP_PREVIOUS_KEY_SLOT=%s/s/%s/%s,/' "$FIXTURE/lib/operation-rotation.sh"
    if plan totp-rotate; then fail 'plan accepted a flags file that the switch would corrupt'; fi
    stops_nothing || fail 'refused flags stopped something'
  )
  plan totp-rotate && confirm apply "$(saved .confirmation)" || fail 'flags without a final newline refused'
  advance closed
  [[ $(saved .outcome) == complete ]] || fail 'flags without a final newline did not finish'
  [[ $(<"$FIXTURE/etc/flags.env") == $'TOTP_ENROLLMENT_ENABLED=true\nTOTP_ACTIVE_KEY_SLOT=b\nSIGN_IN_TO_VIEW_ENABLED=true\nTOTP_PREVIOUS_KEY_SLOT=' ]] || fail 'flags without a final newline were damaged'
)
crash_each switch resume_unit switched
echo 'TOTP switch crash boundaries passed'

(
  fixture_copy marker-origin
  touch "$FIXTURE/broken-image"
  jq -r .server_image "$FIXTURE/release.json" >"$FIXTURE/broken-image"
  request resume || fail "resume refused at line $LINENO"
  [[ $(saved .rotation.step) == starting && ! -e $FIXTURE/units/aboutme-server && $(fence_owner) == "$id" ]] || fail 'failed start released maintenance'
  rm "$FIXTURE/broken-image"
  jq -c '{requestId,release,stage:"switching"}' "$FIXTURE/records/$id/state.json" >"$FIXTURE/marker"
  for event in retention boot; do
    (
      fixture_copy "marker-$event"
      cat "$FIXTURE/marker" >"$FIXTURE/records/key-change.json"
      "fixture_$event"
      [[ -e $FIXTURE/records/key-change.json ]] || fail "$event ran without the marker"
      [[ $event != retention || -e $FIXTURE/units/aboutme-maintenance ]] || fail 'retention under the marker stopped maintenance'
      [[ ! -e $FIXTURE/run/crowdsec-retention-failed && ! -e $FIXTURE/units/aboutme-server && ! -e $FIXTURE/units/aboutme-caddy ]] || fail "$event under the marker"
      request resume || fail "resume refused after $event under the marker"
      switched || fail "$event under the marker blocked recovery"
    )
  done
  for shape in malformed symlink other missing; do
    (
      fixture_copy "marker-$shape"
      marker=$FIXTURE/records/key-change.json
      rm -f "$marker"
      case $shape in
        malformed) printf '{"requestId":\n' >"$marker" ;;
        symlink) ln -s "$FIXTURE/marker" "$marker" ;;
        other) jq -c '.requestId="AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"' "$FIXTURE/marker" >"$marker" ;;
      esac
      request resume || true
      if [[ $shape == missing ]]; then switched || fail 'missing marker blocked the owner'
      else
        [[ $(saved .rotation.step) == starting && ! -e $FIXTURE/units/aboutme-server && $(fence_owner) == "$id" ]] || fail "$shape marker started the app"
        [[ -e $marker || -L $marker ]] || fail "$shape marker removed"
        fixture_boot
        [[ ! -e $FIXTURE/run/crowdsec-retention-failed && ! -e $FIXTURE/units/aboutme-server && ! -e $FIXTURE/units/aboutme-caddy ]] || fail "reboot under a $shape marker"
      fi
    )
  done
)
echo 'TOTP marker cases passed'
fi

request resume || fail 'switch refused'
switched || fail 'switch incomplete'
if in_section reencrypt; then
(
  fixture_copy partial
  echo '4 1' >"$FIXTURE/off-active-after"
  request resume || fail 'first batch refused'
  [[ $(saved .rotation.step):$(saved .action.credentialsOffActive):$(saved .action.enrollmentsOffActive) == reencrypting:4:1 ]] || fail 'partial batch reported complete'
  if request retire; then fail 'retired with rows off the active key'; fi
  touch "$FIXTURE/status-broken"
  echo '0 0' >"$FIXTURE/off-active-after"
  request resume || fail "resume refused at line $LINENO"
  [[ $(saved .rotation.step):$(saved .action.credentialsOffActive) == reencrypting:null ]] || fail 'failed status proved zero'
  rm "$FIXTURE/status-broken"
  jq -cn '{job:"totp-key-reencrypt",success:false,result:{CredentialsReencrypted:0,EnrollmentsReencrypted:0,EnrollmentsExpiredDeleted:0,
    CredentialsOffActiveKey:1,EnrollmentsOffActiveKey:0,Batches:1,DurationMilliseconds:1,LimitReached:false,
    DecryptFailures:[{Kind:"credential",ID:"018f5b6a-9a3e-7c21-8b1e-000000000030"}]}}' >"$FIXTURE/reencrypt-output"
  echo 1 >"$FIXTURE/reencrypt-rc"
  request resume || fail "resume refused at line $LINENO"
  [[ $(saved .rotation.failureCount) == 1 && $(saved .rotation.step) == reencrypting && $(derived_id totp-key-a) == "$old_key" ]] || fail 'decrypt failure lost evidence or a key'
  echo 0 >"$FIXTURE/reencrypt-rc"
  request resume || fail "resume refused at line $LINENO"
  [[ $(saved .rotation.step) == reencrypting ]] || fail 'success flag and exit disagreement accepted'
  head -c 2200000 /dev/zero | tr '\0' ' ' >"$FIXTURE/reencrypt-output"
  request resume || fail "resume refused at line $LINENO"
  [[ $(saved .rotation.step) == reencrypting && ! -e $FIXTURE/run/operation-$id ]] || fail 'oversized re-encryption output accepted or kept'
  rm "$FIXTURE/reencrypt-output"
  request resume || fail "resume refused at line $LINENO"
  [[ $(saved .rotation.step) == waiting && $(saved .rotation.zeroFirst) == true ]] || fail 'next pass did not finish'
)
echo 'TOTP partial batches passed'
fi

advance waiting
[[ $(saved .rotation.zeroFirst):$(saved .rotation.zeroSecond) == true:false ]] || fail 'first zero snapshot'
ready_proof serving
if request retire; then fail 'retired before the second snapshot'; fi
request resume || fail "resume refused at line $LINENO"
[[ $(saved .rotation.zeroSecond) == false ]] || fail 'second snapshot ignored the wait'
if in_section reencrypt; then
(
  fixture_copy regress
  echo 1600 >"$FIXTURE/monotonic"
  echo '0 1' >"$FIXTURE/off-active"
  request resume || fail "resume refused at line $LINENO"
  [[ $(saved .rotation.step):$(saved .rotation.zeroFirst):$(saved .rotation.proofs.serving) == reencrypting:false:false ]] || fail 'later row kept zero evidence'
)
(
  fixture_copy reboot
  echo 018f5b6a-9a3e-7c21-8b1e-000000000002 >"$FIXTURE/boot"
  echo 9000 >"$FIXTURE/monotonic"
  request resume || fail "resume refused at line $LINENO"
  [[ $(saved .rotation.zeroSecond) == false ]] || fail 'reboot kept the old wait'
  echo 9700 >"$FIXTURE/monotonic"
  request resume || fail "resume refused at line $LINENO"
  [[ $(saved .rotation.zeroSecond) == true ]] || fail 'reboot wait never finished'
)
echo 'TOTP zero snapshots passed'
fi

if in_section suspend; then
(
  fixture_copy suspended
  request abort || fail 'suspension refused'
  [[ $(saved .phase):$(saved .outcome):$(saved .reserved) == closed:suspended:true && $(fence_owner) == none ]] || fail 'suspension state'
  [[ $(derived_id totp-key-a) == "$old_key" && $(derived_id totp-key-b) == "$staged" ]] || fail 'suspension lost a key'
  if (plan totp-rotate); then fail 'new rotation accepted while one is suspended'; fi
  (
    fixture_copy suspended-race
    touch "$FIXTURE/drift-on-lock"
    if request resume; then fail 'suspended resume accepted a change made before the lock'; fi
    [[ $(saved .phase):$(saved .outcome):$(fence_owner) == closed:suspended:none ]] || fail 'refused suspended resume kept the fence'
  )
  for broken in record secret; do
    (
      fixture_copy "suspended-$broken"
      case $broken in
        record) rm "$FIXTURE/state/flags.served.sha256" ;;
        secret) rm "$FIXTURE/podman/smtp-password.id" ;;
      esac
      if request resume; then fail "suspended resume accepted a bad preflight: $broken"; fi
      [[ $(saved .phase):$(saved .outcome):$(fence_owner) == closed:suspended:none ]] || fail "refused suspended resume kept the fence: $broken"
    )
  done
  # shellcheck disable=SC2329
  rebind_completes() {
    if request resume; then fail "resume accepted drift before rebind: $1"; fi
    confirm rebind "$2" || fail "rebind refused after $1"
    [[ $(saved .flagsHash) == "$(sha256sum "$FIXTURE/etc/flags.env" | cut -d' ' -f1)" &&
      $(saved .dbSecretId) == "$(<"$FIXTURE/podman/db-app-password.id")" && $(saved .rotation.zeroFirst) == false ]] ||
      fail "rebind kept old metadata after $1"
    request resume || fail "resume refused after rebinding $1"
    advance closed
    [[ $(saved .outcome) == complete ]] || fail "rotation did not finish after $1"
  }
  # shellcheck disable=SC2329
  change_while_suspended() {
    case $1 in
      flags) echo 'MCP_ENABLED=false' >>"$FIXTURE/etc/flags.env" && fixture_served ;;
      database) echo secret99 >"$FIXTURE/podman/db-app-password.id" ;;
    esac
  }
  (
    fixture_copy rebind-same-release
    change_while_suspended flags
    rebind_completes 'deployed flags on the same release' "resume-totp:$id:v0.10.9:$staged:$old_key"
  )
  (
    fixture_copy suspended-resume
    request resume || fail 'suspended resume refused'
    [[ $(saved .phase) == waiting && $(fence_owner) == "$id" && $(saved .rotation.proofs.serving) == false ]] || fail 'suspended resume state'
  )
  text="resume-totp:$id:v0.10.10:$staged:$old_key"
  if confirm rebind "$text"; then fail 'rebind accepted without the live release'; fi
  release_doc v0.10.10 10010 b >"$FIXTURE/release.json"
  for unit in aboutme-web aboutme-server aboutme-caddy; do cat "$FIXTURE/release.json" >"$FIXTURE/units/$unit"; done
  if request resume; then fail 'automatic resume accepted release drift'; fi
  for wrong in "resume-totp:$id:v0.10.10:$old_key:$staged" "resume-totp:$id:v0.10.9:$staged:$old_key"; do
    if confirm rebind "$wrong"; then fail 'wrong rebind confirmation accepted'; fi
  done
  for drift in undeployed mapping key-secret; do
    (
      fixture_copy "rebind-$drift"
      case $drift in
        undeployed) echo 'MCP_ENABLED=false' >>"$FIXTURE/etc/flags.env" ;;
        mapping)
          sed -i -e 's/^TOTP_ACTIVE_KEY_SLOT=.*/TOTP_ACTIVE_KEY_SLOT=a/' -e 's/^TOTP_PREVIOUS_KEY_SLOT=.*/TOTP_PREVIOUS_KEY_SLOT=b/' "$FIXTURE/etc/flags.env"
          fixture_served
          ;;
        key-secret) echo secret99 >"$FIXTURE/podman/totp-key-a.id" ;;
      esac
      before=$(sha256sum <"$FIXTURE/records/$id/state.json")
      if confirm rebind "$text"; then fail "rebind accepted drift: $drift"; fi
      [[ $before == "$(sha256sum <"$FIXTURE/records/$id/state.json")" ]] || fail "refused rebind wrote state: $drift"
    )
  done
  for drift in flags database; do
    (
      fixture_copy "rebind-$drift"
      change_while_suspended "$drift"
      rebind_completes "a changed $drift" "$text"
    )
  done
  before=$(cat "$FIXTURE/etc/flags.env" "$FIXTURE"/etc/secrets/totp-key-? "$FIXTURE/fence.json" | sha256sum)
  confirm rebind "$text" || fail 'confirmed rebind refused'
  confirm rebind "$text" || fail 'identical rebind refused'
  [[ $before == "$(cat "$FIXTURE/etc/flags.env" "$FIXTURE"/etc/secrets/totp-key-? "$FIXTURE/fence.json" | sha256sum)" ]] || fail 'rebind changed the ring, flags or floor'
  [[ $(saved .release.release_tag):$(saved .rotation.zeroFirst):$(saved .outcome) == v0.10.10:false:suspended ]] || fail 'rebind kept zero evidence'
  request resume || fail 'rebound resume refused'
  advance closed
  [[ $(saved .outcome) == complete ]] || fail 'rebound rotation did not finish'
)
echo 'TOTP suspension and rebind passed'
fi

advance archived
[[ $(saved .recoveryCopy.received) == false && $(saved .rotation.purpose) == retire ]] || fail 'retirement reused the switch receipt'
[[ $(<"$FIXTURE/etc/secrets/archive/$old_key") == "$old_text" ]] || fail 'previous key not archived'
export_copy >"$work/retire-export"
if in_section retire; then
(
  fixture_copy retire-regress
  take_copy
  echo '2 0' >"$FIXTURE/off-active"
  request resume || fail 'retirement window refused'
  [[ $(saved .rotation.step):$(saved .rotation.purpose):$(saved .rotation.zeroFirst):$(saved .recoveryCopy) == reencrypting:switch:false:null ]] || fail 'late rows did not return to re-encryption'
  [[ -e $FIXTURE/units/aboutme-server && -e $FIXTURE/units/timers && ! -e $FIXTURE/units/aboutme-maintenance && $(fence_owner) == "$id" ]] || fail 'late rows stopped serving'
  [[ $(derived_id totp-key-a) == "$old_key" ]] || fail 'late rows lost the previous key'
  advance closed
  [[ $(saved .outcome) == complete && $(<"$FIXTURE/etc/secrets/archive/$old_key") == "$old_text" ]] || fail 'late rows blocked completion'
)
fi
advance quiesced
ready_proof maintenance
# shellcheck disable=SC2329
retired_once() {
  if [[ $(saved .rotation.step) != retired ]]; then
    if [[ $(saved .rotation.activeWrites) == true ]] && request abort; then return 1; fi
    request resume && { [[ $(saved .rotation.step) == retired ]] || request resume; } || return 1
  fi
  [[ $(saved .rotation.step) == retired && ! -e $FIXTURE/podman/totp-key-a && $(derived_id totp-key-b) == "$staged" ]] || return 1
  [[ $(<"$FIXTURE/etc/secrets/archive/$old_key") == "$old_text" && ! -e $FIXTURE/records/key-change.json && $(fence_owner) == "$id" ]] || return 1
  grep -qx TOTP_ACTIVE_KEY_SLOT=b "$FIXTURE/etc/flags.env" && grep -qx 'TOTP_PREVIOUS_KEY_SLOT=' "$FIXTURE/etc/flags.env" || return 1
  [[ $(<"$FIXTURE/state/flags.served.sha256") == "$(sha256sum "$FIXTURE/etc/flags.env" | cut -d' ' -f1)" ]] || return 1
  ! grep -q TOTP_PREVIOUS_KEY "$FIXTURE/quadlets/aboutme-server.container"
}
if in_section retire; then
crash_each retire resume_unit retired_once
fi
advance closed
[[ $(saved .outcome) == complete && $(fence_owner) == none && ! -e $FIXTURE/etc/secrets/staging/$id ]] || fail 'completion state'
before=$(sha256sum "$FIXTURE/records/$id/state.json")
for verb in resume retire verify abort; do request "$verb" || fail "completed $verb refused"; done
[[ $before == "$(sha256sum "$FIXTURE/records/$id/state.json")" ]] || fail 'completed request wrote state'
no_key_in_captures || fail 'key bytes reached a captured argument, log, unit or record'
[[ $(jq -r .minimum_release "$FIXTURE/fence.json") == 9008 ]] || fail 'the floor changed'
plan totp-rotate || fail 'next rotation refused after completion'
echo 'TOTP retirement and completion passed'

if in_section archive; then
archive() { bash "$FIXTURE/lib/operation-archive.sh" "$@" 2>/dev/null; }
fresh() { rm -rf "$work/restore"; mkdir -m 0700 "$work/restore"; }
base64 -d "$work/main/copy-1" >"$work/switch.tar"
base64 -d "$work/retire-export" >"$work/retire.tar"
for purpose in switch retire; do
  fresh
  archive unpack "$work/restore" <"$work/$purpose.tar" || fail "$purpose archive refused"
  [[ ! -e $work/restore/keys/view && $(jq -r '.viewKeys[].restoreState' "$work/restore/manifest.json" | sort -u) == retired ]] || fail 'restore kept a view key'
  [[ $(printf '%s\n%s\n%s\n' "$old_key" "$staged" "$old_key" | archive ring "$work/restore" | jq -cS .) == \
    "{\"active\":{\"keyId\":\"$staged\",\"slot\":\"b\"},\"previous\":{\"keyId\":\"$old_key\",\"slot\":\"a\"}}" ]] || fail "$purpose ring selection"
  [[ $(archive ring "$work/restore" </dev/null | jq -r .active.keyId) == "$staged" ]] || fail 'empty inventory ring'
  if printf '%s\n' "$retired" | archive ring "$work/restore"; then fail 'historical key guessed into the ring'; fi
  if printf '%s\n%s\n%s\n' "$old_key" "$staged" "$retired" | archive ring "$work/restore"; then fail 'three row keys accepted'; fi
  [[ $(<"$work/restore/keys/totp/$old_key") == "$old_text" ]] || fail "$purpose archive lost the old key"
done
[[ -e $work/restore/keys/totp/$retired ]] || fail 'older archived key missing from the export'
python3 - "$work/switch.tar" "$work/malformed" <<'PY'
import copy, io, json, os, sys, tarfile
source, out = sys.argv[1:]
os.mkdir(out)
data = open(source, 'rb').read()
with tarfile.open(fileobj=io.BytesIO(data)) as tar:
    entries = [(m.name, tar.extractfile(m).read()) for m in tar]
manifest = json.loads(entries[0][1])
def pack(name, items, raw=None):
    buffer = io.BytesIO()
    with tarfile.open(fileobj=buffer, mode='w', format=tarfile.USTAR_FORMAT) as tar:
        for item in items:
            info = tarfile.TarInfo(item[0]); info.size = len(item[1]); info.mode = 0o400
            if len(item) > 2: info.type = item[2]; info.linkname = '/etc/passwd'; info.size = 0
            tar.addfile(info, io.BytesIO(item[1]))
    open(out+'/'+name, 'wb').write(buffer.getvalue())
def changed(name, edit):
    m = copy.deepcopy(manifest); edit(m)
    pack(name, [('manifest.json', json.dumps(m, separators=(',', ':')).encode())]+entries[1:])
pack('missing-file', entries[:-1])
pack('duplicate-entry', entries+[entries[-1]])
pack('unlisted-file', entries+[('keys/totp/extra', b'x')])
pack('traversal', entries[:-1]+[('../'+entries[-1][0], entries[-1][1])])
pack('absolute', entries[:-1]+[('/'+entries[-1][0], entries[-1][1])])
pack('symlink', entries[:-1]+[(entries[-1][0], b'', tarfile.SYMTYPE)])
pack('wrong-bytes', entries[:-1]+[(entries[-1][0], b'A'*43)])
pack('newline', entries[:-1]+[(entries[-1][0], entries[-1][1]+b'\n')])
pack('repeated-field', [('manifest.json', entries[0][1][:-1]+b',"schemaVersion":1}')]+entries[1:])
changed('unknown-version', lambda m: m.update(schemaVersion=2))
changed('extra-field', lambda m: m.update(extra=1))
changed('live-view-key', lambda m: m['viewKeys'][0].update(restoreState='live'))
changed('missing-view-key', lambda m: m.update(viewKeys=[]))
changed('slot-conflict', lambda m: m['totpAfter']['previous'].update(slot='b'))
changed('ring-transition', lambda m: m.update(purpose='retire'))
changed('host-path', lambda m: m['files'][0].update(path='/etc/aboutme/secrets/totp-key-a'))
open(out+'/trailing', 'wb').write(data+b'trailing')
open(out+'/truncated', 'wb').write(data[:-512])
open(out+'/oversized', 'wb').write(data+b'\0'*9000000)
PY
for malformed in "$work"/malformed/*; do
  fresh
  if archive unpack "$work/restore" <"$malformed"; then fail "malformed archive accepted: ${malformed##*/}"; fi
  [[ -z $(ls -A "$work/restore") ]] || fail "malformed archive left files: ${malformed##*/}"
done
fresh
touch "$work/restore/existing"
if archive unpack "$work/restore" <"$work/switch.tar"; then fail 'restore extracted over existing files'; fi
echo 'recovery archive validation and restore passed'
fi

if in_section repair; then
fixture_new repair
plan totp-rotate && confirm apply "$(saved .confirmation)" || fail 'repair fixture plan'
staged=$(saved .action.stagedKeyId) old_key=$(saved .action.activeKeyId)
advance quiesced
new_release=$(release_doc v0.10.10 10010 b | jq -c '{release_tag,server_image,web_image,caddy_image,migrations:[1,2,3],documents:[1,2]}')
repair() { FIXTURE_UNIT=$1 new-session bash "$FIXTURE/bundle/operation-repair.sh" apply "$id" "$FIXTURE/bundle" >"$FIXTURE/reply" 2>"$FIXTURE/error"; }
replan() { jq -c "$1" "$FIXTURE/repair.json" >"$FIXTURE/bundle/repair.json"; }
fixture_bundle "$FIXTURE/bundle" "$new_release"
for refusal in image retained-image lost-migration unknown-migration unread-document unreadable-database digest mixed-owner padded-tag \
  staged-key flags deployer secret; do
  (
    fixture_copy "repair-$refusal"
    case $refusal in
      image) jq -r .caddy_image <<<"$new_release" >"$FIXTURE/absent-images" ;;
      retained-image)
        replan '.release=null'
        jq -r .server_image "$FIXTURE/release.json" >"$FIXTURE/absent-images"
        ;;
      lost-migration) echo 'migrations=1,2;documents=1,2' >"$FIXTURE/database" ;;
      unknown-migration) echo 'migrations=1,2,3,4;documents=1,2' >"$FIXTURE/database" ;;
      unread-document) echo 'migrations=1,2,3;documents=1,2,3' >"$FIXTURE/database" ;;
      unreadable-database) rm "$FIXTURE/database" ;;
      digest) replan '.release.server_image+="0"' ;;
      mixed-owner) replan '.release.web_image|=sub("dannyota";"dntmakers")' ;;
      padded-tag) replan '.release.release_tag="v0.010.10"' ;;
      staged-key) rm -f "$FIXTURE/etc/secrets/staging/$id/totp-key" ;;
      flags) echo 'MCP_ENABLED=true' >>"$FIXTURE/etc/flags.env" ;;
      deployer)
        sed -i 's/^step_secrets_check() {/&\n  die refused/' "$FIXTURE/bundle/deploy-host.sh"
        fixture_plan "$FIXTURE/bundle" "$new_release"
        ;;
      secret) rm "$FIXTURE/podman/smtp-password.id" ;;
    esac
    if repair ''; then fail "repair accepted: $refusal"; fi
    [[ ! -e $FIXTURE/records/key-change.json && $(saved .rotation.repair):$(saved .rotation.activeWrites) == null:false ]] || fail "refused repair changed state: $refusal"
    grep -q '^operation-repair: ' "$FIXTURE/error" || fail "refused repair gave no reason: $refusal"
    abort_closed || fail "refused repair blocked an abort: $refusal"
  )
done
(
  fixture_copy repair-early
  repair '' || fail "repair before the switch refused: $(<"$FIXTURE/error")"
  advance closed
  [[ $(saved .outcome) == complete ]] || fail 'repair before the switch did not finish'
  bash "$FIXTURE/lib/operation-repair.sh" verify "$id" >/dev/null || fail 'verification after the request closed refused'
)
ready_proof maintenance
jq -r .server_image "$FIXTURE/release.json" >"$FIXTURE/broken-image"
request resume || fail "resume refused at line $LINENO"
[[ $(saved .rotation.step) == starting ]] || fail 'the image started'
printf 'exit 1\n' >"$FIXTURE/lib/operation-run.sh"
for wrong in '.files[0].sha256=("0"*64)' '.files[0].name="install.sh"' '.files=.files[1:]' '.files+=[.files[0]]' '.release.release_number=1' '.reason="$(id)"' '.extra=1' \
  '.release.migrations=[]' '.release.documents=[1,1]' '.release.release_tag="v0.10.8"'; do
  replan "$wrong"
  if repair ''; then fail "unreviewed repair accepted: $wrong"; fi
  [[ $(fence_owner) == "$id" && ! -e $FIXTURE/units/aboutme-server ]] || fail 'refused repair released the host'
done
replan .
before=$(sha256sum <"$FIXTURE/records/$id/state.json")
if bash "$FIXTURE/bundle/operation-repair.sh" locked "$id" "$FIXTURE/bundle" >/dev/null 2>&1; then fail 'locked repair entered directly'; fi
[[ $before == "$(sha256sum <"$FIXTURE/records/$id/state.json")" ]] || fail 'direct locked repair wrote state'
(
  fixture_copy repair-older
  edit_saved '.release.release_tag="v0.10.11" | .release.release_number=10011'
  jq -c '.operation_tag="v0.10.11"' "$FIXTURE/fence.json" >"$FIXTURE/edited" && cat "$FIXTURE/edited" >"$FIXTURE/fence.json"
  if repair ''; then fail 'repair accepted an older release'; fi
  [[ $(saved .rotation.repair) == null && $(fence_owner) == "$id" ]] || fail 'older repair changed state'
)
(
  fixture_copy repair-boot
  jq -c '{requestId,release,stage:"starting"}' "$FIXTURE/records/$id/state.json" >"$FIXTURE/records/key-change.json"
  fixture_boot
  [[ ! -e $FIXTURE/units/aboutme-server ]] || fail 'reboot before repair served'
  [[ ! -e $FIXTURE/run/crowdsec-retention-failed ]] || fail 'reboot before repair denied the edge'
  repair '' || fail "repair refused after a reboot: $(<"$FIXTURE/error")"
  [[ $(saved .rotation.repair.stage) == bound && -e $FIXTURE/units/aboutme-maintenance ]] || fail 'repair after a reboot'
)
installed_bundle() {
  local source installed repair_lib=$FIXTURE/lib repair_units=$FIXTURE/systemd
  # shellcheck source=/dev/null
  source <(sed -n '/^operation_files=(/,/^)/p; /^operation_file_target() {/,/^}/p' "$FIXTURE/bundle/operation-repair.sh")
  for source in "${operation_files[@]}"; do
    installed=$(operation_file_target "$source")
    cmp -s "$FIXTURE/bundle/${source##*/}" "$installed" || return 1
    [[ $source == *.sh || $(stat -c %a "$installed") == 644 ]] || return 1
  done
}
(
  fixture_copy repair-broken
  find "$FIXTURE/lib" "$FIXTURE/systemd" -type f -exec sh -c 'for file; do echo "exit 1" >"$file"; done' sh {} +
  rm "$FIXTURE/units/aboutme-maintenance"
  repair '' || fail "broken installed helpers blocked their replacement: $(<"$FIXTURE/error")"
  installed_bundle || fail 'repair left a broken installed file'
  [[ $(saved .rotation.repair.stage) == bound && -e $FIXTURE/units/aboutme-maintenance ]] || fail 'repair with broken installed helpers'
)
key_bytes() { (cd "$FIXTURE/etc/secrets" && find . -type f -exec sha256sum {} + | sort) | sha256sum; }
keys_before=$(key_bytes) flags_before=$(sha256sum "$FIXTURE/etc/flags.env" | cut -d' ' -f1) floor_before=$(jq .minimum_release "$FIXTURE/fence.json")
# shellcheck disable=SC2329
repair_crash() { repair 1 || true; }
# shellcheck disable=SC2329
repair_retry() {
  [[ $(fence_owner) == "$id" && ! -e $FIXTURE/units/aboutme-server ]] || return 1
  [[ -e $FIXTURE/records/key-change.json || $(saved .rotation.repair) == null ]] || return 1
  [[ $(saved '.rotation.repair.stage') == bound ]] || repair '' || return 1
  [[ $(saved .rotation.repair.stage):$(saved .rotation.step):$(saved .release.release_tag) == bound:quiesced:v0.10.10 ]] || return 1
  [[ $(jq -r .operation_tag "$FIXTURE/fence.json") == v0.10.10 && $(jq -r .release.release_tag "$FIXTURE/records/key-change.json") == v0.10.10 ]] || return 1
  [[ $(key_bytes) == "$keys_before" && $(jq .minimum_release "$FIXTURE/fence.json") == "$floor_before" ]] || return 1
  [[ $(sha256sum "$FIXTURE/etc/flags.env" | cut -d' ' -f1) == "$flags_before" ]]
}
crash_each repair repair_crash repair_retry
repair '' || fail "repair refused: $(<"$FIXTURE/error")"
installed_bundle || fail 'repair left an old file'
if request abort; then fail 'repaired rotation aborted before serving'; fi
if bash "$FIXTURE/lib/operation-repair.sh" verify "$id" >/dev/null 2>&1; then fail 'repair verified before serving proof'; fi
advance waiting
[[ $(derived_id totp-key-b) == "$staged" && $(derived_id totp-key-a) == "$old_key" ]] || fail 'repair changed the target ring'
[[ $(jq -r .release_tag "$FIXTURE/release.json") == v0.10.10 && $(saved .rotation.zeroSecond) == false ]] || fail 'repair kept the old image or wait'
ready_proof serving
request resume || fail "resume refused at line $LINENO"
bash "$FIXTURE/lib/operation-repair.sh" verify "$id" >/dev/null || fail 'repair verification refused'
[[ $(saved .rotation.repair.stage):$(saved .phase) == verified:waiting ]] || fail 'repair completed the rotation'
advance closed
[[ $(saved .outcome) == complete ]] || fail 'repaired rotation did not finish'
no_key_in_captures || fail 'repair exposed key bytes'
echo 'quiescent repair passed'
fi
