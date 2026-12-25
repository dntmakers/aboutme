#!/usr/bin/env bash
set -euo pipefail
# shellcheck source=deploy/vn/tests/host-operations-rotation-fixture.sh
source "$(dirname "${BASH_SOURCE[0]}")/host-operations-rotation-fixture.sh"

fixture_new main
old_text=$(<"$FIXTURE/etc/secrets/view-pass-key") old_secret=$(<"$FIXTURE/podman/view-pass-key.id")
flags_before=$(sha256sum <"$FIXTURE/etc/flags.env")
(
  fixture_copy floor
  printf '{"minimum_release":4007}\n' >"$FIXTURE/fence.json"
  if plan view-pass-rotate; then fail 'plan accepted below the view-pass floor'; fi
)
(
  fixture_copy review-flag
  release_doc v0.10.7 10007 a >"$FIXTURE/release.json"
  for unit in aboutme-web aboutme-server aboutme-caddy; do cat "$FIXTURE/release.json" >"$FIXTURE/units/$unit"; done
  printf '{"minimum_release":10007}\n' >"$FIXTURE/fence.json"
  printf 'CHANGE_REVIEW_ENABLED=true\n' >>"$FIXTURE/etc/flags.env"
  plan view-pass-rotate || fail "review flag plan refused: $(cat "$FIXTURE/error" "$FIXTURE/unit-errors" "$FIXTURE/host-errors" 2>/dev/null)"
  confirm apply "end-all-view-passes:$id:v0.10.7" || fail 'review flag apply refused'
  advance closed
  [[ $(<"$FIXTURE/etc/web-flags.env") == CHANGE_REVIEW_ENABLED=true ]] || fail 'reload wrote another web flag than flags.env holds'
)
plan view-pass-rotate || fail "plan refused: $(cat "$FIXTURE/error" "$FIXTURE/unit-errors" 2>/dev/null)"
[[ $(saved .action.oldSecretId):$(saved .action.newSecretId):$(saved .action.witnessVerified) == "$old_secret:null:false" ]] || fail 'plan fields'
confirmation="end-all-view-passes:$id:v0.10.6"
[[ $(saved .confirmation) == "$confirmation" ]] || fail 'confirmation text'
if confirm apply "rotate-totp:$id:v0.10.6:a:b"; then fail 'wrong action confirmed'; fi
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
    request resume
    case $loss in
      expired)
        edit_saved '.challenge.expiresAt="2000-01-01T00:00:00Z"'
        if prove pass; then fail 'expired witness proof accepted'; fi
        ;;
      failed) prove fail || fail 'failed witness proof refused' ;;
    esac
    request resume
    [[ $(saved .rotation.step) == staged && $(saved .challenge.phase) == prepared && $(saved .proofReceipt) == null ]] || fail "$loss witness advanced"
    request abort
    request abort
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
crash_each replace resume_unit replaced
echo 'view-pass replacement crash boundaries passed'

(
  fixture_copy forward-origin
  # shellcheck disable=SC2329
  forward_abort() {
    if [[ $(saved .rotation.activeWrites) == false ]]; then return 0; fi
    [[ $(saved .phase) == closed ]] || request abort || return 1
    [[ $(saved .phase) == closed ]] || request abort || return 1
    request abort || return 1
    [[ $(saved .outcome):$(saved .action.witnessVerified) == unverified:false && $(fence_owner) == none ]] || return 1
    [[ $(<"$FIXTURE/etc/secrets/view-pass-key") == "$new_text" && $(<"$FIXTURE/podman/view-pass-key") == "$new_text" && -e $FIXTURE/units/aboutme-server ]]
  }
  crash_each abort resume_unit forward_abort
) || fail 'abort after replacement'
echo 'view-pass abort never restores the old key'

request resume || fail 'replacement refused'
replaced || fail 'replacement incomplete'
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
    request resume
    [[ $(saved .challenge.phase) == serving ]] || fail 'no serving challenge'
    case $loss in
      expired)
        edit_saved '.challenge.expiresAt="2000-01-01T00:00:00Z"'
        if prove pass; then fail 'expired serving proof accepted'; fi
        ;;
      changed)
        prove fail || fail 'failed comparison refused'
        request resume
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
