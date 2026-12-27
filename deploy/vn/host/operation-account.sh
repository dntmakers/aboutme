#!/usr/bin/env bash
set -euo pipefail

declare -g lib id operations_dir
operation_secrets=() operation_timeout=150 operation_limit=4096 operation_result=''
operation_review_dir=/run/aboutme-operations

account_secret_id() {
  local metadata
  metadata=$(podman secret inspect --format '{{.ID}}' db-app-password 2>/dev/null) || return 1
  [[ $metadata =~ ^[A-Za-z0-9_-]{1,128}$ ]] || return 1
  printf '%s\n' "$metadata"
}

account_live() {
  local live tag component pin image running expected digests minimum flags platform metadata
  live=$("$lib/deploy-host.sh" - - release-json 2>/dev/null) || return 1
  tag=$(jq -r .release_tag <<<"$live")
  operation_release_supported "$tag" || return 1
  for component in server web caddy; do
    systemctl is-active --quiet "aboutme-$component" || return 1
    expected=$(jq -r --arg c "$component" '.[$c+"_image"]' <<<"$live")
    read -r running pin image < <(podman container inspect --format '{{.State.Running}} {{.ImageName}} {{.Image}}' "aboutme-$component" 2>/dev/null)
    [[ $running == true && $pin == "$expected" && $image =~ ^[0-9a-f]{64}$ ]] || return 1
    digests=$(podman image inspect --format '{{range .RepoDigests}}{{println .}}{{end}}' "$image" 2>/dev/null) || return 1
    grep -qxF "$expected" <<<"$digests" || return 1
    platform=$(podman image inspect --format '{{.Os}}/{{.Architecture}}' "$image" 2>/dev/null) || return 1
    [[ $platform == linux/amd64 ]] || return 1
    metadata=$(podman container inspect --format '{{range .Config.Env}}{{if ge (len .) 19}}{{if eq (slice . 0 19) "DEPLOY_RELEASE_TAG="}}{{println .}}{{end}}{{end}}{{if ge (len .) 22}}{{if eq (slice . 0 22) "DEPLOY_RELEASE_NUMBER="}}{{println .}}{{end}}{{end}}{{end}}' "aboutme-$component" 2>/dev/null) || return 1
    [[ $(grep -cxF "DEPLOY_RELEASE_TAG=$tag" <<<"$metadata") == 1 && $(grep -cxF "DEPLOY_RELEASE_NUMBER=$(jq -r .release_number <<<"$live")" <<<"$metadata") == 1 && $(wc -l <<<"$metadata") == 2 ]] || return 1
  done
  minimum=$("$lib/fence.sh" read 2>/dev/null | jq -er .minimum_release) || return 1
  flags=$(sha256sum /etc/aboutme/flags.env | cut -d' ' -f1) || return 1
  if grep -qx 'PASSKEY_ENROLLMENT_ENABLED=true' /etc/aboutme/flags.env; then ((minimum >= 4002)) || return 1; fi
  if grep -qx 'TOTP_ENROLLMENT_ENABLED=true' /etc/aboutme/flags.env; then ((minimum >= 4007)) || return 1; fi
  if grep -qx 'SIGN_IN_TO_VIEW_ENABLED=true' /etc/aboutme/flags.env; then ((minimum >= 6026)) || return 1; fi
  if grep -qx 'CHANGE_REVIEW_ENABLED=true' /etc/aboutme/flags.env; then ((minimum >= 10007)) || return 1; fi
  db_secret_id=$(account_secret_id) || return 1
  if [[ -n ${state:-} ]]; then
    [[ $(jq -cS .release <<<"$state") == $(jq -cS . <<<"$live") &&
      $(jq -r .flagsHash <<<"$state") == "$flags" &&
      $(jq -r .dbSecretId <<<"$state") == "$db_secret_id" ]] || return 1
  fi
  # shellcheck disable=SC2034
  live_release=$live flags_hash=$flags
}

account_backend_stopped() {
  local app=$1 count
  count=$(timeout 30 runuser -u postgres -- psql -XAt -v ON_ERROR_STOP=1 \
    --dbname aboutme --set=app="$app" <<'SQL'
SELECT count(*) FROM pg_stat_activity WHERE application_name = :'app';
SQL
  ) || return 1
  [[ $count == 0 ]]
}
account_attempts_stopped() {
  local attempt name app exists running
  while IFS= read -r attempt; do
    name=$(jq -r .container <<<"$attempt") app=$(jq -r .applicationName <<<"$attempt")
    exists=0
    podman container exists "$name" >/dev/null 2>&1 || exists=$?
    case $exists in
      0)
        running=$(podman container inspect --format '{{.State.Running}}' "$name" 2>/dev/null) || return 1
        [[ $running == false ]] || return 1
        podman rm "$name" >/dev/null 2>&1 || return 1
        ;;
      1) ;;
      *) return 1 ;;
    esac
    account_backend_stopped "$app" || return 1
  done < <(jq -c '.attempts[]' <<<"$state")
  operation_change '.attempts |= map(.stopped=true) | .closureQuiescent=true'
}

account_container() {
  local intent=$1 number name app image tag release_number result rc=0 status
  shift
  account_live || return 1
  account_attempts_stopped || return 1
  number=$(jq '.attemptCount + 1' <<<"$state")
  ((number <= 999999)) || return 1
  name="aboutme-operation-$id-$number" app="hostop:$id:$number"
  image=$(jq -r .release.server_image <<<"$state")
  tag=$(jq -r .release.release_tag <<<"$state")
  release_number=$(jq -r .release.release_number <<<"$state")
  "$lib/fence.sh" checkpoint "$id" "$tag" >/dev/null 2>&1 || return 1
  operation_change --arg i "$intent" --argjson n "$number" --arg c "$name" --arg a "$app" --arg t "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
    '.intent=$i | .attemptCount=$n | .closureQuiescent=false | .attempts += [{number:$n,container:$c,applicationName:$a,startedAt:$t,stopped:false}]' || return 1
  result=${operation_result:-$operations_dir/$id/output}
  [[ ! -L $result ]] || return 1
  rm -f "$result"
  (umask 077; : >"$result")
  podman create --no-healthcheck --name "$name" --network none --entrypoint /usr/local/bin/server \
    --memory 256m --memory-swap 256m --log-driver none --ulimit core=0:0 \
    --cap-drop ALL --security-opt no-new-privileges --read-only --restart no \
    --volume /run/postgresql:/run/postgresql --tmpfs /tmp:rw,noexec,nosuid,nodev,size=16m \
    --env DATABASE_URL="postgres://aboutme_app@/aboutme?host=/run/postgresql&application_name=$app" \
    --env DEPLOY_RELEASE_TAG="$tag" --env DEPLOY_RELEASE_NUMBER="$release_number" \
    --secret db-app-password,type=env,target=PGPASSWORD "${operation_secrets[@]}" "$image" "$@" >/dev/null 2>&1 || rc=125
  if ((rc == 0)); then
    "$lib/fence.sh" checkpoint "$id" "$tag" >/dev/null 2>&1 || return 1
    timeout "$operation_timeout" podman start --attach "$name" 2>/dev/null | head -c "$operation_limit" >"$result" || {
      status=("${PIPESTATUS[@]}") rc=${status[0]}
      ((rc != 0)) || rc=125
    }
  fi
  command_rc=$rc command_output=$result
  account_attempts_stopped || return 1
}

account_by_review() { jq -e '.action|has("reviewId")' <<<"$state" >/dev/null; }
account_reference() { jq -r '.action|if has("reviewId") then .reviewId else .reportedSlug end' <<<"$state"; }
account_confirmation_target() { jq -r '.action|if has("reviewId") then "review:\(.reviewId)" else "\(.reportedSlug)" end' <<<"$state"; }
account_review_file() { printf '%s/%s.review\n' "$operation_review_dir" "$id"; }
account_review_read() {
  local file
  file=$(account_review_file)
  [[ -f $file && ! -L $file ]] && operation_review_lines_valid "$file" "$(account_reference)" || return 0
  cat "$file"
}
account_review_open() {
  [[ ! -L $operation_review_dir ]] && install -d -m 0700 "$operation_review_dir" && (umask 077; : >"$(account_review_file)")
}
account_review_clear() { rm -f "$operation_review_dir/$id.review" "$operation_review_dir/$id.output"; }
account_output_clear() { rm -f "$operation_review_dir/$id.output" "/run/aboutme/operation-$id" "$operations_dir/$id/output"; }

account_parse_write() {
  local rc=$1 file=$2 user=$3 target=$4 form=${5:-slug} line slugs outcome=unknown returned=null mismatch
  mismatch="mismatch: $target is not owned by $user; nothing deleted"
  [[ $form != review ]] || mismatch="mismatch: $target was not written by $user; nothing deleted"
  if [[ $(wc -c <"$file") -le 1024 && $(wc -l <"$file") == 2 && $(tail -n 1 "$file") == 'account-delete: end' ]]; then
    line=$(head -n 1 "$file")
    if [[ $rc == 0 && $line == "deleted user=$user slugs="* ]]; then
      slugs=${line#"deleted user=$user slugs="}
      returned=$(jq -cn --arg s "$slugs" '$s | split(",")')
      if account_slugs_valid "$returned"; then outcome=committed; else returned=null; fi
    elif [[ $rc == 4 && $line == "not found: $target" ]]; then
      outcome=not_found returned='[]'
    elif [[ $rc == 5 && $line == "$mismatch" ]]; then
      outcome=mismatch returned='[]'
    fi
  fi
  jq -cn --arg o "$outcome" --argjson r "$returned" '{writeOutcome:$o,returnedSlugs:$r}'
}
account_slugs_valid() {
  jq -e 'type=="array" and length<=3 and .==sort and .==unique and all(.[]; type=="string" and length>=4 and length<=30 and test("^[a-z0-9]+(-[a-z0-9]+)*$"))' <<<"$1" >/dev/null
}
account_parse_snapshot() {
  python3 - "$1" 3<<<"$2" <<'PYTHON'
import json, os, sys
try:
    def pairs(items):
        result={}
        for key,value in items:
            if key in result: raise ValueError('duplicate')
            result[key]=value
        return result
    with os.fdopen(3,'rb') as stream: raw=stream.read(1025)
    if len(raw)>1024 or b'\n' in raw.rstrip(b'\n'): raise ValueError('size or lines')
    value=json.loads(raw,object_pairs_hook=pairs)
    key='state' if sys.argv[1]=='status' else 'pending'
    if set(value)!={key,'success'} or value['success'] is not True: raise ValueError('fields')
    answer=value[key]
    if key=='state':
        if answer not in ('present','absent'): raise ValueError('state')
    elif type(answer)!=int or answer<0: raise ValueError('count')
    print(answer)
except (ValueError,TypeError,KeyError,OSError,OverflowError,RecursionError):
    sys.exit(1)
PYTHON
}
account_parse_status() { account_parse_snapshot status "$1"; }
account_parse_queue() { account_parse_snapshot queue "$1"; }

account_plan() {
  local user=$1 slugs=$2
  slugs=$(jq -cn --arg s "$slugs" '$s|split(",")')
  account_slugs_valid "$slugs" || return 1
  [[ $(date -u +%s) -lt $(date -u -d "$(jq -r .planningDeadline <<<"$state")" +%s) ]] || return 1
  operation_change --arg u "$user" --argjson s "$slugs" --arg t "$(account_confirmation_target)" \
    '.action.userId=$u | .action.shownSlugs=$s | .phase="planned" | .pendingVerb="none" | .intent="none" |
     .confirmation=("delete-account:"+.requestId+":"+$u+":"+$t)'
}
account_show_review() {
  local review user slugs lines file operation_limit=65536 operation_result
  review=$(account_reference)
  [[ -d $operation_review_dir && ! -L $operation_review_dir ]] || return 1
  operation_result=$operation_review_dir/$id.output
  account_container show account-delete show-review "$review" || return 1
  [[ $command_rc == 0 && $(wc -c <"$command_output") -le 65536 ]] || return 1
  lines=$(wc -l <"$command_output")
  ((lines >= 3 && lines <= 24)) && [[ $(tail -n 1 "$command_output") == 'account-delete: end' ]] || return 1
  [[ $(head -n 1 "$command_output") =~ ^account\ user=([0-9a-f-]{36})\ slugs=([a-z0-9,-]*)$ ]] || return 1
  user=${BASH_REMATCH[1]} slugs=${BASH_REMATCH[2]}
  file=$(account_review_file)
  [[ -f $file && ! -L $file ]] || return 1
  head -n "$((lines - 1))" "$command_output" | tail -n +2 | dd of="$file" conv=nocreat status=none 2>/dev/null || return 1
  if ! operation_review_lines_valid "$file" "$review" || ! account_plan "$user" "$slugs"; then
    rm -f "$file"
    return 1
  fi
}
account_show() {
  local user slugs line
  if account_by_review; then account_show_review; return; fi
  account_container show account-delete show "$(jq -r .action.reportedSlug <<<"$state")" || return 1
  [[ $command_rc == 0 && $(wc -c <"$command_output") -le 1024 && $(wc -l <"$command_output") == 2 && $(tail -n 1 "$command_output") == 'account-delete: end' ]] || return 1
  line=$(head -n 1 "$command_output")
  [[ $line =~ ^account\ user=([0-9a-f-]{36})\ slugs=(.*)$ ]] || return 1
  user=${BASH_REMATCH[1]} slugs=${BASH_REMATCH[2]}
  account_plan "$user" "$slugs"
}
account_delete() {
  local parsed user target verb=confirm form=slug
  user=$(jq -r .action.userId <<<"$state") target=$(account_reference)
  if account_by_review; then verb=confirm-review form=review; fi
  account_container delete account-delete "$verb" "$target" "$user" || return 1
  parsed=$(account_parse_write "$command_rc" "$command_output" "$user" "$target" "$form")
  operation_change --argjson r "$parsed" '.action += $r | .outcome=(if $r.writeOutcome=="unknown" then "unknown" else "pending" end)'
}
account_reconcile() {
  local user presence
  [[ $(jq -r .action.writeOutcome <<<"$state") != evidence_expired ]] || return 1
  user=$(jq -r .action.userId <<<"$state")
  account_container status account-delete status "$user" || return 1
  [[ $command_rc == 0 && $(wc -c <"$command_output") -le 1024 ]] || return 1
  presence=$(account_parse_status "$(<"$command_output")") || return 1
  if [[ $presence == absent ]]; then
    operation_change '.action.writeOutcome="absent_after_unknown" | .outcome="absent_after_unknown"'
  else
    operation_change '.action.writeOutcome="present" | .outcome="refused"'
  fi
}
account_cleanup() {
  local pending slug
  [[ $(jq -r .action.writeOutcome <<<"$state") =~ ^(committed|absent_after_unknown)$ ]] || return 0
  while IFS= read -r slug; do
    account_container show-verify account-delete show "$slug" || return 1
    if [[ $command_rc != 4 || $(wc -c <"$command_output") -gt 1024 || $(wc -l <"$command_output") != 2 || $(head -n1 "$command_output") != "not found: $slug" || $(tail -n1 "$command_output") != 'account-delete: end' ]]; then
      operation_change '.action.publicVerification="failed"'
      return 1
    fi
  done < <(jq -r '(.action.shownSlugs+(.action.returnedSlugs//[]))|unique|.[]' <<<"$state")
  account_container status account-delete status "$(jq -r .action.userId <<<"$state")" || return 1
  [[ $command_rc == 0 && $(account_parse_status "$(<"$command_output")") == absent ]] || return 1
  account_container queue media-deletion-status || return 1
  [[ $command_rc == 0 ]] || return 1
  pending=$(account_parse_queue "$(<"$command_output")") || return 1
  operation_change --argjson pending "$pending" 'if $pending==0 then .action.physicalCleanup="complete" else . end'
}
