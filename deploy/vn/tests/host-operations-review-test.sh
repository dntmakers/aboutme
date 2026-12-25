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
request_release() { state=$(jq '.fenceHeld=false | .closureQuiescent=true | .pendingVerb="none"' <<<"$state"); operation_save; }
request_lock() { exec {request_fd}>"$work/request.lock"; operation_load "$id"; }
request_start() { (operation_load "$id" && operation_effect) >/dev/null 2>&1 || true; }
timeout() { shift; "$@"; }
podman() {
  case $1 in
    create) printf '%s\n' "${*: -3}" >>"$work/review-commands" ;;
    start) cat "$work/server-output"; return "$server_rc" ;;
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
