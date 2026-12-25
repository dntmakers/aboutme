#!/usr/bin/env bash
set -euo pipefail
# shellcheck source=deploy/vn/tests/host-operations-rotation-fixture.sh
source "$(dirname "${BASH_SOURCE[0]}")/host-operations-rotation-fixture.sh"

fixture_new main
old_key=$(derived_id totp-key-a)
old_text=$(<"$FIXTURE/etc/secrets/totp-key-a")
retired=$(derived_id totp-key-b)

for reason in previous off-active enrollment floor release recipient marker status; do
  (
    fixture_copy "plan-$reason"
    case $reason in
      previous) sed -i 's/^TOTP_PREVIOUS_KEY_SLOT=/&b/' "$FIXTURE/etc/flags.env" ;;
      off-active) echo '1 0' >"$FIXTURE/off-active" ;;
      enrollment) echo '0 1' >"$FIXTURE/off-active" ;;
      floor) printf '{"minimum_release":4002}\n' >"$FIXTURE/fence.json" ;;
      release)
        release_doc v0.10.5 10005 a >"$FIXTURE/release.json"
        for unit in aboutme-web aboutme-server aboutme-caddy; do cat "$FIXTURE/release.json" >"$FIXTURE/units/$unit"; done
        ;;
      recipient) printf '{"ageRecipient":"REPLACE_WITH_AGE_RECIPIENT"}\n' >"$FIXTURE/etc/operations.json" ;;
      marker) printf '{}\n' >"$FIXTURE/records/key-change.json" ;;
      status) touch "$FIXTURE/status-broken" ;;
    esac
    if plan totp-rotate; then fail "plan accepted: $reason"; fi
    [[ $(fence_owner) == none && $(<"$FIXTURE/error") == refused ]] || fail "refused plan kept the fence: $reason"
  )
done
(
  fixture_copy plan-crash
  echo 4 >"$FIXTURE/crash"
  if plan totp-rotate; then fail 'interrupted planning produced a plan'; fi
  [[ $(fence_owner) == none ]] || fail 'interrupted planning kept the fence'
)
plan totp-rotate || fail "plan refused: $(cat "$FIXTURE/error" "$FIXTURE/unit-errors" 2>/dev/null)"
[[ $(fence_owner) == none && $(saved .phase) == planned ]] || fail 'plan state'
[[ $(saved .action.nextSlot):$(saved .action.activeKeyId):$(saved .action.credentialsOffActive) == "b:$old_key:0" ]] || fail 'plan fields'
confirmation="rotate-totp:$id:v0.10.6:a:b"
[[ $(saved .confirmation) == "$confirmation" ]] || fail 'confirmation text'
for text in "rotate-totp:$id:v0.10.6:b:a" "rotate-totp:$id:v0.10.7:a:b" "end-all-view-passes:$id:v0.10.6" "$confirmation:x"; do
  if confirm apply "$text"; then fail "wrong confirmation accepted: $text"; fi
done
for drift in flags release secret expiry off-active; do
  (
    fixture_copy "drift-$drift"
    case $drift in
      flags) echo 'MCP_ENABLED=true' >>"$FIXTURE/etc/flags.env" ;;
      release)
        release_doc v0.10.7 10007 b >"$FIXTURE/release.json"
        for unit in aboutme-web aboutme-server aboutme-caddy; do cat "$FIXTURE/release.json" >"$FIXTURE/units/$unit"; done
        ;;
      secret) echo secret99 >"$FIXTURE/podman/totp-key-a.id" ;;
      expiry) edit_saved '.expiresAt="2000-01-01T00:00:00Z"' ;;
      off-active) echo '1 0' >"$FIXTURE/off-active" ;;
    esac
    confirm apply "$confirmation" || true
    [[ $(saved .rotation.step) == plan && ! -e $FIXTURE/etc/secrets/staging ]] || fail "stale plan staged a key: $drift"
  )
done
echo 'TOTP plan and confirmation passed'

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
) || fail 'staging crash loop'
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
  request resume
  [[ $(grep -xE 'drain|workload' "$FIXTURE/order" | head -n2 | tr '\n' ' ') == 'drain workload ' ]] || fail 'jobs drained after the workload lock'
  ! grep -q nested "$FIXTURE/order" || fail 'nested lock'
  request abort || fail 'maintenance abort refused'
  request abort || fail 'maintenance abort release refused'
  [[ $(saved .outcome) == aborted && -e $FIXTURE/units/aboutme-server && -e $FIXTURE/units/timers && ! -e $FIXTURE/units/aboutme-maintenance ]] ||
    fail 'abort did not restore serving'
  [[ $(<"$FIXTURE/etc/secrets/totp-key-a") == "$old_text" ]] || fail 'abort changed the active key'
) || fail 'quiesce boundaries'
(
  fixture_copy backend-alive
  echo 1 >"$FIXTURE/backends"
  request resume
  [[ $(saved .rotation.step) == quiescing && $(fence_owner) == "$id" ]] || fail 'live backend proved quiescence'
)
advance quiesced
(
  fixture_copy maintenance-reboot
  ready_proof maintenance
  rm "$FIXTURE/units/aboutme-maintenance"
  edit_saved '.rotation.proofs.maintenance=false | .challenge=null | .proofReceipt=null'
  for unit in aboutme-web aboutme-server aboutme-caddy; do cat "$FIXTURE/release.json" >"$FIXTURE/units/$unit"; done
  request resume || fail 'reboot before the switch refused'
  [[ $(saved .rotation.step) == quiesced && ! -e $FIXTURE/units/aboutme-server ]] || fail 'reboot before the switch kept serving'
)
echo 'TOTP quiescence passed'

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
  grep -qx 'Secret=totp-key-b,type=env,target=TOTP_ACTIVE_KEY' "$FIXTURE/quadlets/aboutme-server.container" || return 1
  [[ -e $FIXTURE/units/aboutme-server && -e $FIXTURE/units/timers && ! -e $FIXTURE/units/aboutme-maintenance ]]
}
crash_each switch resume_unit switched
echo 'TOTP switch crash boundaries passed'

(
  fixture_copy marker-origin
  touch "$FIXTURE/broken-image"
  jq -r .server_image "$FIXTURE/release.json" >"$FIXTURE/broken-image"
  request resume
  [[ $(saved .rotation.step) == starting && ! -e $FIXTURE/units/aboutme-server && $(fence_owner) == "$id" ]] || fail 'failed start released maintenance'
  rm "$FIXTURE/broken-image"
  jq -c '{requestId,release,stage:"switching"}' "$FIXTURE/records/$id/state.json" >"$FIXTURE/marker"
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
      fi
    )
  done
) || fail 'marker cases'
echo 'TOTP marker cases passed'

request resume || fail 'switch refused'
switched || fail 'switch incomplete'
(
  fixture_copy partial
  echo '4 1' >"$FIXTURE/off-active-after"
  request resume || fail 'first batch refused'
  [[ $(saved .rotation.step):$(saved .action.credentialsOffActive):$(saved .action.enrollmentsOffActive) == reencrypting:4:1 ]] || fail 'partial batch reported complete'
  if request retire; then fail 'retired with rows off the active key'; fi
  touch "$FIXTURE/status-broken"
  echo '0 0' >"$FIXTURE/off-active-after"
  request resume
  [[ $(saved .rotation.step):$(saved .action.credentialsOffActive) == reencrypting:null ]] || fail 'failed status proved zero'
  rm "$FIXTURE/status-broken"
  jq -cn '{job:"totp-key-reencrypt",success:false,result:{CredentialsReencrypted:0,EnrollmentsReencrypted:0,EnrollmentsExpiredDeleted:0,
    CredentialsOffActiveKey:1,EnrollmentsOffActiveKey:0,Batches:1,DurationMilliseconds:1,LimitReached:false,
    DecryptFailures:[{Kind:"credential",ID:"018f5b6a-9a3e-7c21-8b1e-000000000030"}]}}' >"$FIXTURE/reencrypt-output"
  echo 1 >"$FIXTURE/reencrypt-rc"
  request resume
  [[ $(saved .rotation.failureCount) == 1 && $(saved .rotation.step) == reencrypting && $(derived_id totp-key-a) == "$old_key" ]] || fail 'decrypt failure lost evidence or a key'
  echo 0 >"$FIXTURE/reencrypt-rc"
  request resume
  [[ $(saved .rotation.step) == reencrypting ]] || fail 'success flag and exit disagreement accepted'
  head -c 2200000 /dev/zero | tr '\0' ' ' >"$FIXTURE/reencrypt-output"
  request resume
  [[ $(saved .rotation.step) == reencrypting && ! -e $FIXTURE/run/operation-$id ]] || fail 'oversized re-encryption output accepted or kept'
  rm "$FIXTURE/reencrypt-output"
  request resume
  [[ $(saved .rotation.step) == waiting && $(saved .rotation.zeroFirst) == true ]] || fail 'next pass did not finish'
)
echo 'TOTP partial batches passed'

advance waiting
[[ $(saved .rotation.zeroFirst):$(saved .rotation.zeroSecond) == true:false ]] || fail 'first zero snapshot'
ready_proof serving
if request retire; then fail 'retired before the second snapshot'; fi
request resume
[[ $(saved .rotation.zeroSecond) == false ]] || fail 'second snapshot ignored the wait'
(
  fixture_copy regress
  echo 1600 >"$FIXTURE/monotonic"
  echo '0 1' >"$FIXTURE/off-active"
  request resume
  [[ $(saved .rotation.step):$(saved .rotation.zeroFirst):$(saved .rotation.proofs.serving) == reencrypting:false:false ]] || fail 'later row kept zero evidence'
)
(
  fixture_copy reboot
  echo 018f5b6a-9a3e-7c21-8b1e-000000000002 >"$FIXTURE/boot"
  echo 9000 >"$FIXTURE/monotonic"
  request resume
  [[ $(saved .rotation.zeroSecond) == false ]] || fail 'reboot kept the old wait'
  echo 9700 >"$FIXTURE/monotonic"
  request resume
  [[ $(saved .rotation.zeroSecond) == true ]] || fail 'reboot wait never finished'
)
echo 'TOTP zero snapshots passed'

(
  fixture_copy suspended
  request abort || fail 'suspension refused'
  [[ $(saved .phase):$(saved .outcome):$(saved .reserved) == closed:suspended:true && $(fence_owner) == none ]] || fail 'suspension state'
  [[ $(derived_id totp-key-a) == "$old_key" && $(derived_id totp-key-b) == "$staged" ]] || fail 'suspension lost a key'
  if (plan totp-rotate); then fail 'new rotation accepted while one is suspended'; fi
  (
    fixture_copy suspended-resume
    request resume || fail 'suspended resume refused'
    [[ $(saved .phase) == waiting && $(fence_owner) == "$id" && $(saved .rotation.proofs.serving) == false ]] || fail 'suspended resume state'
  )
  text="resume-totp:$id:v0.10.7:$staged:$old_key"
  if confirm rebind "$text"; then fail 'rebind accepted without the live release'; fi
  release_doc v0.10.7 10007 b >"$FIXTURE/release.json"
  for unit in aboutme-web aboutme-server aboutme-caddy; do cat "$FIXTURE/release.json" >"$FIXTURE/units/$unit"; done
  if request resume; then fail 'automatic resume accepted release drift'; fi
  for wrong in "resume-totp:$id:v0.10.7:$old_key:$staged" "resume-totp:$id:v0.10.6:$staged:$old_key"; do
    if confirm rebind "$wrong"; then fail 'wrong rebind confirmation accepted'; fi
  done
  (
    fixture_copy rebind-drift
    echo 'MCP_ENABLED=true' >>"$FIXTURE/etc/flags.env"
    if confirm rebind "$text"; then fail 'rebind accepted flag drift'; fi
  )
  before=$(cat "$FIXTURE/etc/flags.env" "$FIXTURE"/etc/secrets/totp-key-? "$FIXTURE/fence.json" | sha256sum)
  confirm rebind "$text" || fail 'confirmed rebind refused'
  confirm rebind "$text" || fail 'identical rebind refused'
  [[ $before == "$(cat "$FIXTURE/etc/flags.env" "$FIXTURE"/etc/secrets/totp-key-? "$FIXTURE/fence.json" | sha256sum)" ]] || fail 'rebind changed the ring, flags or floor'
  [[ $(saved .release.release_tag):$(saved .rotation.zeroFirst):$(saved .outcome) == v0.10.7:false:suspended ]] || fail 'rebind kept zero evidence'
  request resume || fail 'rebound resume refused'
  advance closed
  [[ $(saved .outcome) == complete ]] || fail 'rebound rotation did not finish'
)
echo 'TOTP suspension and rebind passed'

advance archived
[[ $(saved .recoveryCopy.received) == false && $(saved .rotation.purpose) == retire ]] || fail 'retirement reused the switch receipt'
[[ $(<"$FIXTURE/etc/secrets/archive/$old_key") == "$old_text" ]] || fail 'previous key not archived'
export_copy >"$work/retire-export"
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
  ! grep -q TOTP_PREVIOUS_KEY "$FIXTURE/quadlets/aboutme-server.container"
}
crash_each retire resume_unit retired_once
advance closed
[[ $(saved .outcome) == complete && $(fence_owner) == none && ! -e $FIXTURE/etc/secrets/staging/$id ]] || fail 'completion state'
before=$(sha256sum "$FIXTURE/records/$id/state.json")
for verb in resume retire verify abort; do request "$verb" || fail "completed $verb refused"; done
[[ $before == "$(sha256sum "$FIXTURE/records/$id/state.json")" ]] || fail 'completed request wrote state'
no_key_in_captures || fail 'key bytes reached a captured argument, log, unit or record'
[[ $(jq -r .minimum_release "$FIXTURE/fence.json") == 9008 ]] || fail 'the floor changed'
plan totp-rotate || fail 'next rotation refused after completion'
echo 'TOTP retirement and completion passed'

archive() { bash "$FIXTURE/lib/operation-archive.sh" "$@" 2>/dev/null; }
fresh() { rm -rf "$work/restore"; mkdir -m 0700 "$work/restore"; }
base64 -d "$work/main/copy-1" >"$work/switch.tar"
base64 -d "$work/retire-export" >"$work/retire.tar"
for purpose in switch retire; do
  fresh
  archive unpack "$work/restore" <"$work/$purpose.tar" || fail "$purpose archive refused"
  [[ ! -e $work/restore/keys/view && $(jq -r '.viewKeys[].restoreState' "$work/restore/manifest.json" | sort -u) == retired ]] || fail 'restore kept a view key'
  [[ $(printf '%s\n%s\n%s\n' "$old_key" "$staged" "$old_key" | archive ring "$work/restore") == \
    "{\"active\":{\"slot\":\"b\",\"keyId\":\"$staged\"},\"previous\":{\"slot\":\"a\",\"keyId\":\"$old_key\"}}" ]] || fail "$purpose ring selection"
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

fixture_new repair
plan totp-rotate && confirm apply "$(saved .confirmation)" || fail 'repair fixture plan'
staged=$(saved .action.stagedKeyId) old_key=$(saved .action.activeKeyId)
advance quiesced
ready_proof maintenance
jq -r .server_image "$FIXTURE/release.json" >"$FIXTURE/broken-image"
request resume
[[ $(saved .rotation.step) == starting ]] || fail 'the image started'
bundle=$FIXTURE/bundle
fixture_scripts "$here/host" "$bundle"
chmod 0700 "$bundle"
printf 'exit 1\n' >"$FIXTURE/lib/operation-run.sh"
release_doc v0.10.7 10007 b >"$FIXTURE/new-release.json"
(cd "$bundle" && sha256sum operation-*.sh) | jq -R 'split("  ")|{name:.[1],sha256:.[0]}' | jq -cs --slurpfile release "$FIXTURE/new-release.json" \
  '{files:.,reason:"image does not start",release:$release[0]}' >"$FIXTURE/repair.json"
repair() { FIXTURE_UNIT=$1 setsid --wait bash "$FIXTURE/bundle/operation-repair.sh" apply "$id" "$FIXTURE/bundle" <"$FIXTURE/repair.json" >"$FIXTURE/reply" 2>"$FIXTURE/error"; }
cp "$FIXTURE/repair.json" "$FIXTURE/good-repair.json"
for wrong in '.files[0].sha256=("0"*64)' '.files[0].name="install.sh"' '.files=.files[1:]' '.release.release_number=1' '.reason="$(id)"' '.extra=1' \
  '.release.release_tag="v0.10.5" | .release.release_number=10005'; do
  jq -c "$wrong" "$FIXTURE/good-repair.json" >"$FIXTURE/repair.json"
  if repair ''; then fail "unreviewed repair accepted: $wrong"; fi
  [[ $(fence_owner) == "$id" && ! -e $FIXTURE/units/aboutme-server ]] || fail 'refused repair released the host'
done
cp "$FIXTURE/good-repair.json" "$FIXTURE/repair.json"
key_bytes() { (cd "$FIXTURE/etc/secrets" && find . -type f -exec sha256sum {} + | sort) | sha256sum; }
keys_before=$(key_bytes) flags_before=$(sha256sum "$FIXTURE/etc/flags.env" | cut -d' ' -f1) floor_before=$(jq .minimum_release "$FIXTURE/fence.json")
# shellcheck disable=SC2329
repair_crash() { repair 1 || true; }
# shellcheck disable=SC2329
repair_retry() {
  [[ $(fence_owner) == "$id" && ! -e $FIXTURE/units/aboutme-server ]] || return 1
  [[ -e $FIXTURE/records/key-change.json || $(saved .rotation.repair) == null ]] || return 1
  [[ $(saved '.rotation.repair.stage') == bound ]] || repair '' || return 1
  [[ $(saved .rotation.repair.stage):$(saved .rotation.step):$(saved .release.release_tag) == bound:quiesced:v0.10.7 ]] || return 1
  [[ $(jq -r .operation_tag "$FIXTURE/fence.json") == v0.10.7 && $(jq -r .release.release_tag "$FIXTURE/records/key-change.json") == v0.10.7 ]] || return 1
  [[ $(key_bytes) == "$keys_before" && $(jq .minimum_release "$FIXTURE/fence.json") == "$floor_before" ]] || return 1
  [[ $(sha256sum "$FIXTURE/etc/flags.env" | cut -d' ' -f1) == "$flags_before" ]]
}
crash_each repair repair_crash repair_retry
repair '' || fail "repair refused: $(<"$FIXTURE/error")"
for file in "$bundle"/operation-*.sh; do cmp -s "$file" "$FIXTURE/lib/${file##*/}" || fail 'repair left an old helper'; done
if request abort; then fail 'repaired rotation aborted before serving'; fi
if bash "$FIXTURE/lib/operation-repair.sh" verify "$id" >/dev/null 2>&1; then fail 'repair verified before serving proof'; fi
advance waiting
[[ $(derived_id totp-key-b) == "$staged" && $(derived_id totp-key-a) == "$old_key" ]] || fail 'repair changed the target ring'
[[ $(jq -r .release_tag "$FIXTURE/release.json") == v0.10.7 && $(saved .rotation.zeroSecond) == false ]] || fail 'repair kept the old image or wait'
ready_proof serving
request resume
bash "$FIXTURE/lib/operation-repair.sh" verify "$id" >/dev/null || fail 'repair verification refused'
[[ $(saved .rotation.repair.stage):$(saved .phase) == verified:waiting ]] || fail 'repair completed the rotation'
advance closed
[[ $(saved .outcome) == complete ]] || fail 'repaired rotation did not finish'
no_key_in_captures || fail 'repair exposed key bytes'
echo 'quiescent repair passed'
