#!/usr/bin/env bash
set -euo pipefail
umask 077
here=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
suite=$(basename "$0" .sh)
fail() { echo "$suite: $1" >&2; exit 1; }
work=$(mktemp -d)
base_path=$PATH
trap 'rm -rf "$work"' EXIT
uid=$(id -u)
recipient=age1$(printf 'q%.0s' {1..58})

release_doc() {
  jq -cn --arg tag "$1" --argjson number "$2" --arg fill "$3" '{release_tag:$tag,release_number:$number,maintenance_tag:$tag,maintenance_number:$number,
    server_image:("ghcr.io/dannyota/aboutme-server@sha256:"+($fill*64)),web_image:("ghcr.io/dannyota/aboutme-web@sha256:"+($fill*64)),
    caddy_image:("ghcr.io/dannyota/aboutme-caddy@sha256:"+($fill*64)),maintenance_image:("ghcr.io/dannyota/aboutme-caddy@sha256:"+($fill*64))}'
}

fixture_scripts() {
  local source=$1 target=$2 name
  mkdir -p "$target"
  for name in "$source"/operation-*.sh; do
    # shellcheck disable=SC2016
    sed -e 's|/usr/local/lib/aboutme|$FIXTURE/lib|g' -e 's|/etc/systemd/system|$FIXTURE/systemd|g' -e 's|/etc/aboutme|$FIXTURE/etc|g' \
      -e 's|/srv/data/host-operations|$FIXTURE/records|g' -e 's|/var/lib/aboutme/release.json|$FIXTURE/release.json|g' \
      -e 's|/run/aboutme/|$FIXTURE/run/|g' -e 's|/proc/sys/kernel/random/boot_id|$FIXTURE/boot|g' \
      -e "s|python3 -c 'import time; print(int(time.monotonic()))'|cat \"\$FIXTURE/monotonic\"|" \
      -e "s/st_uid != 0/st_uid != $uid/g" -e "s/EUID == 0/EUID == $uid/g" -e "s/== 0:\([0-9]\)/== $uid:\1/g" -e "s/== 0 &&/== $uid \&\&/g" \
      -e 's/^operation_state() {/operation_state_real() {/' -e 's/^operation_initialize() {/operation_initialize_real() {/' \
      -e 's/^rotation_custody() {/rotation_custody_real() {/' "$name" >"$target/${name##*/}"
  done
  cat >>"$target/operation-state.sh" <<'STUB'
operation_initialize() { operations_dir=$FIXTURE/records; }
operation_state() {
  operation_state_real "$@" || return
  case $1 in new | save | marker-write | marker-clear) boundary "$1" ;; esac
}
STUB
  cat >>"$target/operation-keys.sh" <<'STUB'
rotation_custody() {
  rotation_custody_real "$@" || return
  case $1 in archive | stage | install | discard) boundary "custody-$1" ;; esac
}
STUB
  chmod 0755 "$target"/*.sh
}

fixture_bin() {
  local bin=$1 name
  mkdir -p "$bin"
  cat >"$bin/boundary" <<'STUB'
#!/usr/bin/env bash
[[ -n ${FIXTURE_UNIT:-} && -e $FIXTURE/crash ]] || exit 0
printf '%s\n' "$1" >>"$FIXTURE/boundaries"
(($(wc -l <"$FIXTURE/boundaries") != $(<"$FIXTURE/crash"))) || kill -9 0
STUB
  cat >"$bin/mv" <<'STUB'
#!/usr/bin/env bash
PATH=$BASE_PATH mv "$@" || exit
case ${!#} in */flags.env) boundary flags ;; */export-*.age) boundary export ;; "$FIXTURE"/lib/* | "$FIXTURE"/systemd/*) boundary installed ;; esac
STUB
  cat >"$bin/age" <<'STUB'
#!/usr/bin/env bash
printf 'age %s\n' "$*" >>"$FIXTURE/argv"
[[ $1 == -r && $# == 2 && ! -e $FIXTURE/age-broken ]] || exit 1
base64
STUB
  cat >"$bin/runuser" <<'STUB'
#!/usr/bin/env bash
cat >/dev/null
cat "$FIXTURE/backends"
STUB
  cat >"$bin/systemctl" <<'STUB'
#!/usr/bin/env bash
printf 'systemctl %s\n' "$*" >>"$FIXTURE/argv"
unit=${!#} unit=${unit%.service}
case $1 in
  is-active) [[ -e $FIXTURE/units/$unit ]] ;;
  show)
    [[ " $* " == *' --all '* ]] || exit 1
    if [[ -e $FIXTURE/units/$unit ]]; then echo ActiveState=active; else echo ActiveState=inactive; fi
    echo Job=
    ;;
  start)
    [[ $unit == aboutme-operation@* ]] || exit 1
    touch "$FIXTURE/units/$unit"
    python3 -c 'import subprocess,sys; d=subprocess.DEVNULL; subprocess.Popen(sys.argv[1:],close_fds=True,start_new_session=True,stdin=d,stdout=d,stderr=d)' unit-run "$unit"
    ;;
  stop | reset-failed | daemon-reload) ;;
  *) exit 1 ;;
esac
STUB
  cat >"$bin/unit-run" <<'STUB'
#!/usr/bin/env bash
FIXTURE_UNIT=1 setsid --wait bash "$FIXTURE/lib/operation-run.sh" run "${1#*@}" 2>>"$FIXTURE/unit-errors"
printf '%s\n' "$?" >"$FIXTURE/unit-rc"
rm -f "$FIXTURE/units/$1"
STUB
  cat >"$bin/podman" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
printf 'podman %s\n' "$*" >>"$FIXTURE/argv"
secrets=$FIXTURE/podman containers=$FIXTURE/containers
case "$1 ${2:-}" in
  'secret inspect') cat "$secrets/$5.id" 2>/dev/null ;;
  'secret exists') [[ -e $secrets/$3.id ]] ;;
  'secret rm')
    [[ -e $secrets/$3.id ]] || exit 1
    rm "$secrets/$3" "$secrets/$3.id"
    boundary secret-rm
    ;;
  'secret create')
    [[ ! -e $secrets/$3.id ]] || exit 1
    PATH=$BASE_PATH cp "$4" "$secrets/$3"
    count=$(($(<"$FIXTURE/secret-count") + 1))
    printf '%s\n' "$count" >"$FIXTURE/secret-count"
    printf 'secret%s\n' "$count" >"$secrets/$3.id"
    boundary secret-create
    ;;
  'container exists')
    [[ -e $FIXTURE/units/$3 || -e $containers/$3 ]] || exit 1
    ;;
  'container inspect')
    if [[ $5 == aboutme-operation-* ]]; then echo false; exit; fi
    live=$FIXTURE/units/$5
    case $4 in
      *ImageName*) printf 'true %s %064d\n' "$(jq -r --arg c "${5#aboutme-}" '.[$c+"_image"]' "$live")" 0 ;;
      *) jq -r '"DEPLOY_RELEASE_TAG=\(.release_tag)\nDEPLOY_RELEASE_NUMBER=\(.release_number)"' "$live" ;;
    esac
    ;;
  'image inspect')
    case $4 in *RepoDigests*) jq -r '.server_image, .web_image, .caddy_image' "$FIXTURE/units/aboutme-server" ;; *) echo linux/amd64 ;; esac
    ;;
  create*)
    : >"$containers/.next"
    while (($#)); do
      case $1 in
        --name) name=$2 ;;
        --secret) printf '%s\n' "$2" >>"$containers/.next" ;;
        ghcr.io/*) shift; printf 'command=%s\n' "$*" >>"$containers/.next"; break ;;
      esac
      shift
    done
    PATH=$BASE_PATH mv "$containers/.next" "$containers/$name"
    ;;
  start*)
    spec=$containers/$3
    command=$(sed -n 's/^command=//p' "$spec")
    printf '%s\n' "$command" >>"$FIXTURE/commands"
    read -r credentials enrollments <"$FIXTURE/off-active"
    case $command in
      totp-key-status)
        [[ ! -e $FIXTURE/status-broken ]] || exit 1
        python3 - "$spec" "$secrets" "$credentials" "$enrollments" <<'PY'
import base64, hashlib, json, sys
spec, secrets, credentials, enrollments = sys.argv[1:]
ids = {}
for line in open(spec):
    if ',target=TOTP_' in line:
        name, _, target = line.strip().split(',')
        text = open(secrets+'/'+name).read().strip()
        raw = hashlib.sha256(b'aboutme.totp.key-id.v1\0'+base64.urlsafe_b64decode(text+'=')).digest()[:16]
        ids[target.split('=')[1]] = 'tk1_'+base64.urlsafe_b64encode(raw).decode().rstrip('=')
print(json.dumps({'success':True,'activeKeyId':ids['TOTP_ACTIVE_KEY'],'previousKeyId':ids.get('TOTP_PREVIOUS_KEY'),
                  'credentialsOffActive':int(credentials),'enrollmentsOffActive':int(enrollments)},separators=(',',':')))
PY
        ;;
      totp-key-reencrypt)
        [[ $(grep -c ',target=TOTP_' "$spec") == 2 ]] || exit 1
        if [[ -e $FIXTURE/reencrypt-output ]]; then
          cat "$FIXTURE/reencrypt-output"
          exit "$(<"$FIXTURE/reencrypt-rc")"
        fi
        PATH=$BASE_PATH cp "$FIXTURE/off-active-after" "$FIXTURE/off-active"
        jq -cn '{job:"totp-key-reencrypt",success:true,result:{CredentialsReencrypted:1,EnrollmentsReencrypted:0,EnrollmentsExpiredDeleted:0,
          CredentialsOffActiveKey:0,EnrollmentsOffActiveKey:0,Batches:1,DurationMilliseconds:1,DecryptFailures:null,LimitReached:false}}'
        ;;
      *) exit 1 ;;
    esac
    ;;
  rm*) rm -f "$containers/$2" ;;
  *) exit 1 ;;
esac
STUB
  chmod +x "$bin"/*
}

fixture_host_tools() {
  local lib=$1
  cat >"$lib/fence.sh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
file=$FIXTURE/fence.json
store() { cat >"$file.tmp"; PATH=$BASE_PATH mv -f "$file.tmp" "$file"; boundary "fence"; }
owner() { jq -r '.operation_id // ""' "$file"; }
marker() { [[ -e $FIXTURE/records/key-change.json || -L $FIXTURE/records/key-change.json ]]; }
case $1 in
  read) cat "$file" ;;
  lock-for)
    if [[ -n $(owner) ]]; then
      jq -e --arg k "$2" --arg t "$3" --arg i "$4" '.operation_id==$i and .operation_kind==$k and .operation_tag==$t' "$file" >/dev/null
      exit
    fi
    printf 'fence-lock\n' >>"$FIXTURE/order"
    jq -c --arg k "$2" --arg t "$3" --arg i "$4" '.operation_id=$i | .operation_kind=$k | .operation_tag=$t' "$file" | store
    ;;
  checkpoint) jq -e --arg i "$2" --arg t "$3" '.operation_id==$i and .operation_tag==$t' "$file" >/dev/null ;;
  rebind-for)
    marker && jq -e --arg k "$2" --arg t "$3" --arg i "$5" '.operation_id==$i and .operation_kind==$k and .operation_tag==$t' "$file" >/dev/null
    jq -c --arg t "$4" '.operation_tag=$t' "$file" | store
    ;;
  release)
    ! marker && [[ $(owner) == "$2" ]]
    jq -c '{minimum_release}' "$file" | store
    ;;
  check) ! marker ;;
  *) exit 1 ;;
esac
STUB
  cat >"$lib/deploy-safety.sh" <<'STUB'
#!/usr/bin/env bash
aboutme_stop_jobs() {
  if [[ -e $FIXTURE/workload-held ]]; then printf 'nested-drain\n' >>"$FIXTURE/order"; else printf 'drain\n' >>"$FIXTURE/order"; fi
  rm -f "$FIXTURE/units/timers"; boundary drain
}
aboutme_assert_jobs_stopped() { [[ ! -e $FIXTURE/units/timers ]]; }
aboutme_edge_start() { touch "$FIXTURE/units/$1"; boundary edge-start; }
aboutme_edge_transition() { "$@"; }
aboutme_stop_edge() { rm -f "${@/#/$FIXTURE/units/}"; boundary edge-stop; }
STUB
  cat >"$lib/workload-lock.sh" <<'STUB'
#!/usr/bin/env bash
shift
[[ ! -e $FIXTURE/workload-held ]] || printf 'nested-workload\n' >>"$FIXTURE/order"
printf 'workload\n' >>"$FIXTURE/order"
touch "$FIXTURE/workload-held"
rc=0
"$@" || rc=$?
rm -f "$FIXTURE/workload-held"
exit "$rc"
STUB
  {
    cat <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
lib=$FIXTURE/lib fence=$lib/fence.sh templates=$FIXTURE/quadlet units=$FIXTURE/quadlets state=$FIXTURE/state
release_json=$FIXTURE/release.json operations_dir=$FIXTURE/records secrets_block='' flags='{}'
source "$lib/deploy-safety.sh"
die() { printf '%s\n' "$*" >>"$FIXTURE/host-errors"; exit 1; }
say() { :; }
checkpoint() { "$fence" checkpoint "$op" "$tag"; }
active() { systemctl is-active --quiet "$1"; }
cimd_rollback_check() { ! active aboutme-server || die 'server active'; }
flags_check() { :; }
flag() { echo false; }
step_app_up() {
  "$fence" check 0 aboutme-server || die 'marker blocks start'
  [[ $(jq -r .server_image "$release_json") != "$(cat "$FIXTURE/broken-image" 2>/dev/null)" ]] || die 'image does not start'
  for unit in aboutme-web aboutme-server aboutme-caddy; do cat "$release_json" >"$FIXTURE/units/$unit"; done
  boundary app-up
}
STUB
    sed -n "/^release_shape='/,/end'\$/p; /^flags_json() {/,/^}/p; /^server_secrets() {/,/^}/p; /^render_unit() {/,/^}/p; /^write_release_json() {/,/^}/p; /^write_web_env() {/,/^}/p" \
      "$here/scripts/deploy-host.sh" | sed "s|/etc/aboutme|\$FIXTURE/etc|g"
    cat <<'STUB'
source "$lib/operation-reload.sh"
op=$1 tag=$2 step=$3
case $step in
  release-json) cat "$release_json" ;;
  app-up) step_app_up ;;
  reload-live) step_reload_live ;;
  maintenance-down) rm -f "$FIXTURE/units/aboutme-maintenance"; boundary maintenance-down ;;
  timers-start) touch "$FIXTURE/units/timers"; boundary timers-start ;;
  *) exit 1 ;;
esac
STUB
  } >"$lib/deploy-host.sh"
  chmod 0755 "$lib"/*.sh
}

random_key() { head -c 32 /dev/urandom | basenc --base64url | tr -d '=\n'; }

fixture_new() {
  export FIXTURE=$work/$1 BASE_PATH=$base_path
  export PATH=$FIXTURE/bin:$base_path
  local name count=0
  mkdir -p "$FIXTURE"/{etc/secrets,records,podman,units,containers,run,state,quadlets,systemd}
  fixture_scripts "$here/host" "$FIXTURE/lib"
  fixture_host_tools "$FIXTURE/lib"
  fixture_bin "$FIXTURE/bin"
  cp -R "$here/host/quadlet" "$FIXTURE/quadlet"
  release_doc v0.10.6 10006 a >"$FIXTURE/release.json"
  printf '{"minimum_release":9008}\n' >"$FIXTURE/fence.json"
  printf 'TOTP_ENROLLMENT_ENABLED=true\nTOTP_ACTIVE_KEY_SLOT=a\nTOTP_PREVIOUS_KEY_SLOT=\nSIGN_IN_TO_VIEW_ENABLED=true\n' >"$FIXTURE/etc/flags.env"
  printf '{"ageRecipient":"%s"}\n' "$recipient" >"$FIXTURE/etc/operations.json"
  chmod 0600 "$FIXTURE/etc/operations.json"
  printf '018f5b6a-9a3e-7c21-8b1e-000000000001\n' >"$FIXTURE/boot"
  echo 1000 >"$FIXTURE/monotonic"
  echo '0 0' | tee "$FIXTURE/off-active" >"$FIXTURE/off-active-after"
  echo 0 >"$FIXTURE/backends"
  for name in totp-key-a totp-key-b view-pass-key db-app-password; do
    random_key >"$FIXTURE/etc/secrets/$name"
    chmod 0400 "$FIXTURE/etc/secrets/$name"
    count=$((count + 1))
    cp "$FIXTURE/etc/secrets/$name" "$FIXTURE/podman/$name"
    printf 'secret%s\n' "$count" >"$FIXTURE/podman/$name.id"
  done
  echo "$count" >"$FIXTURE/secret-count"
  for name in aboutme-web aboutme-server aboutme-caddy; do cat "$FIXTURE/release.json" >"$FIXTURE/units/$name"; done
  touch "$FIXTURE/units/timers"
  : >"$FIXTURE/argv"
  : >"$FIXTURE/order"
  : >"$FIXTURE/commands"
}

fixture_copy() {
  rm -rf "${work:?}/$1"
  cp -a "$FIXTURE" "$work/$1"
  export FIXTURE=$work/$1
  export PATH=$FIXTURE/bin:$base_path
}

wait_unit() {
  local stop_at=$((SECONDS + 120))
  while [[ -e $FIXTURE/units/aboutme-operation@$id ]]; do
    ((SECONDS < stop_at)) || fail 'the operation unit did not stop'
    sleep 0.05
  done
  rm -f "$FIXTURE/workload-held"
}
ask() { bash "$FIXTURE/lib/operation-run.sh" request <<<"$1" 2>"$FIXTURE/error"; }
request() {
  local reply
  reply=$(ask "$(jq -cn --arg verb "$1" --arg id "$id" '{verb:$verb,requestId:$id}')") || return
  printf '%s\n' "$reply" >"$FIXTURE/reply"
  wait_unit
}
confirm() { ask "$(jq -cn --arg verb "$1" --arg id "$id" --arg text "$2" '{verb:$verb,requestId:$id,confirmation:$text}')" >"$FIXTURE/reply" || return; wait_unit; }
saved() { jq -r "$1" "$FIXTURE/records/$id/state.json"; }
edit_saved() { jq -c "$1" "$FIXTURE/records/$id/state.json" >"$FIXTURE/edited" && cat "$FIXTURE/edited" >"$FIXTURE/records/$id/state.json"; }
prove() {
  jq -cn --arg id "$id" --arg phase "$(saved .challenge.phase)" --arg nonce "$(saved .challenge.nonce)" --arg result "$1" \
    '{verb:"proof",requestId:$id,phase:$phase,nonce:$nonce,result:$result}' >"$FIXTURE/proof"
  ask "$(<"$FIXTURE/proof")" >"$FIXTURE/reply"
}
export_copy() { bash "$FIXTURE/lib/operation-run.sh" export "$id" 2>/dev/null; }
receipt() { ask "$(jq -cn --arg id "$id" --arg sha "$1" '{verb:"recovery-copy",requestId:$id,sha256:$sha}')" >"$FIXTURE/reply"; }
plan() {
  local reply
  reply=$(ask "$(jq -cn --arg kind "$1" '{verb:"plan",kind:$kind}')") || return
  id=$(jq -r .requestId <<<"$reply")
}
take_copy() {
  local digest
  [[ $(saved .recoveryCopy.received) == false ]] || return 0
  digest=$(export_copy | sha256sum | cut -d' ' -f1)
  receipt "$digest" || fail 'recovery copy receipt refused'
}
advance() {
  local target=$1 turn verb
  for turn in {1..40}; do
    [[ $(saved .phase) != closed ]] || { [[ $target == closed ]] && return; fail "closed before $target"; }
    [[ $(saved .rotation.step) != "$target" ]] || return 0
    take_copy
    if [[ $(saved .challenge) != null && $(saved .proofReceipt) == null ]]; then prove pass || fail 'proof refused'; fi
    verb=resume
    if [[ $(saved .rotation.step) == waiting && $(saved .rotation.proofs.serving) == true ]]; then
      echo "$(($(<"$FIXTURE/monotonic") + 600))" >"$FIXTURE/monotonic"
      [[ $(saved .rotation.zeroSecond) != true ]] || verb=retire
    fi
    request "$verb" || fail "$verb refused at $(saved .rotation.step): $(tail -n3 "$FIXTURE/unit-errors" "$FIXTURE/host-errors" 2>/dev/null)"
  done
  fail "did not reach $target from $(saved .rotation.step) (turn $turn)"
}
ready_proof() { request resume && [[ $(saved .challenge.phase) == "$1" ]] && prove pass || fail "no $1 proof"; }

derived_id() {
  # shellcheck source=/dev/null
  (source "$FIXTURE/lib/operation-state.sh"; source "$FIXTURE/lib/operation-keys.sh"; rotation_custody_real id "$1")
}
fence_owner() { jq -r '.operation_id // "none"' "$FIXTURE/fence.json"; }

# shellcheck disable=SC2329
resume_unit() { request resume; }

crash_each() {
  local label=$1 action=$2 check=$3 origin=$FIXTURE origin_id=$id at=0 jobs=0 finished
  while ((at < 80)); do
    at=$((at + 1))
    (
      id=$origin_id
      fixture_copy "$label-$at"
      echo "$at" >"$FIXTURE/crash"
      : >"$FIXTURE/boundaries"
      "$action" || fail "$label dispatch refused at boundary $at"
      if (($(wc -l <"$FIXTURE/boundaries") < at)); then touch "$origin/$label-done"; fi
      rm -f "$FIXTURE/crash" "$FIXTURE/workload-held"
      "$check" || fail "$label crash after boundary $at ($(tail -n1 "$FIXTURE/boundaries"))"
      rm -rf "$FIXTURE"
    ) &
    jobs=$((jobs + 1))
    if ((jobs == 4)); then
      finished=0
      while ((jobs > 0)); do
        wait -n || fail "$label recovery failed"
        jobs=$((jobs - 1))
      done
      [[ ! -e $origin/$label-done ]] || finished=1
      ((finished == 0)) || break
    fi
  done
  [[ -e $origin/$label-done ]] || fail "$label has more crash boundaries than the loop covers"
  rm -f "$origin/$label-done"
  export FIXTURE=$origin PATH=$origin/bin:$base_path
}

no_key_in_captures() {
  local file key
  while IFS= read -r -d '' file; do
    key=$(<"$file")
    ! grep -rqF -- "$key" "$FIXTURE/argv" "$FIXTURE/records" "$FIXTURE/order" "$FIXTURE/quadlets" "$FIXTURE/release.json" \
      "$FIXTURE/reply" "$FIXTURE/error" "$FIXTURE/unit-errors" "$FIXTURE/fence.json" 2>/dev/null || return 1
  done < <(find "$FIXTURE/etc/secrets" "$FIXTURE/podman" -type f -size 43c -print0)
}
