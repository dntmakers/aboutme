#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export ABOUTME_TEST_LIB=$root/deploy/vn/tests/lib
# shellcheck source=lib/wait.sh
source "$ABOUTME_TEST_LIB/wait.sh"
fail() { echo "delivery-fence-test: $*" >&2; exit 1; }

mkdir -p "$work"/{bin,fence,operations,privacy}
chmod 0700 "$work/operations"
: >"$work/operations/.bundle.lock"
chmod 0600 "$work/operations/.bundle.lock"
marker=$work/operations/key-change.json
state=$work/fence/fence.json
program=$work/aboutme-deploy
uid=$(id -u)
source_fence=$root/deploy/vn/scripts/fence.sh
sed -e "s|/srv/data/host-operations|$work/operations|g" \
  -e "s/== 0:700/== $uid:700/; s/== 0:600/== $uid:600/" \
  -e "s|/opt/aboutme/deploy/current/aboutme-deploy|$program|" \
  -e "s|/var/lib/aboutme/privacy-notice|$work/privacy|g; s|/var/lib/aboutme/release.json|$work/release.json|g" \
  -e 's/timeout -k 5 30 /timeout -k 1 2 /' \
  -e 's/^umask 022$/&\nnotice_safe_file() { [[ -f $1 ]]; }\nnotice_absent() { [[ ! -e $1 ]]; }\nnotice_authority_check() { :; }/' \
  "$source_fence" >"$work/fence.sh"
chmod +x "$work/fence.sh"
fence=$work/fence.sh
tag=$(sed -n 's/^floor_tag=//p' "$source_fence")
number=$(sed -n 's/^floor_release=//p' "$source_fence")
[[ $number =~ ^[0-9]+$ && $tag =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]] || fail 'tracked floor'
above=v${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.$((BASH_REMATCH[3] + 1))

stub() { { printf '#!/usr/bin/env bash\n'; cat; } >"$work/bin/$1"; chmod +x "$work/bin/$1"; }
stub id <<<'[[ ${1-} == -u ]] && echo 0'
stub systemctl <<<'exit 1'
stub pgrep <<<'exit 1'
stub mountpoint <<<'exit 0'
stub logger <<<'printf "%s\n" "$*" >>"$FENCE_TEST/log"'
stub date <<<'echo 2026-12-25T00:00:00Z'
stub basenc <<<'cat >/dev/null; [[ ! -e $FENCE_TEST/token ]] || { cat "$FENCE_TEST/token"; exit; }; printf "%043d\n" 0'
cat >"$work/safety.sh" <<'STUB'
aboutme_assert_operation_release() { [[ ! -e $FENCE_TEST/unresolved ]]; }
aboutme_assert_cutover_quiescent() { [[ ! -e $FENCE_TEST/busy ]]; }
STUB
install_program() {
  rm -rf "$program"
  { printf '#!/usr/bin/env bash\n'; cat; } >"$program"
  chmod +x "$program"
}
install_program <<'STUB'
lock=held
if flock -x -n "$FENCE_DIR/fence.lock" true; then lock=free; fi
printf '%s %s %s\n' "$*" "$lock" "$(jq -r '"\(.minimum_tag) \(.delivery.expectation?.installed?.minimum_tag?)"' "$FENCE_DIR/fence.json")" >>"$FENCE_TEST/calls"
echo noise
echo noise >&2
STUB
export PATH=$work/bin:$PATH FENCE_DIR=$work/fence FENCE_SAFETY_LIB=$work/safety.sh FENCE_TEST=$work
id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
other=BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA
token=$(printf '%043d' 0)

transcript=$work/transcript
: >"$transcript"
previous=
record() {
  local rc=0 now=missing
  "$fence" "$@" >"$work/out" 2>"$work/err" || rc=$?
  if [[ -e $state ]]; then
    now=$(jq -c . "$state" 2>/dev/null) || now=malformed
    if [[ $now != malformed ]]; then jq . "$state" | cmp -s - "$state" || now="other bytes: $now"; fi
  fi
  {
    printf '%s => %s\n' "$*" "$rc"
    sed 's/^/  out /' "$work/out"
    sed 's/^/  err /' "$work/err"
    [[ $now == "$previous" ]] || printf '  file %s\n' "$now"
  } | sed -e "s|$work|WORK|g; s/${tag//./\\.}/TRACKED/g; s/${above//./\\.}/ABOVE/g; s/\b$number\b/NUMBER/g; s/\b$((number + 1))\b/NEXT/g; s/$other/OTHER/g; s/$token/TOKEN/g; s/$id/ID/g" \
    -e 's/2026-12-25T00:00:00Z/NOW/g' >>"$transcript"
  previous=$now
}
low() { jq '.minimum_release=4007 | .minimum_tag="v0.4.7"' "$state" >"$work/low"; cp "$work/low" "$state"; previous=$(jq -c . "$state"); }

record read
record init
record init
record read
low
for kind in deploy rollback activate totp_reencrypt account_delete view_pass_rotate cutover; do
  record lock "$kind" v0.4.7
  touch "$work/unresolved"
  record release "$token"
  rm "$work/unresolved"
  record release "$token"
done
record lock unknown v0.4.7
record lock deploy 0.4.7
record lock deploy v0.4.6
record lock deploy "$above"
record lock deploy v0.4.7
record checkpoint "$token" v0.4.7
record checkpoint "$token" v0.4.6
record checkpoint "$other" v0.4.7
record raise "$token" "$above"
record raise "$other" "$tag"
record raise "$token" v0.4.6
record raise "$token" v0.5.0
record raise "$token" v0.5.0
record raise "$token" "$tag"
record check "$number" aboutme-server
record check 5000 aboutme-server
record release "$other"
record clear ''
record clear reason
record clear reason
record release "$token"
record raise "$token" "$tag"
record lock-for deploy "$tag" "$id"
record lock-for account_delete "$tag" bad
record lock-for account_delete v0.4.6 "$id"
for kind in account_delete totp_reencrypt view_pass_rotate; do
  record lock-for "$kind" "$tag" "$id"
  record lock-for "$kind" "$tag" "$id"
  record lock-for "$kind" "$above" "$id"
  record checkpoint "$id" "$above"
  record rebind-for "$kind" "$tag" "$above" "$id"
  printf '{}\n' >"$marker"
  record rebind-for "$kind" "$tag" "$above" "$id"
  record check "$number" aboutme-server
  record check "$number" aboutme-maintenance
  record release "$id"
  rm "$marker"
  touch "$work/unresolved"
  record release "$id"
  record clear reason
  rm "$work/unresolved"
  record release "$id"
done
record lock cutover "$tag"
record mutation-start "$token" "$tag" unknown
record mutation-start "$token" "$tag" reset-db
record mutation-start "$token" "$tag" reset-db
record check "$number" aboutme-server
record check "$number" aboutme-db-setup
record release "$token"
record clear reason
record mutation-clear "$token" media
touch "$work/busy"
record mutation-clear "$token" reset-db
rm "$work/busy"
record mutation-clear "$token" reset-db
record mutation-start "$token" "$tag" quiesce
record recover-cutover "$token" quiesce ''
record recover-cutover "$token" quiesce reason
record mutation-start "$token" "$tag" media
record recover-cutover-media "$token" wrong reason
record recover-cutover-media "$token" media-writer-stopped-and-result-inspected reason
record release "$token"
record lock notice_restore "$tag"
record check "$number" aboutme-server
record release "$token"
record clear reason
record notice-restore-release "$token"
record notice-authority "$token" initializing
: >"$work/privacy/restore-reconciliation"
record notice-authority "$token" adopted
record notice-restore-release "$token"
printf '{"release_number":%s}\n' "$number" >"$work/release.json"
record check-current crowdsec.service
printf '{"minimum_release":4007,"minimum_tag":"v0.4.8"}\n' >"$state"
record read
printf '{' >"$state"
record lock deploy "$tag"
rm "$state"

cat >"$work/expected" <<'TRANSCRIPT'
read => 1
  err fence: WORK/fence/fence.json is missing; run fence.sh init on a rebuilt host
  file missing
init => 0
  err fence: created WORK/fence/fence.json at TRACKED (NUMBER)
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW"}
init => 0
  err fence: kept WORK/fence/fence.json (minimum NUMBER)
read => 0
  out {
  out   "minimum_release": NUMBER,
  out   "minimum_tag": "TRACKED",
  out   "updated_at": "NOW"
  out }
lock deploy v0.4.7 => 0
  out TOKEN
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"deploy","operation_started_at":"NOW","operation_checked_at":"NOW"}
release TOKEN => 0
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW"}
release TOKEN => 0
lock rollback v0.4.7 => 0
  out TOKEN
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"rollback","operation_started_at":"NOW","operation_checked_at":"NOW"}
release TOKEN => 0
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW"}
release TOKEN => 0
lock activate v0.4.7 => 0
  out TOKEN
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"activate","operation_started_at":"NOW","operation_checked_at":"NOW"}
release TOKEN => 0
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW"}
release TOKEN => 0
lock totp_reencrypt v0.4.7 => 0
  out TOKEN
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"totp_reencrypt","operation_started_at":"NOW","operation_checked_at":"NOW"}
release TOKEN => 0
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW"}
release TOKEN => 0
lock account_delete v0.4.7 => 0
  out TOKEN
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"account_delete","operation_started_at":"NOW","operation_checked_at":"NOW"}
release TOKEN => 1
  err fence: the host operation remains unresolved or active
release TOKEN => 0
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW"}
lock view_pass_rotate v0.4.7 => 0
  out TOKEN
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"view_pass_rotate","operation_started_at":"NOW","operation_checked_at":"NOW"}
release TOKEN => 0
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW"}
release TOKEN => 0
lock cutover v0.4.7 => 0
  out TOKEN
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"cutover","operation_started_at":"NOW","operation_checked_at":"NOW"}
release TOKEN => 0
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW"}
release TOKEN => 0
lock unknown v0.4.7 => 1
  err fence: unknown operation kind 'unknown'
lock deploy 0.4.7 => 1
  err fence: '0.4.7' is not a strict vMAJOR.MINOR.PATCH tag
lock deploy v0.4.6 => 1
  err fence: v0.4.6 (4006) is below the minimum release 4007
lock deploy ABOVE => 0
  out TOKEN
  file {"minimum_release":4007,"minimum_tag":"v0.4.7","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"deploy","operation_started_at":"NOW","operation_checked_at":"NOW"}
lock deploy v0.4.7 => 1
  err fence: an operation already holds the lock (deploy since NOW); nothing changed
  err fence: next: wait for it; if it stopped, follow "Passkey release fence" in docs/runbooks/deploy.md
checkpoint TOKEN v0.4.7 => 0
checkpoint TOKEN v0.4.6 => 1
  err fence: v0.4.6 (4006) is below the minimum release 4007
checkpoint OTHER v0.4.7 => 1
  err fence: the lock belongs to another operation
raise TOKEN ABOVE => 1
  err fence: ABOVE (NEXT) is above the tracked floor TRACKED (NUMBER); install a fence.sh that tracks it first
raise OTHER TRACKED => 1
  err fence: the lock belongs to another operation
raise TOKEN v0.4.6 => 1
  err fence: v0.4.6 (4006) is below the minimum release 4007
raise TOKEN v0.5.0 => 0
  err fence: raised the minimum to v0.5.0 (5000)
  file {"minimum_release":5000,"minimum_tag":"v0.5.0","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"deploy","operation_started_at":"NOW","operation_checked_at":"NOW"}
raise TOKEN v0.5.0 => 0
  err fence: raised the minimum to v0.5.0 (5000)
raise TOKEN TRACKED => 0
  err fence: raised the minimum to TRACKED (NUMBER)
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"deploy","operation_started_at":"NOW","operation_checked_at":"NOW"}
check NUMBER aboutme-server => 0
check 5000 aboutme-server => 1
  out aboutme-fence-refused unit=aboutme-server release=5000 minimum=NUMBER
release OTHER => 1
  err fence: the lock belongs to another operation; the manual clear owns it
clear  => 1
  err fence: clear needs a reason
clear reason => 0
  err fence: cleared
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW"}
clear reason => 0
  err fence: no lock to clear
release TOKEN => 0
raise TOKEN TRACKED => 1
  err fence: no operation holds the lock
lock-for deploy TRACKED ID => 1
  err fence: unsupported bound operation
lock-for account_delete TRACKED bad => 1
  err fence: invalid request id
lock-for account_delete v0.4.6 ID => 1
  err fence: release is below the floor
lock-for account_delete TRACKED ID => 0
  out ID
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"ID","operation_kind":"account_delete","operation_tag":"TRACKED","operation_started_at":"NOW","operation_checked_at":"NOW"}
lock-for account_delete TRACKED ID => 0
  out ID
lock-for account_delete ABOVE ID => 1
  err fence: another binding owns the fence
checkpoint ID ABOVE => 1
  err fence: the bound operation tag differs
rebind-for account_delete TRACKED ABOVE ID => 1
  err fence: unsupported bound operation
rebind-for account_delete TRACKED ABOVE ID => 1
  err fence: unsupported bound operation
check NUMBER aboutme-server => 1
  err fence: a key-change marker blocks starts
check NUMBER aboutme-maintenance => 0
release ID => 1
  err fence: a key-change marker remains
release ID => 1
  err fence: the host operation remains unresolved or active
clear reason => 1
  err fence: the host operation remains unresolved or active
release ID => 0
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW"}
lock-for totp_reencrypt TRACKED ID => 0
  out ID
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"ID","operation_kind":"totp_reencrypt","operation_tag":"TRACKED","operation_started_at":"NOW","operation_checked_at":"NOW"}
lock-for totp_reencrypt TRACKED ID => 0
  out ID
lock-for totp_reencrypt ABOVE ID => 1
  err fence: another binding owns the fence
checkpoint ID ABOVE => 1
  err fence: the bound operation tag differs
rebind-for totp_reencrypt TRACKED ABOVE ID => 1
  err fence: a rebind needs the key-change marker
rebind-for totp_reencrypt TRACKED ABOVE ID => 0
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"ID","operation_kind":"totp_reencrypt","operation_tag":"ABOVE","operation_started_at":"NOW","operation_checked_at":"NOW"}
check NUMBER aboutme-server => 1
  err fence: a key-change marker blocks starts
check NUMBER aboutme-maintenance => 0
release ID => 1
  err fence: a key-change marker remains
release ID => 1
  err fence: the host operation remains unresolved or active
clear reason => 1
  err fence: the host operation remains unresolved or active
release ID => 0
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW"}
lock-for view_pass_rotate TRACKED ID => 0
  out ID
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"ID","operation_kind":"view_pass_rotate","operation_tag":"TRACKED","operation_started_at":"NOW","operation_checked_at":"NOW"}
lock-for view_pass_rotate TRACKED ID => 0
  out ID
lock-for view_pass_rotate ABOVE ID => 1
  err fence: another binding owns the fence
checkpoint ID ABOVE => 1
  err fence: the bound operation tag differs
rebind-for view_pass_rotate TRACKED ABOVE ID => 1
  err fence: a rebind needs the key-change marker
rebind-for view_pass_rotate TRACKED ABOVE ID => 0
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"ID","operation_kind":"view_pass_rotate","operation_tag":"ABOVE","operation_started_at":"NOW","operation_checked_at":"NOW"}
check NUMBER aboutme-server => 1
  err fence: a key-change marker blocks starts
check NUMBER aboutme-maintenance => 0
release ID => 1
  err fence: a key-change marker remains
release ID => 1
  err fence: the host operation remains unresolved or active
clear reason => 1
  err fence: the host operation remains unresolved or active
release ID => 0
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW"}
lock cutover TRACKED => 0
  out TOKEN
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"cutover","operation_started_at":"NOW","operation_checked_at":"NOW"}
mutation-start TOKEN TRACKED unknown => 1
  err fence: unknown cutover mutation kind 'unknown'
mutation-start TOKEN TRACKED reset-db => 0
mutation-start TOKEN TRACKED reset-db => 1
  err fence: a cutover mutation marker already exists
check NUMBER aboutme-server => 1
  out aboutme-fence-refused unit=aboutme-server retained-cutover-state
check NUMBER aboutme-db-setup => 0
release TOKEN => 1
  err fence: the cutover mutation marker remains; recover or clear it first
clear reason => 1
  err fence: a cutover mutation marker remains; recover it first
mutation-clear TOKEN media => 1
  err fence: the cutover mutation marker belongs to another operation or kind
mutation-clear TOKEN reset-db => 1
  err fence: the host is not quiescent
mutation-clear TOKEN reset-db => 0
mutation-start TOKEN TRACKED quiesce => 0
recover-cutover TOKEN quiesce  => 1
  err fence: recovery needs a reason
recover-cutover TOKEN quiesce reason => 0
  err fence: cleared the cutover mutation marker; the operation lock remains
mutation-start TOKEN TRACKED media => 0
recover-cutover-media TOKEN wrong reason => 1
  err fence: media recovery needs the exact stop-and-inspect attestation
recover-cutover-media TOKEN media-writer-stopped-and-result-inspected reason => 0
  err fence: cleared the cutover mutation marker; the operation lock remains
release TOKEN => 0
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW"}
lock notice_restore TRACKED => 0
  out TOKEN
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"notice_restore","operation_started_at":"NOW","operation_checked_at":"NOW","operation_tag":"TRACKED"}
check NUMBER aboutme-server => 1
  err fence: notice restore blocks starts
release TOKEN => 1
  err fence: notice restore needs exact completion
clear reason => 1
  err fence: notice restore requires exact-owner recovery
notice-restore-release TOKEN => 1
  err fence: invalid restore owner
notice-authority TOKEN initializing => 0
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"notice_restore","operation_started_at":"NOW","operation_checked_at":"NOW","operation_tag":"TRACKED","notice_authority":{"version":1,"state":"initializing","operation_id":"TOKEN"}}
notice-authority TOKEN adopted => 0
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","operation_id":"TOKEN","operation_kind":"notice_restore","operation_started_at":"NOW","operation_checked_at":"NOW","operation_tag":"TRACKED","notice_authority":{"version":1,"state":"adopted","operation_id":"TOKEN"}}
notice-restore-release TOKEN => 0
  file {"minimum_release":NUMBER,"minimum_tag":"TRACKED","updated_at":"NOW","notice_authority":{"version":1,"state":"adopted","operation_id":"TOKEN"}}
check-current crowdsec.service => 0
read => 1
  err fence: WORK/fence/fence.json is malformed: minimum_tag does not match minimum_release
  file other bytes: {"minimum_release":4007,"minimum_tag":"v0.4.8"}
lock deploy TRACKED => 1
  err fence: WORK/fence/fence.json is malformed: minimum_release
  file malformed
TRANSCRIPT
diff -u "$work/expected" "$transcript" >&2 || fail 'a host that is not enrolled changed'
[[ ! -e $work/calls ]] || fail 'a host that is not enrolled called the deployment program'
echo 'unenrolled fence passed'

rm "$work/fence/fence.lock"
[[ $("$fence" floor) == "$tag" ]] || fail 'floor output'
[[ -z $(ls -A "$work/fence") ]] || fail 'floor wrote or locked the state'
FENCE_DIR=$work/absent "$fence" floor >/dev/null && [[ ! -e $work/absent ]] || fail 'floor created the state directory'
if "$fence" floor extra 2>/dev/null; then fail 'floor accepted an argument'; fi
grep -qxF 'delivery_program=/opt/aboutme/deploy/current/aboutme-deploy' "$source_fence" || fail 'program path'
grep -qF 'notice_fence lock notice_run "$notice_tag"' "$root/deploy/vn/scripts/crowdsec-privacy-notice.sh" || fail 'notice run kind'
grep -qF 'timeout -k 5 30 "$delivery_program" refresh-status' "$source_fence" || fail 'refresh bound'

hash() { printf 'sha256:%064d' "$1"; }
sha() { printf '%040d' "$1"; }
snapshot=$(jq -cn --arg commit "$(sha 1)" --arg digest "$(hash 2)" '{release:{tag:"v0.9.9",tag_object:$commit,source_commit:$commit,release_id:9007199254740991},
  server:$digest,web:$digest,caddy:$digest,observer:null,maintenance:{tag:"v0.9.9",source_commit:$commit,digest:$digest},
  bundle_commit:$commit,bundle_hash:$digest,policy_hash:$digest,toolchain_hash:$digest,minimum_tag:"v0.4.7",
  config_revision:3,applied_config_revision:2}')
binding=$(jq -cn --arg hash "$(hash 3)" '{deployment_id:"00000002-0000-4000-8000-000000000002",request_hash:$hash,generation:7}')
free=$(jq -cn --argjson installed "$snapshot" '{schema:1,expectation:{epoch:"00000001-0000-4000-8000-000000000001",
  generation:6,revision:9,paused:true,installed:$installed},owner:null,completion:null,config_change:null}')
owned=$(jq -c --argjson binding "$binding" '.owner=$binding' <<<"$free")
committed=$(jq -c --argjson binding "$binding" '.completion={binding:$binding,installed:.expectation.installed,
  outcome:"succeeded",committed_at:"2026-12-25T02:00:00Z"}' <<<"$owned")
changing=$(jq -c '.config_change={change_id:"00000003-0000-4000-8000-000000000003",previous_revision:3,next_revision:4,
  started_at:"2026-12-25T03:00:00Z",recovery_binding:null}' <<<"$free")
recovering=$(jq -c --argjson binding "$binding" --argjson change "$(jq -c .config_change <<<"$changing")" \
  '.owner=$binding | .config_change=$change | .config_change.recovery_binding=$binding' <<<"$free")
extra=$(jq -c '.extra=true' <<<"$free")
hollow='{"schema":1,"owner":null,"config_change":null}'
write() {
  local delivery=$1 kind=${2-} operation=${3:-$token}
  jq -n --argjson delivery "$delivery" --arg kind "$kind" --arg operation "$operation" --arg tag "${4-}" '
    {minimum_release:4007,minimum_tag:"v0.4.7",updated_at:"2026-12-01T00:00:00Z",delivery:$delivery}
    + if $kind=="" then {} else {operation_id:$operation,operation_kind:$kind,
      operation_started_at:"2026-12-01T00:00:00Z",operation_checked_at:"2026-12-01T00:00:00Z"} end
    + if $tag=="" then {} else {operation_tag:$tag} end' >"$state"
}
refused() {
  local rc=0
  cp "$state" "$work/before"
  "$fence" "$@" >"$work/out" 2>"$work/err" || rc=$?
  [[ $rc == 1 && ! -s $work/out ]] && grep -q '^fence: ' "$work/err" || fail "$label: $* was not refused"
  cmp -s "$work/before" "$state" || fail "$label: the refused $* changed the state"
}
accepted() { "$fence" "$@" >"$work/out" 2>"$work/err" || fail "$label: $* was refused: $(<"$work/err")"; }
delivery_is() { [[ $(jq -c .delivery "$state") == "$1" ]] || fail "$label: the delivery state changed"; }

shapes=(null '"text"' 5 false '[]')
for value in "$free" "$extra" "$hollow"; do
  label="idle $value"
  write "$value"
  for kind in deploy rollback activate; do
    refused lock "$kind" v0.4.7
    grep -q 'enrolled for pull deployment' "$work/err" || fail "$label: $kind refusal"
  done
  accepted release "$token"
  accepted clear reason
  grep -qxF 'fence: no lock to clear' "$work/err" || fail "$label: clear"
  for kind in cutover notice_run; do
    accepted lock "$kind" v0.4.7
    [[ $(jq -r .operation_kind "$state") == "$kind" && $(<"$work/out") == "$token" ]] || fail "$label: $kind lock"
    accepted checkpoint "$token" v0.4.7
    refused release "$other"
    accepted release "$token"
    accepted lock "$kind" v0.4.7
    accepted clear reason
    jq -e 'has("operation_id") or has("operation_kind") | not' "$state" >/dev/null || fail "$label: $kind release"
  done
  for kind in account_delete totp_reencrypt view_pass_rotate; do
    accepted lock-for "$kind" v0.4.7 "$id"
    accepted lock-for "$kind" v0.4.7 "$id"
    accepted release "$id"
  done
  delivery_is "$value"
done
for value in "$owned" "$committed" "$recovering" "$(jq -c 'del(.owner)' <<<"$free")" '{}' "${shapes[@]}"; do
  for kind in '' deploy activate; do
    label="held $kind $value"
    write "$value" "$kind"
    for attempt in deploy rollback activate cutover notice_run notice_restore account_delete; do refused lock "$attempt" v0.4.7; done
    for attempt in account_delete totp_reencrypt view_pass_rotate; do refused lock-for "$attempt" v0.4.7 "$id"; done
    if [[ -n $kind ]]; then
      refused release "$token"
      refused release "$other"
    else accepted release "$token"; fi
    refused clear reason
  done
  label="held host operation $value"
  write "$value" account_delete "$id" v0.4.7
  refused release "$id"
  refused clear reason
  accepted checkpoint "$id" v0.4.7
  delivery_is "$value"
done
label='configuration change'
for value in "$changing" "$(jq -c 'del(.config_change)' <<<"$free")"; do
  write "$value"
  for kind in deploy rollback activate cutover notice_run notice_restore; do refused lock "$kind" v0.4.7; done
  for kind in account_delete totp_reencrypt view_pass_rotate; do refused lock-for "$kind" v0.4.7 "$id"; done
  refused clear reason
  accepted release "$token"
done
label='unenrolled notice run'
write null
jq 'del(.delivery)' "$state" >"$work/plain"
cp "$work/plain" "$state"
accepted lock notice_run v0.4.7
accepted release "$token"
label='rotation rebind'
write "$free" totp_reencrypt "$id" v0.4.7
printf '{}\n' >"$marker"
accepted rebind-for totp_reencrypt v0.4.7 v0.5.0 "$id"
rm "$marker"
delivery_is "$free"
label='cutover mutation'
write "$free" cutover
accepted mutation-start "$token" v0.4.7 quiesce
refused release "$token"
accepted mutation-clear "$token" quiesce
accepted release "$token"
delivery_is "$free"
[[ ! -e $work/calls ]] || fail 'a verb other than raise called the deployment program'
echo 'enrolled fence refusals passed'

raised() { jq -c --arg tag "$2" --argjson by "${3:-1}" '.expectation.installed.minimum_tag=$tag | .expectation.revision+=$by' <<<"$1"; }
raise() {
  rm -f "$work/calls"
  accepted raise "$token" "$1"
  [[ ! -s $work/out && $(head -n1 "$work/err") == "fence: raised the minimum to $1 "* ]] || fail "$label: raise output"
}
for value in "$free" "$owned" "$committed" "$changing" "$extra"; do
  label="raise $value"
  write "$value" notice_run
  before=$(jq -c 'del(.delivery,.minimum_release,.minimum_tag,.updated_at)' "$state")
  raise "$tag"
  [[ $(wc -l <"$work/err") == 1 ]] || fail "$label: extra output"
  [[ $(jq -c '[.minimum_release,.minimum_tag]' "$state") == "[$number,\"$tag\"]" ]] || fail "$label: floor"
  [[ $(jq -c 'del(.delivery,.minimum_release,.minimum_tag,.updated_at)' "$state") == "$before" ]] || fail "$label: other fields"
  delivery_is "$(raised "$value" "$tag")"
  [[ $(<"$work/calls") == "refresh-status free $tag $tag" ]] || fail "$label: status refresh"
  raise "$tag"
  delivery_is "$(raised "$value" "$tag" 2)"
  rm "$work/calls"
  refused raise "$token" "$above"
  refused raise "$token" v0.5.0
  refused raise "$other" "$tag"
  [[ ! -e $work/calls ]] || fail "$label: a refused raise refreshed the status"
done
for value in "$hollow" '{}' '{"expectation":"text"}' '{"expectation":{"revision":"9","installed":{"minimum_tag":"v0.4.7"}}}' \
  '{"expectation":{"revision":9,"installed":[]}}' "${shapes[@]}"; do
  label="raise unreadable $value"
  write "$value" deploy
  raise "$tag"
  [[ $(jq -r .minimum_tag "$state") == "$tag" ]] || fail "$label: floor"
  delivery_is "$value"
  [[ $(wc -l <"$work/calls") == 1 ]] || fail "$label: status refresh"
done
label='exhausted revision'
write "$(jq -c '.expectation.revision=9007199254740991' <<<"$free")" notice_run
refused raise "$token" "$tag"
grep -qF 'the delivery revision is exhausted' "$work/err" || fail "$label"
label='failed writer'
real_jq=$(command -v jq)
export REAL_JQ=$real_jq
stub jq <<<'if [[ -e $FENCE_TEST/kill-jq && $* == *"\$r"* ]]; then kill -KILL $$; fi; exec "$REAL_JQ" "$@"'
for value in "$free" absent; do
  if [[ $value == absent ]]; then write null notice_run; "$real_jq" 'del(.delivery)' "$state" >"$work/plain"; cp "$work/plain" "$state"
  else write "$value" notice_run; fi
  touch "$work/kill-jq"
  refused raise "$token" "$tag"
  grep -qF 'refusing to write a malformed document' "$work/err" || fail "$label"
  rm "$work/kill-jq"
done
rm "$work/bin/jq"
echo 'floor copies passed'

label='missing program'
rm "$program"
warning='fence: the floor is raised, but the public deployment status was not refreshed'
check_warned() {
  write "$free" notice_run
  raise "$tag"
  [[ $(sed -n '2,$p' "$work/err") == "$warning" ]] || fail "$label: warning"
  delivery_is "$(raised "$free" "$tag")"
  flock -x -n "$work/fence/fence.lock" true || fail "$label: the lock is still held"
}
check_warned
label='failing program'
install_program <<<'echo noise; echo noise >&2; exit 1'
check_warned
label='directory in place of the program'
rm "$program"
mkdir "$program"
check_warned
label='hanging program'
install_program <<<'trap "" TERM; echo "$$" >"$FENCE_TEST/hung"; while :; do sleep 0.2; done'
started=$SECONDS
check_warned
((SECONDS - started < 15)) || fail "$label: no bound"
if kill -0 "$(<"$work/hung")" 2>/dev/null; then fail "$label: the program survived"; fi
echo 'status refresh failures passed'

install_program <<<'if [[ -e $FENCE_TEST/kill-at && $(<"$FENCE_TEST/kill-at") == program ]]; then kill -KILL "$(<"$FENCE_TEST/pid")"; fi'
for command in sync mv; do
  real=$(command -v "$command")
  stub "$command" <<STUB
at=\$(cat "\$FENCE_TEST/kill-at" 2>/dev/null)
name=$command
if [[ \$name == sync && -d \${!#} ]]; then
  name=read-sync
  [[ ! -e \$FENCE_TEST/moved ]] || name=sync-directory
fi
die() { kill -KILL "\$(<"\$FENCE_TEST/pid")" "\$PPID" 2>/dev/null; exit 1; }
[[ \$at != "before-\$name" ]] || die
"$real" "\$@" || exit
[[ \$name != mv ]] || : >"\$FENCE_TEST/moved"
[[ \$at != "after-\$name" ]] || die
STUB
done
for point in {before,after}-{read-sync,sync,mv,sync-directory} program; do
  label="kill $point"
  write "$free" notice_run
  cp "$state" "$work/before"
  rm -f "$work/moved"
  printf '%s\n' "$point" >"$work/kill-at"
  rc=0
  { bash -c 'echo "$$" >"$FENCE_TEST/pid"; exec "$@"' _ "$fence" raise "$token" "$tag" >/dev/null 2>&1; } 2>/dev/null || rc=$?
  rm "$work/kill-at"
  [[ $rc != 0 ]] || fail "$label: the raise survived"
  case $point in
    *-sync | before-mv) cmp -s "$work/before" "$state" || fail "$label: a partial write" ;;
    *)
      delivery_is "$(raised "$free" "$tag")"
      [[ $(jq -r .minimum_tag "$state") == "$tag" ]] || fail "$label: the floors differ" ;;
  esac
  revision=$(jq .delivery.expectation.revision "$state")
  accepted raise "$token" "$tag"
  delivery_is "$(raised "$free" "$tag" $((revision - 9 + 1)))"
done
rm "$work/bin/sync" "$work/bin/mv" "$program"
echo 'interrupted raises passed'

label='concurrent raises'
install_program <<<'echo called >>"$FENCE_TEST/calls"'
for round in 1 2 3; do
  write "$free" notice_run
  rm -f "$work/calls"
  pids=()
  for target in v0.5.0 "$tag"; do
    "$fence" raise "$token" "$target" >/dev/null 2>"$work/err-$target" &
    pids+=("$!")
  done
  done_count=0
  for pid in "${pids[@]}"; do if wait "$pid"; then done_count=$((done_count + 1)); fi; done
  ((done_count >= 1)) || fail "$label: round $round lost both"
  if ((done_count == 1)); then grep -q 'is below the minimum release' "$work/err-v0.5.0" || fail "$label: round $round refusal"; fi
  [[ $(jq -r .minimum_tag "$state") == "$tag" ]] || fail "$label: round $round floor"
  delivery_is "$(raised "$free" "$tag" "$done_count")"
  [[ $(wc -l <"$work/calls") == "$done_count" ]] || fail "$label: round $round refresh"
done
label='same concurrent raises'
write "$free" notice_run
"$fence" raise "$token" "$tag" 2>/dev/null & first=$!
"$fence" raise "$token" "$tag" 2>/dev/null & second=$!
wait "$first" && wait "$second" || fail "$label"
delivery_is "$(raised "$free" "$tag" 2)"
echo 'concurrent raises passed'

export REAL_FLOCK
REAL_FLOCK=$(command -v flock)
stub flock <<'STUB'
echo attempt >>"$FENCE_TEST/attempts"
"$REAL_FLOCK" "$@" || exit
[[ ! -e $FENCE_TEST/churn ]] || rm -f "$FENCE_DIR/fence.lock"
STUB
lock=$work/fence/fence.lock
attempts() { [[ $(wc -l 2>/dev/null <"$work/attempts") -ge $1 ]]; }
settled() { attempts 2 || ! kill -0 "$waiter" 2>/dev/null; }
swap_lock() {
  case $1 in
    removed) rm "$lock" ;;
    replaced)
      : >"$work/new-lock"
      mv "$work/new-lock" "$lock" ;;
    directory)
      cp -R "$work/fence" "$work/new-fence"
      mv "$work/fence" "$work/old-fence"
      mv "$work/new-fence" "$work/fence"
      rm -r "$work/old-fence" ;;
  esac
}
wait_under_swap() {
  rm -f "$work/attempts"
  exec {old_fd}>>"$lock"
  "$REAL_FLOCK" -x "$old_fd"
  (exec {old_fd}>&-; exec "$1" raise "$token" "$tag") >/dev/null 2>"$work/err" &
  waiter=$!
  test_wait "$label: first attempt" 60 0.05 attempts 1 || exit 1
  swap_lock "$2"
  exec {new_fd}>>"$lock"
  "$REAL_FLOCK" -x "$new_fd"
}
for change in removed replaced directory; do
  label="lock file $change under a waiter"
  write "$free" notice_run
  wait_under_swap "$fence" "$change"
  jq '.operation_checked_at="2026-12-02T00:00:00Z"' "$state" >"$work/second-writer"
  exec {old_fd}>&-
  test_wait "$label: second attempt" 60 0.05 settled || exit 1
  cp "$work/second-writer" "$state"
  exec {new_fd}>&-
  wait "$waiter" || fail "$label: $(<"$work/err")"
  [[ $(jq -r '"\(.minimum_tag) \(.operation_checked_at)"' "$state") == "$tag 2026-12-02T00:00:00Z" ]] || fail "$label: an update was lost"
  delivery_is "$(raised "$free" "$tag")"
  [[ $(wc -l <"$work/attempts") == 2 ]] || fail "$label: attempts"
done
label='one attempt'
rm "$work/attempts"
accepted read
[[ $(wc -l <"$work/attempts") == 1 ]] || fail "$label"
grep -qF 'deadline=$((SECONDS + 30)) left=30' "$source_fence" || fail 'lock wait'
sed 's/deadline=$((SECONDS + 30)) left=30/deadline=$((SECONDS + 3)) left=3/' "$fence" >"$work/short-fence.sh"
chmod +x "$work/short-fence.sh"
label='total wait'
write "$free" notice_run
cp "$state" "$work/before"
started=$SECONDS
wait_under_swap "$work/short-fence.sh" replaced
sleep 1
exec {old_fd}>&-
if wait "$waiter"; then fail "$label: took a held lock"; fi
((SECONDS - started <= 6)) || fail "$label: the wait restarted"
exec {new_fd}>&-
grep -qxF "fence: could not take $lock within 30 s" "$work/err" || fail "$label: message"
cmp -s "$work/before" "$state" || fail "$label: state"
label='changing lock file'
touch "$work/churn"
started=$SECONDS
rc=0
"$work/short-fence.sh" raise "$token" "$tag" >"$work/out" 2>"$work/err" || rc=$?
rm "$work/churn"
((rc == 1 && SECONDS - started >= 2 && SECONDS - started <= 6)) || fail "$label: bound"
[[ ! -s $work/out && $(<"$work/err") == "fence: $lock was replaced while waiting; could not take the current file within 30 s" ]] || fail "$label: message"
cmp -s "$work/before" "$state" || fail "$label: state"
accepted raise "$token" "$tag"

idle() { write null; jq 'del(.delivery)' "$state" >"$work/plain"; cp "$work/plain" "$state"; }
bundle=$work/operations/.bundle.lock
bundle_under_waiter() {
  idle
  rm -f "$work/attempts"
  exec {old_fd}>>"$bundle"
  "$REAL_FLOCK" -x "$old_fd"
  (exec {old_fd}>&-; exec "$fence" lock deploy v0.4.7) >"$work/out" 2>"$work/err" &
  waiter=$!
  test_wait "$label: first attempt" 60 0.05 attempts 1 || exit 1
  : >"$work/new-lock"
  chmod "$1" "$work/new-lock"
  mv "$work/new-lock" "$bundle"
  exec {new_fd}>>"$bundle"
  "$REAL_FLOCK" -x "$new_fd"
  exec {old_fd}>&-
  test_wait "$label: second attempt" 60 0.05 settled || exit 1
  sleep 0.5
}
label='bundle lock replaced under a waiter'
bundle_under_waiter 600
jq -e 'has("operation_id") | not' "$state" >/dev/null || fail "$label: locked beside the holder of the current file"
exec {new_fd}>&-
wait "$waiter" || fail "$label: $(<"$work/err")"
[[ $(<"$work/out") == "$token" ]] || fail "$label: token"
label='unsafe bundle lock under a waiter'
bundle_under_waiter 644
exec {new_fd}>&-
if wait "$waiter"; then fail "$label: accepted"; fi
[[ $(<"$work/err") == 'fence: unsafe bundle lock' ]] || fail "$label: $(<"$work/err")"
chmod 600 "$bundle"
rm "$work/bin/flock"

label='linked fence lock'
idle
rm "$lock"
: >"$work/lock-target"
ln -s "$work/lock-target" "$lock"
refused lock deploy v0.4.7
grep -qxF "fence: $lock is a symlink" "$work/err" || fail "$label: $(<"$work/err")"
refused read
rm "$lock"

real_sync=$(command -v sync)
stub sync <<STUB
printf '%s\n' "\$*" >>"\$FENCE_TEST/syncs"
exec "$real_sync" "\$@"
STUB
durable() {
  rm -f "$work/syncs"
  accepted "$@"
  grep -qxF "$work/fence" "$work/syncs" 2>/dev/null || fail "$label: $* answered before the directory was synced"
}
label='repeated answer'
idle
durable init
durable release "$token"
durable clear reason
accepted lock-for account_delete "$tag" "$id"
durable lock-for account_delete "$tag" "$id"
durable database-change
durable database-change-start "$id" "$tag"
durable database-change-start "$id" "$tag"
grep -qF "$work/fence/.database-change." "$work/syncs" && fail "$label: rewrote an existing marker"
durable database-change-undo "$id"
durable database-change-start "$id" "$tag"
grep -qF "$work/fence/.database-change." "$work/syncs" || fail "$label: the marker was renamed before it was synced"
durable database-change-clear "$id"

stub sync <<'STUB'
[[ $* != "$FENCE_DIR" ]] || exit 1
STUB
printf '{"release_number":%s}\n' "$number" >"$work/release.json"
for label in 'failing sync without delivery' 'failing sync with delivery'; do
  if [[ $label == *without* ]]; then idle; else write "$free"; fi
  for unit in aboutme-maintenance postgresql@18-main aboutme-server aboutme-crowdsec-retention.service; do
    accepted check "$number" "$unit"
    grep -qF "could not sync $work/fence; judging the start by what was read" "$work/err" || fail "$label: silent $unit"
    accepted check-current "$unit"
  done
  if "$fence" check 4000 aboutme-server >/dev/null 2>&1; then fail "$label: started below the minimum"; fi
  for unit in aboutme-server aboutme-caddy; do
    printf '{}\n' >"$marker"
    refused check "$number" "$unit"
    rm "$marker"
    printf '{}\n' >"$work/fence/database-change.json"
    refused check "$number" "$unit"
    rm "$work/fence/database-change.json"
  done
  refused read
  refused init
  refused release "$token"
  refused clear reason
  refused lock notice_run "$tag"
  refused lock-for account_delete "$tag" "$id"
  refused database-change
done
rm "$work/bin/sync"
echo 'delivery fence tests passed'
