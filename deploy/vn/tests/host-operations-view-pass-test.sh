#!/usr/bin/env bash
set -euo pipefail
# shellcheck source=deploy/vn/tests/host-operations-rotation-fixture.sh
source "$(dirname "${BASH_SOURCE[0]}")/host-operations-rotation-fixture.sh"

fixture_new main
old_text=$(<"$FIXTURE/etc/secrets/view-pass-key") old_secret=$(<"$FIXTURE/podman/view-pass-key.id")
flags_before=$(sha256sum <"$FIXTURE/etc/flags.env")
(
  fixture_copy floor
  fixture_floor v0.4.7 4007
  if plan view-pass-rotate; then fail 'plan accepted below the view-pass floor'; fi
)
(
  fixture_copy review-flag
  fixture_floor v0.10.7 10007
  printf 'CHANGE_REVIEW_ENABLED=true\n' >>"$FIXTURE/etc/flags.env"
  fixture_served
  plan view-pass-rotate || fail "review flag plan refused: $(cat "$FIXTURE/error" "$FIXTURE/unit-errors" "$FIXTURE/host-errors" 2>/dev/null)"
  confirm apply "end-all-view-passes:$id:v0.10.9" || fail 'review flag apply refused'
  advance closed
  [[ $(<"$FIXTURE/etc/web-flags.env") == CHANGE_REVIEW_ENABLED=true ]] || fail 'reload wrote another web flag than flags.env holds'
)
(
  fixture_copy refused-plan
  cp "$FIXTURE/etc/flags.env" "$FIXTURE/flags.good"
  for line in CHANGE_REVIEW_ENABLED=yes PROVIDER_LOGIN_ENABLED=gooogle; do
    echo "$line" >>"$FIXTURE/etc/flags.env"
    if plan view-pass-rotate; then fail "rotation planned with an undeployed $line"; fi
    stops_nothing || fail "a refused plan stopped something: $line"
    cp "$FIXTURE/flags.good" "$FIXTURE/etc/flags.env"
  done
  echo CHANGE_REVIEW_ENABLED=yes >>"$FIXTURE/etc/flags.env"
  fixture_served
  if plan view-pass-rotate; then fail 'rotation planned with a value the deployer refuses'; fi
  stops_nothing || fail 'a refused value stopped something'
  cp "$FIXTURE/flags.good" "$FIXTURE/etc/flags.env"
  fixture_served
  rm "$FIXTURE/podman/smtp-password.id"
  if plan view-pass-rotate; then fail 'rotation planned without a referenced secret'; fi
  stops_nothing || fail 'a missing secret stopped something'
)
(
  fixture_copy refused-apply
  cp "$FIXTURE/etc/flags.env" "$FIXTURE/flags.good"
  plan view-pass-rotate || fail 'plan before a refused apply'
  confirmation="end-all-view-passes:$id:v0.10.9"
  planned_flags=$(saved .flagsHash)
  for case in value secret record; do
    case $case in
      value)
        echo CHANGE_REVIEW_ENABLED=yes >>"$FIXTURE/etc/flags.env"
        fixture_served
        edit_saved ".flagsHash=\"$(<"$FIXTURE/state/flags.served.sha256")\""
        ;;
      secret) mv "$FIXTURE/podman/smtp-password.id" "$FIXTURE/smtp.id" ;;
      record) mv "$FIXTURE/state/flags.served.sha256" "$FIXTURE/served" ;;
    esac
    if confirm apply "$confirmation"; then fail "apply accepted after the $case turned bad"; fi
    [[ $(saved .phase) == planned ]] && stops_nothing || fail "a refused apply stopped something: $case"
    case $case in
      value)
        cp "$FIXTURE/flags.good" "$FIXTURE/etc/flags.env"
        fixture_served
        edit_saved ".flagsHash=\"$planned_flags\""
        ;;
      secret) mv "$FIXTURE/smtp.id" "$FIXTURE/podman/smtp-password.id" ;;
      record) mv "$FIXTURE/served" "$FIXTURE/state/flags.served.sha256" ;;
    esac
  done
  confirm apply "$confirmation" || fail 'apply refused after the fix'
)
echo 'view-pass rotation preflight cases passed'
plan view-pass-rotate || fail "plan refused: $(cat "$FIXTURE/error" "$FIXTURE/unit-errors" 2>/dev/null)"
[[ $(saved .action.oldSecretId):$(saved .action.newSecretId):$(saved .action.witnessVerified) == "$old_secret:null:false" ]] || fail 'plan fields'
confirmation="end-all-view-passes:$id:v0.10.9"
[[ $(saved .confirmation) == "$confirmation" ]] || fail 'confirmation text'
if confirm apply "rotate-totp:$id:v0.10.9:a:b"; then fail 'wrong action confirmed'; fi
confirm apply "$confirmation" || fail 'apply refused'
[[ $(saved .rotation.step):$(saved .action.stagedKeyId) == "staged:vp1_$id" ]] || fail 'staging state'
if ask "$(jq -cn --arg id "$id" '{verb:"retire",requestId:$id}')" >/dev/null; then fail 'view-pass rotation retired'; fi
new_text=$(<"$FIXTURE/etc/secrets/staging/$id/view-key")
[[ $new_text != "$old_text" && $(<"$FIXTURE/etc/secrets/view-pass-key") == "$old_text" ]] || fail 'staging changed the live key'
export_copy | base64 -d >"$work/view.tar"

for loss in expired failed; do
  (
    fixture_copy "prepared-$loss"
    take_copy
    request resume || fail "resume refused at line $LINENO"
    case $loss in
      expired)
        edit_saved '.challenge.expiresAt="2000-01-01T00:00:00Z"'
        if prove pass; then fail 'expired witness proof accepted'; fi
        ;;
      failed) prove fail || fail 'failed witness proof refused' ;;
    esac
    request resume || fail "resume refused at line $LINENO"
    [[ $(saved .rotation.step) == staged && $(saved .challenge.phase) == prepared && $(saved .proofReceipt) == null ]] || fail "$loss witness advanced"
    request abort || fail "abort refused at line $LINENO"
    request abort || fail "abort refused at line $LINENO"
    [[ $(saved .outcome) == aborted && $(<"$FIXTURE/etc/secrets/view-pass-key") == "$old_text" && $(fence_owner) == none ]] || fail 'abort before replacement'
  )
done
echo 'view-pass plan, staging and prepared witness passed'

advance quiesced
ready_proof maintenance
# shellcheck disable=SC2329
replaced() {
  if [[ $(saved .rotation.step) != switched ]]; then
    request resume || return 1
  fi
  [[ $(saved .rotation.step) == switched && ! -e $FIXTURE/records/key-change.json && $(fence_owner) == "$id" ]] || return 1
  [[ $(<"$FIXTURE/etc/secrets/view-pass-key") == "$new_text" && $(<"$FIXTURE/podman/view-pass-key") == "$new_text" ]] || return 1
  [[ $(saved .action.newSecretId) == "$(<"$FIXTURE/podman/view-pass-key.id")" && $(saved .action.newSecretId) != "$old_secret" ]] || return 1
  [[ $(sha256sum <"$FIXTURE/etc/flags.env") == "$flags_before" && $(jq .minimum_release "$FIXTURE/fence.json") == 9008 ]] || return 1
  [[ -e $FIXTURE/units/aboutme-server && ! -e $FIXTURE/units/aboutme-maintenance && ! -s $FIXTURE/commands ]]
}
# shellcheck disable=SC2329
replaced_after_boot() {
  fixture_boot
  [[ ! -e $FIXTURE/run/crowdsec-retention-failed ]] || return 1
  [[ ! -e $FIXTURE/records/key-change.json || ! -e $FIXTURE/units/aboutme-server ]] || return 1
  advance switched
  replaced
}
crash_each replace resume_unit replaced_after_boot
echo 'view-pass replacement crash boundaries passed'

(
  fixture_copy forward-origin
  # shellcheck disable=SC2329
  forward_abort() {
    if [[ $(saved .rotation.activeWrites) == false && ! -e $FIXTURE/records/key-change.json ]]; then return 0; fi
    [[ $(saved .phase) == closed ]] || request abort || return 1
    [[ $(saved .phase) == closed ]] || request abort || return 1
    request abort || return 1
    [[ $(saved .outcome):$(saved .action.witnessVerified) == unverified:false && $(fence_owner) == none ]] || return 1
    [[ $(<"$FIXTURE/etc/secrets/view-pass-key") == "$new_text" && $(<"$FIXTURE/podman/view-pass-key") == "$new_text" && -e $FIXTURE/units/aboutme-server ]]
  }
  crash_each abort resume_unit forward_abort
)
echo 'view-pass abort never restores the old key'

request resume || fail 'replacement refused'
replaced || fail 'replacement incomplete'
(
  fixture_copy closing-origin
  ready_proof serving
  for verb in resume abort; do
    (
      fixture_copy "closing-save-$verb"
      echo '.phase=="closed"' >"$FIXTURE/fail-save"
      if request "$verb"; then fail "$verb closed without a saved outcome"; fi
      [[ $(saved .phase) == serving && $(fence_owner) == "$id" && -e $FIXTURE/etc/secrets/staging/$id/view-key ]] || fail 'failed closing save discarded staging'
      rm "$FIXTURE/fail-save"
      request "$verb" || fail "$verb refused after a failed closing save"
      want=complete
      [[ $verb == resume ]] || want=unverified
      [[ $(saved .phase):$(saved .outcome) == "closed:$want" && $(fence_owner) == none && ! -e $FIXTURE/etc/secrets/staging/$id ]] || fail "$verb after a failed closing save"
    )
  done
  # shellcheck disable=SC2329
  closing_crash() { request_crash resume; }
  # shellcheck disable=SC2329
  closed_once() {
    request resume || return 1
    [[ $(saved .phase):$(saved .outcome):$(saved .action.witnessVerified) == closed:complete:true && $(fence_owner) == none ]] || return 1
    [[ ! -e $FIXTURE/etc/secrets/staging/$id && $(<"$FIXTURE/etc/secrets/view-pass-key") == "$new_text" ]]
  }
  crash_each closing closing_crash closed_once
)
echo 'view-pass closing cases passed'
for case in old-secret drifted-key; do
  (
    fixture_copy "$case"
    if [[ $case == old-secret ]]; then echo "$old_secret" >"$FIXTURE/podman/view-pass-key.id"
    else
      chmod 0600 "$FIXTURE/etc/secrets/view-pass-key"
      printf '%s' "$old_text" >"$FIXTURE/etc/secrets/view-pass-key"
      chmod 0400 "$FIXTURE/etc/secrets/view-pass-key"
    fi
    for verb in resume abort; do
      if request "$verb"; then fail "$verb accepted $case"; fi
    done
    [[ $(fence_owner) == "$id" && $(saved .phase) == serving ]] || fail "$case released the fence"
  )
done
for loss in lost expired changed; do
  (
    fixture_copy "serving-$loss"
    request resume || fail "resume refused at line $LINENO"
    [[ $(saved .challenge.phase) == serving ]] || fail 'no serving challenge'
    case $loss in
      expired)
        edit_saved '.challenge.expiresAt="2000-01-01T00:00:00Z"'
        if prove pass; then fail 'expired serving proof accepted'; fi
        ;;
      changed)
        prove fail || fail 'failed comparison refused'
        request resume || fail "resume refused at line $LINENO"
        [[ $(saved .phase) == serving && $(saved .action.witnessVerified) == false ]] || fail 'failed comparison verified'
        ;;
    esac
    request abort || fail 'lost witness abort refused'
    [[ $(saved .phase):$(saved .outcome):$(saved .action.witnessVerified) == closed:unverified:false && $(fence_owner) == none ]] || fail "$loss witness claimed revocation"
    [[ $(<"$FIXTURE/etc/secrets/view-pass-key") == "$new_text" ]] || fail "$loss witness restored the old key"
    plan view-pass-rotate || fail 'new rotation refused after a lost witness'
  )
done
echo 'view-pass witness and secret metadata cases passed'

advance closed
[[ $(saved .outcome):$(saved .action.witnessVerified) == complete:true && $(fence_owner) == none ]] || fail 'completion state'
[[ ! -e $FIXTURE/etc/secrets/staging/$id ]] || fail 'staging kept after completion'
before=$(sha256sum "$FIXTURE/records/$id/state.json")
for verb in resume verify abort; do request "$verb" || fail "completed $verb refused"; done
confirm apply "$confirmation" || fail 'completed duplicate apply refused'
[[ $before == "$(sha256sum "$FIXTURE/records/$id/state.json")" && $(<"$FIXTURE/etc/secrets/view-pass-key") == "$new_text" ]] || fail 'completed duplicate changed state'
! grep -rqF -- "$old_text" "$FIXTURE/etc" "$FIXTURE/podman" || fail 'the old key remains on the host'
no_key_in_captures || fail 'key bytes reached a captured argument, log, unit or record'
echo 'view-pass completion passed'

mkdir -m 0700 "$work/restore"
bash "$FIXTURE/lib/operation-archive.sh" unpack "$work/restore" <"$work/view.tar" || fail 'view-pass archive refused'
[[ $(jq '.viewKeys|length' "$work/restore/manifest.json") == 2 && $(jq -r '.viewKeys[].restoreState' "$work/restore/manifest.json" | sort -u) == retired ]] ||
  fail 'exported view keys not retired'
for text in "$old_text" "$new_text"; do
  ! grep -rqF -- "$text" "$work/restore" || fail 'restore resurrected an exported view key'
done
[[ $(bash "$FIXTURE/lib/operation-archive.sh" ring "$work/restore" </dev/null | jq -r .previous) == null ]] || fail 'view-pass archive changed the TOTP ring'
echo 'view-pass restore passed'
