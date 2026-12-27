#!/usr/bin/env bash
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")/.." && pwd)
# shellcheck source=deploy/vn/host/operation-state.sh
source "$here/host/operation-state.sh"
# shellcheck source=deploy/vn/host/operation-account.sh
source "$here/host/operation-account.sh"
fail() { echo "host-operations-review-test: $1" >&2; exit 1; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
user=018f5b6a-9a3e-7c21-8b1e-000000000030
python3 - "$here/host/operation-state.sh" "$work/state.py" <<'PY'
import pathlib, sys
source = pathlib.Path(sys.argv[1]).read_text().split("<<'PY'\n", 1)[1].split('\nPY\n', 1)[0]
pathlib.Path(sys.argv[2]).write_text(source.replace('s.st_uid != 0', 's.st_uid != os.getuid()'))
PY
operations_dir=$work/records
mkdir -m 0700 "$operations_dir"
sed -e "s|^lib=/usr/local/lib/aboutme$|lib=$here/host|" \
  -e "s|EUID == 0|EUID == $(id -u)|" "$here/host/operation-run.sh" >"$work/runner.sh"
# shellcheck source=deploy/vn/host/operation-run.sh
source "$work/runner.sh"
operation_state() { python3 "$work/state.py" "$1" "${2:-}" "$operations_dir"; }
new_state() {
  local request=$1
  jq -cn --arg id "$request" --arg user "$user" --arg at "$(date -u +%Y-%m-%dT%H:%M:%SZ)" '
    {schemaVersion:1,requestId:$id,kind:"account-delete",phase:"planned",outcome:"pending",createdAt:$at,
    expiresAt:"2099-01-01T00:00:00Z",planningDeadline:$at,evidenceAt:$at,
    confirmation:("delete-account:"+$id+":"+$user+":valid-slug"),flagsHash:("a"*64),dbSecretId:"synthetic",
    release:{release_tag:"v0.7.9",release_number:7009,maintenance_tag:"v0.7.9",maintenance_number:7009,
    server_image:("ghcr.io/dannyota/aboutme-server@sha256:"+("a"*64)),web_image:("ghcr.io/dannyota/aboutme-web@sha256:"+("b"*64)),
    caddy_image:("ghcr.io/dannyota/aboutme-caddy@sha256:"+("c"*64)),maintenance_image:("ghcr.io/dannyota/aboutme-caddy@sha256:"+("d"*64))},
    action:{userId:$user,reportedSlug:"valid-slug",shownSlugs:["valid-slug"],returnedSlugs:null,writeOutcome:"not_started",publicVerification:"pending",physicalCleanup:"pending"},
    challenge:null,recoveryCopy:null,proofReceipt:null,attemptCount:0,attempts:[],intent:"none",pendingVerb:"none",fenceHeld:false,reserved:true,closureQuiescent:true}'
}
request_id() { printf '%042dA' "$1"; }
operation_review_dir=$work/review-run lib=$work/lib
mkdir -p "$lib"
printf '#!/usr/bin/env bash\nexit 0\n' >"$lib/fence.sh"
chmod +x "$lib/fence.sh"
review=018f5b6a-9a3e-7c21-8b1e-000000000040
operation_initialize() { :; }
release_doc=$(new_state "$id" | jq -c .release)
account_live() { live_release=$release_doc flags_hash=$(printf '%064d' 0) db_secret_id=synthetic; }
account_attempts_stopped() { :; }
request_unit_stopped() { :; }
request_fence() { :; }
request_release() {
  state=$(jq '.fenceHeld=false | .reserved=(.phase=="planned") | .closureQuiescent=true | .pendingVerb="none"' <<<"$state")
  operation_save
}
request_lock() { exec {request_fd}>"$work/request.lock"; operation_load "$id"; }
request_start() { (operation_load "$id" && operation_effect) >/dev/null 2>&1 || true; }
timeout() { shift; "$@"; }
podman() {
  case $1 in
    create) printf '%s\n' "${*: -3}" >>"$work/review-commands" ;;
    start)
      if [[ -e $operation_review_dir ]]; then
        stat -c '%a' "$operation_review_dir" "$operation_review_dir"/*.output >"$work/modes"
      fi
      cat "$work/server-output"; return "$server_rc"
      ;;
    *) fail 'unexpected Podman call' ;;
  esac
}
server_output() {
  printf 'account user=%s slugs=\n' "$user"
  printf 'review id=%s saved=2026-09-06T01:02:03Z name="Ada"\n' "$review"
  printf 'comment "%s"\n' "$@"
  echo 'account-delete: end'
}
worst=$(printf '\\u003c%.0s' {1..390})
comments=()
for _ in {1..20}; do comments+=("$worst"); done
server_output 'PRIVATEMARKER \u001b[2J' "${comments[@]}" >"$work/server-output"
(($(wc -c <"$work/server-output") > 26000 && $(wc -l <"$work/server-output") == 24)) || fail 'worst-case fixture'
server_rc=0
request_new "$review" reviewId >"$work/review-reply" || fail 'review plan refused'
plan=$(head -n1 "$work/review-reply")
id=$(jq -r .requestId <<<"$plan")
[[ $(jq -r .phase <<<"$plan") == planned && $(jq -r .action.reviewId <<<"$plan") == "$review" &&
  $(jq -r .confirmation <<<"$plan") == "delete-account:$id:$user:review:$review" ]] || fail 'review plan'
[[ $(tail -n +2 "$work/review-reply") == "$(sed '1d;$d' "$work/server-output")" ]] || fail 'review lines not delivered'
[[ $(<"$work/review-commands") == "account-delete show-review $review" ]] || fail 'review show command'
if grep -rqE 'PRIVATEMARKER|u003c|Ada' "$operations_dir"; then fail 'review text reached request state'; fi
[[ -z $(ls -A "$operation_review_dir") ]] || fail 'review text retained'
[[ $(<"$work/modes") == $'700\n600' ]] || fail 'review directory or file mode'
planned=$id
[[ $(account_review_file) == "$operation_review_dir/$id.review" ]] || fail 'review file path'
(
  operation_save() { state=$(operation_state save "$id" 3<<<"$state") && { [[ ! -e $(account_review_file) ]] || stat -c '%a' "$(account_review_file)" >"$work/review-mode"; }; }
  request_new "$review" reviewId >/dev/null
) || fail 'second review plan refused'
[[ $(<"$work/review-mode") == 600 ]] || fail 'review file mode'

refused_plan() {
  [[ $(jq -r '[.phase,.outcome,(.confirmation//"-"),(.reserved|tostring)]|join(":")' "$operations_dir/$1/state.json") == closed:refused:-:false ]]
}
answer=$(request_new "$review" reviewId) || fail 'third review plan refused'
id=$(head -n1 <<<"$answer" | jq -r .requestId)
for verb in apply resume; do
  answer=$(request_new "$review" reviewId) || fail 'review plan refused'
  id=$(head -n1 <<<"$answer" | jq -r .requestId)
  if (request_existing "$verb" "delete-account:$id:$user:review:$review") >/dev/null 2>&1; then
    fail "$verb accepted a review that was never confirmed shown"
  fi
  refused_plan "$id" || fail "unshown review plan left open after $verb"
done
(
  operation_output() { return 1; }
  request_new "$review" reviewId >/dev/null 2>&1
) && fail 'failed delivery reported success'
for path in "$operations_dir"/*/; do
  [[ $(jq -r .phase "$path/state.json") != planned || ${path%/} == */"$planned" ]] && continue
  id=${path%/} id=${id##*/}
  refused_plan "$id" && continue
  [[ ! -e $path/shown ]] || fail 'failed delivery marked shown'
done
newest=$(ls -td "$operations_dir"/*/ | head -n1)
id=${newest%/} id=${id##*/}
refused_plan "$id" || fail 'failed delivery left the plan open'
[[ -z $(ls -A "$operation_review_dir") ]] || fail 'failed delivery retained the text'
(
  request_finish() { exit 1; }
  operation_main request <<<"{\"verb\":\"show-review\",\"kind\":\"account-delete\",\"reviewId\":\"$review\"}" >/dev/null 2>&1
) && fail 'interrupted review request succeeded'
[[ -z $(ls -A "$operation_review_dir") ]] || fail 'an interrupted request retained the text'

(
  request_unit_stopped() { return 1; }
  sleep() { SECONDS=$((SECONDS + 61)); }
  request_fence() { state=$(jq '.fenceHeld=true' <<<"$state"); operation_save; }
  answer=$(request_new "$review" reviewId) || fail 'a slow unit hid the request'
  [[ $(wc -l <<<"$answer") == 1 ]] || fail 'a slow unit delivered review text'
  slow=$(jq -r .requestId <<<"$answer")
  [[ $(jq -r '[.phase,.outcome]|join(":")' "$operations_dir/$slow/state.json") == planned:pending ]] ||
    fail 'a slow unit was refused without the lock'
  printf '%s\n' "$slow" >"$work/slow"
) || exit 1
id=$(<"$work/slow")
if (request_existing apply "delete-account:$id:$user:review:$review") >/dev/null 2>&1; then fail 'undelivered slow plan applied'; fi
refused_plan "$id" || fail 'undelivered slow plan left open'
[[ $(jq -r .fenceHeld "$operations_dir/$id/state.json") == false ]] || fail 'refused slow plan kept the fence'

answer=$(request_new "$review" reviewId) || fail 'finish fixture'
id=$(head -n1 <<<"$answer" | jq -r .requestId)
touch "$operation_review_dir/$id.review" "$operation_review_dir/$id.output"
operation_load "$id"
request_finish || fail 'finish refused'
[[ -z $(ls -A "$operation_review_dir") ]] || fail 'finishing a request retained the text'
(operation_main request <<<"{\"verb\":\"shown\",\"requestId\":\"$id\"}") >/dev/null || fail 'shown refused'
jq -c '.expiresAt="2000-01-01T00:00:00Z"' "$operations_dir/$id/state.json" >"$work/expired"
cat "$work/expired" >"$operations_dir/$id/state.json"
if (request_existing apply "delete-account:$id:$user:review:$review") >/dev/null 2>&1; then fail 'expired review plan applied'; fi
[[ $(jq -r .phase "$operations_dir/$id/state.json") != accepted ]] || fail 'expired review plan accepted'

(
  request_unit_stopped() { return 1; }
  sleep() { SECONDS=$((SECONDS + 61)); }
  request_start() { :; }
  request_fence() { state=$(jq '.fenceHeld=true' <<<"$state"); operation_save; }
  answer=$(operation_main request <<<"{\"verb\":\"show-review\",\"kind\":\"account-delete\",\"reviewId\":\"$review\"}") || fail 'a late unit hid the request'
  id=$(jq -r .requestId <<<"$answer")
  [[ $(jq -r .phase <<<"$answer") == planning && -z $(ls -A "$operation_review_dir") ]] || fail 'late unit fixture'
  (operation_load "$id" && operation_effect) >/dev/null 2>&1 && fail 'a unit planned a review that nobody waits for'
  [[ -z $(ls -A "$operation_review_dir") ]] || fail 'a unit wrote review text that nobody waits for'
  [[ $(jq -r '[.phase,.outcome]|join(":")' "$operations_dir/$id/state.json") == closed:refused ]] || fail 'an unread review stayed applicable'
) || exit 1

signals=$work/signals
mkdir -p "$signals/lib" "$signals/run"
for name in "$here"/host/operation-*.sh; do
  sed -e "s|^lib=/usr/local/lib/aboutme$|lib=$signals/lib|" -e "s|/usr/local/lib/aboutme/operation-run.sh|$signals/lib/operation-run.sh|" \
    -e "s|/run/aboutme/|$signals/run/|g" -e "s|^operation_review_dir=.*|operation_review_dir=$signals/review|" \
    -e "s|EUID == 0|EUID == $(id -u)|" -e "s|== 0:600|== $(id -u):600|" "$name" >"$signals/lib/${name##*/}"
done
cat >>"$signals/lib/operation-rotation.sh" <<STUB
operation_initialize() { operations_dir=$operations_dir; }
operation_state() { python3 "$work/state.py" "\$1" "\${2:-}" "\$operations_dir"; }
account_live() { live_release='$release_doc' flags_hash=$(printf '%064d' 0) db_secret_id=synthetic; }
STUB
cat >"$signals/unit.sh" <<'STUB'
request_fence() { :; }
operation_main run "$1"
STUB
cat >"$signals/request.sh" <<'STUB'
request_start() { :; }
request_unit_stopped() { return 1; }
operation_output() { :; }
sleep() { : >"$operation_review_dir/$id.output"; touch "$SIGNALS/ready"; command sleep 30; }
operation_main request <<<"$1"
STUB
cat >"$signals/lib/workload-lock.sh" <<'STUB'
#!/usr/bin/env bash
id=${!#}
touch "$SIGNALS/review/$id.output" "$SIGNALS/run/operation-$id" "$SIGNALS/output/output" "$SIGNALS/ready"
sleep 30
STUB
chmod +x "$signals/lib/workload-lock.sh"
export SIGNALS=$signals
mkdir -m 0700 "$signals/review"
interrupted=$(request_id 1)
operation_state new '' 3<<<"$(new_state "$interrupted" | jq '.phase="accepted" | .confirmation=null | .expiresAt=null | .pendingVerb="apply"')" >/dev/null
ln -s "$operations_dir/$interrupted" "$signals/output"
for signal in HUP INT TERM PIPE; do
  for process in unit request; do
    argument=$interrupted
    [[ $process == unit ]] || argument="{\"verb\":\"show-review\",\"kind\":\"account-delete\",\"reviewId\":\"$review\"}"
    rm -f "$signals/ready"
    # shellcheck disable=SC2016
    python3 "$here/tests/lib/signal-group.py" "$signal" "$signals/ready" \
      bash -c 'source "$SIGNALS/lib/operation-run.sh"; source "$SIGNALS/$1.sh" "$2"' bash "$process" "$argument" || fail "the $process process did not stop on $signal"
    [[ -z $(find "$signals/review" "$signals/run" -mindepth 1) && ! -e $operations_dir/$interrupted/output ]] ||
      fail "$signal to the $process process left its private files"
  done
done
touch "$operations_dir/$interrupted/output" "$operations_dir/$interrupted/.write-left"
operation_state prune '' >/dev/null || fail 'prune refused'
[[ -z $(find "$operations_dir/$interrupted" -name output -o -name '.write-*') ]] || fail 'prune kept the private files of a killed process'

broken=$(request_id 0)
mkdir -m 0700 "$operations_dir/$broken"
(umask 077; echo nonsense >"$operations_dir/$broken/state.json")
touch "$operation_review_dir/$id.review" "$operation_review_dir/$id.output"
(operation_prune) >/dev/null 2>&1 && fail 'prune hid a malformed record'
[[ -z $(ls -A "$operation_review_dir") ]] || fail 'prune retained review text'
rm -rf "${operations_dir:?}/$broken"

# shellcheck source=deploy/vn/host/operation-repair.sh
source "$here/host/operation-repair.sh"
lib=$work/lib
rotation_flags_file=$work/repair-flags
printf 'CHANGE_REVIEW_ENABLED=true\n' >"$rotation_flags_file"
state='{"release":{"release_number":10006}}'
for floors in '10006 10006' '10007 10006' '10006 10007'; do
  printf '#!/usr/bin/env bash\necho %q\n' "{\"minimum_release\":${floors#* }}" >"$lib/fence.sh"
  if repair_floors "{\"release_number\":${floors% *}}"; then fail "repair accepted change review below its floor: $floors"; fi
done
printf '#!/usr/bin/env bash\necho %q\n' '{"minimum_release":10007}' >"$lib/fence.sh"
repair_floors '{"release_number":10007}' || fail 'repair refused change review at its floor'
state='{"release":{"release_number":10008}}'
if repair_floors '{"release_number":10007}'; then fail 'repair accepted a release below the saved one'; fi
printf '#!/usr/bin/env bash\nexit 0\n' >"$lib/fence.sh"

answer=$(request_new "$review" reviewId) || fail 'final review plan refused'
id=$(head -n1 <<<"$answer" | jq -r .requestId)
(operation_main request <<<"{\"verb\":\"shown\",\"requestId\":\"$id\"}") >/dev/null || fail 'shown refused'

head -c 66000 /dev/zero | tr '\0' a >"$work/server-output"
oversized=$(request_new "$review" reviewId) || fail 'oversized review request failed'
[[ $(wc -l <<<"$oversized") == 1 && $(jq -r .outcome <<<"$oversized") == refused ]] || fail 'oversized review planned'
for bad in escape status; do
  server_output text >"$work/server-output"
  case $bad in
    escape) sed -i '$i comment "\x1b[2J"' "$work/server-output" ;;
    status) sed -i '$i deleted user=x slugs=' "$work/server-output" ;;
  esac
  answer=$(request_new "$review" reviewId) || fail 'unsafe review request failed'
  [[ $(wc -l <<<"$answer") == 1 && $(jq -r .outcome <<<"$answer") == refused && -z $(ls -A "$operation_review_dir") ]] ||
    fail "unsafe review planned: $bad"
done
printf 'not found: %s\naccount-delete: end\n' "$review" >"$work/server-output"
server_rc=4 rc=0
(request_new "$review" reviewId) >"$work/review-reply" 2>"$work/review-error" || rc=$?
[[ $rc == 4 && ! -s $work/review-reply && $(<"$work/review-error") == not_found ]] || fail 'absent review'

operation_load "$id"
for confirmation in "delete-account:$id:$user:valid-slug" "delete-account:$id:$user:review:$user"; do
  if (request_existing apply "$confirmation") >/dev/null 2>&1; then fail 'wrong review confirmation applied'; fi
done
: >"$work/review-commands"
printf 'deleted user=%s slugs=\naccount-delete: end\n' "$user" >"$work/server-output"
server_rc=0
request_start() { :; }
(request_existing apply "delete-account:$id:$user:review:$review") >/dev/null || fail 'review apply refused'
operation_load "$id"
account_delete || fail 'review delete'
[[ $(<"$work/review-commands") == "confirm-review $review $user" && $(jq -r .action.writeOutcome <<<"$state") == committed &&
  $(jq -c .action.returnedSlugs <<<"$state") == '[]' ]] || fail 'review delete command or result'
printf 'mismatch: %s was not written by %s; nothing deleted\naccount-delete: end\n' "$review" "$user" >"$work/server-output"
[[ $(account_parse_write 5 "$work/server-output" "$user" "$review" review | jq -r .writeOutcome) == mismatch ]] || fail 'review mismatch'
[[ $(account_parse_write 5 "$work/server-output" "$user" "$review" | jq -r .writeOutcome) == unknown ]] || fail 'slug form took a review line'
printf 'not found: %s\naccount-delete: end\n' "$review" >"$work/server-output"
[[ $(account_parse_write 4 "$work/server-output" "$user" "$review" review | jq -r .writeOutcome) == not_found ]] || fail 'review not found'

state=$(jq '.evidenceAt="2000-01-01T00:00:00Z"' "$operations_dir/$id/state.json")
printf '%s\n' "$state" >"$operations_dir/$id/state.json"
operation_state prune '' >/dev/null
[[ $(jq -r '.action|has("reviewId") and .reviewId==null and (has("reportedSlug")|not)' "$operations_dir/$id/state.json") == true ]] ||
  fail 'expired review target retained'
echo 'host operation deletion by review passed'
