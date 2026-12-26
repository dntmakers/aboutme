#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)

forward_proof() {
  # shellcheck source=../deploy/vn/scripts/ssh-lib.sh
  source "$root/deploy/vn/scripts/ssh-lib.sh"
  jq -cn --arg id "$id" --arg phase "$1" --arg nonce "$2" --arg result "$3" \
    '{verb:"proof",requestId:$id,phase:$phase,nonce:$nonce,result:$result}' |
    ssh -p "$SSH_PORT" -o BatchMode=yes -o StrictHostKeyChecking=yes -o ForwardAgent=no \
      -o ServerAliveInterval=15 -o ServerAliveCountMax=4 \
      "aboutme-admin@${DEPLOY_HOST:?}" 'sudo /usr/local/lib/aboutme/operation-run.sh request' 2>/dev/null
}

say() { printf 'host-operations-proof: %s\n' "$*" >&2 || true; }
stop() { say "$*"; exit 1; }

post_challenge() {
  local temporary=$run/control/.phase
  jq -cn --arg id "$id" --arg digest "$digest" --arg phase "$1" --arg nonce "$2" \
    '{requestId:$id,digest:$digest,phase:$phase,nonce:$nonce}' >"$temporary"
  chmod 0600 "$temporary"
  mv -f "$temporary" "$run/control/phase.json"
  outstanding_phase=$1 outstanding_nonce=$2
}

read_reply() {
  python3 -I - "$run/reply/result.json" "$id" "$digest" "$outstanding_phase" "$outstanding_nonce" <<'PYTHON'
import json, os, stat, sys
path, request, digest, phase, nonce = sys.argv[1:]
def pairs(items):
    out = dict(items)
    if len(out) != len(items): raise ValueError('duplicate')
    return out
try:
    info = os.lstat(path)
except FileNotFoundError:
    sys.exit(3)
try:
    if not stat.S_ISREG(info.st_mode) or info.st_size > 1024: raise ValueError('file')
    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW), 'rb') as f:
        reply = json.loads(f.read(1025), object_pairs_hook=pairs)
    if not isinstance(reply, dict) or set(reply) != {'requestId', 'digest', 'phase', 'nonce', 'result'}: raise ValueError('fields')
    if reply['nonce'] != nonce: sys.exit(3)
    if (reply['requestId'], reply['digest'], reply['phase']) != (request, digest, phase) or reply['result'] not in ('pass', 'fail'): raise ValueError('tuple')
    print(reply['result'])
except (ValueError, TypeError, OSError):
    sys.exit(1)
PYTHON
}

finish_browser() {
  local nonce stop_at result
  [[ -n $browser ]] && kill -0 "$browser" 2>/dev/null || return 0
  nonce=$(head -c32 /dev/urandom | basenc --base64url | tr -d '=\n')
  post_challenge finish "$nonce"
  stop_at=$((SECONDS + 1980))
  while kill -0 "$browser" 2>/dev/null && ((SECONDS < stop_at)); do
    if result=$(read_reply); then
      say "cleanup $result"
      break
    fi
    sleep 1
  done
}

cleanup_rotation() {
  local status=$?
  trap - EXIT INT TERM
  trap '' HUP
  finish_browser
  rm -rf -- "$run"
  rm -f -- "$input/request.json"
  exit "$status"
}

drive_browser() {
  local status phase due challenge nonce expires result rc now
  local -a seen=()
  local observed='' answered='' poll=${ABOUTME_HOSTOPS_POLL_SECONDS:-15}
  outstanding_nonce='' outstanding_phase=''
  local outstanding_until=0
  while kill -0 "$browser" 2>/dev/null; do
    now=$(date +%s)
    if [[ -n $outstanding_nonce ]]; then
      rc=0
      result=$(read_reply) || rc=$?
      if ((rc == 0)); then
        say "$outstanding_phase $result"
        forward_proof "$outstanding_phase" "$outstanding_nonce" "$result" >/dev/null ||
          say "the host did not accept the $outstanding_phase result; run resume for a new challenge"
        answered=$outstanding_phase outstanding_nonce=''
        say 'continue the rotation with operations.sh'
      elif ((rc != 3)); then
        stop 'the browser reply is malformed'
      elif ((now >= outstanding_until)); then
        say "the $outstanding_phase challenge expired"
        answered=$outstanding_phase outstanding_nonce=''
      else
        sleep 1
      fi
      continue
    fi
    status=$(bash "$root/deploy/vn/scripts/operations.sh" status "$id" 2>/dev/null) || { sleep "$poll"; continue; }
    phase=$(jq -r .phase <<<"$status")
    [[ $phase == "$observed" ]] || answered=''
    observed=$phase
    [[ $phase != closed ]] || { say "request closed: $(jq -r .outcome <<<"$status")"; return 0; }
    case $kind:$phase in
      *:prepared | *:maintenance) due=$phase ;;
      totp-rotate:waiting | view-pass-rotate:serving) due=serving ;;
      totp-rotate:retired) due=retired ;;
      *) due='' ;;
    esac
    if [[ -z $due ]]; then sleep "$poll"; continue; fi
    challenge=$(jq -c --arg due "$due" '.challenge | select(.!=null and .phase==$due)' <<<"$status")
    if [[ -n $challenge ]]; then
      nonce=$(jq -r .nonce <<<"$challenge")
      expires=$(date -u -d "$(jq -r .expiresAt <<<"$challenge")" +%s)
      if [[ " ${seen[*]} " != *" $nonce "* ]] && ((expires > now + 30)); then
        seen+=("$nonce") outstanding_until=$expires
        post_challenge "$due" "$nonce"
        continue
      fi
    fi
    if [[ $answered != "$due" ]] && { [[ -z $challenge ]] || ((expires <= now + 30)); }; then
      bash "$root/deploy/vn/scripts/operations.sh" verify "$id" >/dev/null 2>&1 || true
    fi
    sleep "$poll"
  done
}

rotation_proof() {
  local status mode tag image iidfile
  [[ $(id -u) != 0 ]] || stop 'must not run as root'
  [[ -d $input && ! -L $input && $(stat -c '%u:%a' "$input") == "$(id -u):700" ]] ||
    stop 'the production input directory is missing or not mode 0700'
  [[ -f $input/account.env && ! -L $input/account.env && $(stat -c '%u:%a' "$input/account.env") == "$(id -u):600" ]] ||
    stop 'account.env is missing or not mode 0600'
  grep -Fxq 'ABOUTME_TEST_IDENTITY=disposable-proof-account' "$input/account.env" ||
    stop 'account.env does not mark a disposable proof identity'
  local pidfile pid record
  for pidfile in "$root"/.dev/*.pid "$root"/.dev/native-https/run/*.pid; do
    [[ -f $pidfile && ! -L $pidfile ]] || continue
    pid=$(<"$pidfile")
    [[ $pid =~ ^[0-9]+$ ]] && kill -0 "$pid" 2>/dev/null && stop 'an aboutme development stack is active'
  done
  for record in "$root"/.dev/native-https/run/session*; do
    [[ ! -e $record && ! -L $record ]] || stop 'development session state exists'
  done

  status=$(bash "$root/deploy/vn/scripts/operations.sh" status "$id") || stop 'cannot read the request'
  kind=$(jq -r .kind <<<"$status")
  case $kind in
    totp-rotate) mode=hostops-prod-totp ;;
    view-pass-rotate) mode=hostops-prod-view-pass ;;
    *) stop 'the request is not a key rotation' ;;
  esac
  [[ $kind == totp-rotate || $replacement == false ]] || stop 'a replacement witness applies to TOTP only'
  [[ $(jq -r .phase <<<"$status") != closed ]] || stop 'the request is closed'
  tag=$(jq -r .release.release_tag <<<"$status")
  operation_rotation_supported "$tag" || stop 'the release is below the rotation floor'
  digest=$(jq -er '.release.server_image | split("@")[1]' <<<"$status") || stop 'the request has no server digest'

  install -d -m 0700 "$root/.dev/host-operations"
  run=$(mktemp -d "$root/.dev/host-operations/run.XXXXXX")
  browser=''
  trap cleanup_rotation EXIT
  trap 'exit 129' HUP
  trap 'exit 130' INT TERM
  install -d -m 0700 "$run/spec" "$run/control" "$run/reply" "$run/evidence"
  rm -f -- "$input/request.json"
  jq -cn --arg id "$id" --arg kind "$kind" --arg digest "$digest" --arg slug "$slug" --argjson replacement "$replacement" \
    '{requestId:$id,action:$kind,digest:$digest,slugs:[$slug],replacementWitness:$replacement}
     + (if $kind=="view-pass-rotate" then {witnessSlug:$slug} else {} end)' >"$input/request.json"
  chmod 0600 "$input/request.json"

  # shellcheck source=scripts/lib/dev-https-browser-stage.sh
  source "$root/scripts/lib/dev-https-browser-stage.sh"
  stage_dev_https_browser_specs "$root/deploy/dev-https-browser" "$run/spec" || stop 'cannot stage the proof sources'
  iidfile=$run/image
  bash "$root/scripts/run-owned.sh" --timeout 600 -- \
    podman build --iidfile "$iidfile" "$root/deploy/dev-https-browser" >&2 || stop 'browser image build failed'
  image=$(<"$iidfile")
  [[ $image =~ ^sha256:[0-9a-f]{64}$ ]] || stop 'browser image build returned a malformed ID'

  bash "$root/scripts/run-owned.sh" --timeout 5400 -- "$root/deploy/dev-https-browser/run.sh" \
    "$image" "$input" "$run/spec" "$run/evidence" "$mode" "$run/control" "$run/reply" &
  browser=$!
  drive_browser
  finish_browser
  local rc=0
  wait "$browser" || rc=$?
  browser=''
  ((rc == 0)) || stop 'the browser proof did not pass'
}

usage() { echo invalid_request >&2; exit 2; }
(($# >= 1 && $# <= 3)) && [[ $1 =~ ^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$ ]] || usage
id=$1

if (($# > 1)); then
  [[ $2 =~ ^[a-z0-9]+(-[a-z0-9]+)*$ && ${#2} -ge 4 && ${#2} -le 30 ]] || usage
  slug=$2 replacement=false
  if (($# == 3)); then
    [[ $3 == --replacement-witness ]] || usage
    replacement=true
  fi
  # shellcheck source=scripts/lib/platform.sh
  source "$root/scripts/lib/platform.sh"
  require_modern_bash || exit 1
  require_gnu_tools stat date basenc || exit 1
  if [[ -z ${ABOUTME_HOSTOPS_PROOF_CAPPED:-} ]]; then
    lock=${ABOUTME_LOCAL_CHECK_LOCK_PATH:-$(local_check_lock_path "$root")}
    exec python3 "$root/scripts/lib/local-check.py" "$lock" 0 \
      env ABOUTME_HOSTOPS_PROOF_CAPPED=1 bash "$root/scripts/run-owned.sh" \
      --timeout 6600 -- bash "$root/scripts/host-operations-proof.sh" "$@"
  fi
  # shellcheck source=deploy/vn/host/operation-state.sh
  source "$root/deploy/vn/host/operation-state.sh"
  input=$root/.dev/host-operations/production-input
  id=$1
  rotation_proof
  exit 0
fi

status=$(bash "$root/deploy/vn/scripts/operations.sh" verify "$id")
stop_at=$((SECONDS+60))
while ((SECONDS<stop_at)); do
  status=$(bash "$root/deploy/vn/scripts/operations.sh" resume "$id" 2>/dev/null) || { sleep 1; continue; }
  [[ $(jq -r .challenge.nonce <<<"$status") != null ]] && break
  sleep 1
done
[[ $(jq -r .challenge.phase <<<"$status") == serving && $(jq -r .action.userId <<<"$status") != null ]] || { echo refused >&2; exit 1; }
nonce=$(jq -r .challenge.nonce <<<"$status")
work=$(mktemp -d)
chmod 0700 "$work"
trap 'rm -rf "$work"' EXIT
umask 077
stop_at=$((SECONDS+300))
result=pass
read_url() {
  local code
  ((SECONDS<stop_at)) || return 1
  code=$(curl --silent --show-error --max-time 10 --max-filesize 1048576 \
    --proto '=https' --tlsv1.2 --output "$work/body" --write-out '%{http_code}' "https://aboutme.vn$1" 2>/dev/null) || return 1
  [[ $code == "$2" ]]
}
read_url /readyz 200 || result=fail
read_url /healthz 200 || result=fail
slugs=$(jq -c '(.action.shownSlugs+(.action.returnedSlugs//[]))|unique' <<<"$status")
while IFS= read -r slug; do
  [[ $slug =~ ^[a-z0-9]+(-[a-z0-9]+)*$ ]] || { result=fail; break; }
  for path in "/$slug" "/api/v1/public/resumes/$slug" "/api/v1/public/resumes/$slug/photo" "/api/v1/public/resumes/$slug/pdf" "/$slug.md" "/api/v1/public/resumes/$slug/og.png" "/api/v1/live/$slug"; do
    read_url "$path" 404 || result=fail
  done
  for path in /sitemap.xml /llms.txt; do
    if read_url "$path" 200; then
      if ! python3 - "$path" "$slug" "$work/body" 2>/dev/null <<'PYTHON'
import pathlib, re, sys, xml.etree.ElementTree as ET
path, slug, body = sys.argv[1:]
text = pathlib.Path(body).read_text(encoding="utf-8")
if path == "/sitemap.xml":
    root = ET.fromstring(text)
    ns = "{http://www.sitemaps.org/schemas/sitemap/0.9}"
    if root.tag != ns + "urlset":
        sys.exit(1)
    urls = [loc.text for loc in root.findall(ns + "url/" + ns + "loc")]
    target = "https://aboutme.vn/" + slug
else:
    urls = re.findall(r"\[[^\]\n]*\]\(([^)\s]+)\)", text)
    target = "https://aboutme.vn/" + slug + ".md"
sys.exit(1 if target in urls else 0)
PYTHON
      then result=fail; fi
    else result=fail; fi
  done
done < <(jq -r '.[]' <<<"$slugs")
page=1
while ((SECONDS<stop_at)); do
  read_url "/api/v1/public/showcase?page=$page" 200 || { result=fail; break; }
  if ! jq -e --argjson slugs "$slugs" 'all(.items[]; .slug as $s | $slugs|index($s)|not)' "$work/body" >/dev/null 2>&1; then result=fail; break; fi
  pages=$(jq -er '.pageCount | select(type=="number" and .>=0 and .==floor)' "$work/body") || { result=fail; break; }
  ((page<pages)) || break
  ((page+=1))
done
((SECONDS<stop_at)) || result=fail
forward_proof serving "$nonce" "$result"
