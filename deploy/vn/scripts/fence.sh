#!/usr/bin/env bash
set -euo pipefail

dir=${FENCE_DIR:-/var/lib/aboutme}
file=$dir/fence.json
lockfile=$dir/fence.lock
mutation_file=$dir/cutover-mutation.json
database_file=$dir/database-change.json
key_change_file=/srv/data/host-operations/key-change.json
floor_tag=v0.9.8
floor_release=9008
delivery_program=/opt/aboutme/deploy/current/aboutme-deploy

say() { printf 'fence: %s\n' "$*" >&2; }
die() {
  say "$*"
  exit 1
}
refuse() {
  say "$1"
  die "next: $2"
}
present() { [[ -e $1 || -L $1 ]]; }

release_number() {
  [[ $1 =~ ^v(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})$ ]] || return 1
  echo $((10#${BASH_REMATCH[1]} * 1000000 + 10#${BASH_REMATCH[2]} * 1000 + 10#${BASH_REMATCH[3]}))
}

now() { date -u +%Y-%m-%dT%H:%M:%SZ; }

load() {
  [[ -f $file && ! -L $file ]] || die "$file is missing; run fence.sh init on a rebuilt host"
  if ! sync "$dir"; then
    [[ ${1:-} == start ]] || die "could not sync $dir"
    say "could not sync $dir; judging the start by what was read"
  fi
  doc=$(<"$file")
  local tag
  minimum=$(jq -er '.minimum_release | select(type == "number" and . >= 0 and . == floor)' <<<"$doc" 2>/dev/null) ||
    die "$file is malformed: minimum_release"
  tag=$(jq -er '.minimum_tag | strings' <<<"$doc" 2>/dev/null) || die "$file is malformed: minimum_tag"
  [[ $(release_number "$tag" || true) == "$minimum" ]] || die "$file is malformed: minimum_tag does not match minimum_release"
  owner=$(jq -r '.operation_id // empty' <<<"$doc")
  jq -e 'if has("notice_authority") then
    .notice_authority | type=="object" and keys==["operation_id","state","version"]
      and .version==1 and (.state=="initializing" or .state=="adopted")
      and (.operation_id|type=="string" and test("^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$"))
    else true end' <<<"$doc" >/dev/null 2>&1 || die "invalid notice evidence"
  if [[ $dir == /var/lib/aboutme && $(jq -r '.notice_authority.state // empty' <<<"$doc") == adopted ]]; then
    notice_authority_check || die "invalid notice authority"
  fi
}

load_delivery() {
  delivery=$(jq -er 'if has("delivery") | not then "absent"
    elif .delivery | type != "object" or (has("owner") | not) or .owner != null then "owned"
    elif .delivery | (has("config_change") | not) or .config_change != null then "changing"
    else "free" end' <<<"$doc") || die "could not read the delivery state"
}

refuse_delivery() {
  load_delivery
  case " $* " in
    *" $delivery "*) die "a deployment or a configuration change holds the host, or the delivery state is unreadable; settle it with the deployment program" ;;
  esac
}

store() {
  local tmp
  tmp=$(mktemp "$dir/.fence.XXXXXX")
  if ! jq -e 'if type == "object" and (.minimum_release | type) == "number" then . else error("malformed") end' >"$tmp"; then
    rm -f "$tmp"
    die "refusing to write a malformed document"
  fi
  chmod 0644 "$tmp"
  sync "$tmp"
  mv -f "$tmp" "$file"
  sync "$dir"
}

candidate_of() {
  release_number "$1" || die "'$1' is not a strict vMAJOR.MINOR.PATCH tag"
}

take_lock() {
  local path=$1 mode=$2 safe=$3 deadline=$((SECONDS + 30)) left=30 held
  while true; do
    "$safe" "$path"
    exec {fd}>>"$path" || die "could not open $path"
    flock "$mode" -w "$left" "$fd" || die "could not take $path within 30 s"
    held=$(stat -c '%d:%i' - <&"$fd") || die "could not inspect the held $path"
    [[ $held != "$(stat -c '%d:%i' "$path" 2>/dev/null)" ]] || return 0
    exec {fd}>&-
    left=$((deadline - SECONDS))
    ((left > 0)) || die "$path was replaced while waiting; could not take the current file within 30 s"
  done
}

unlinked_or_die() { [[ ! -L $1 ]] || die "$1 is a symlink"; }

safe_bundle_lock() {
  [[ -d ${1%/*} && ! -L ${1%/*} && $(stat -c '%u:%a' "${1%/*}") == 0:700 &&
    -f $1 && ! -L $1 && $(stat -c '%u:%a' "$1") == 0:600 ]] || die "unsafe bundle lock"
}

with_lock() {
  local mode=$1
  shift
  take_lock "$lockfile" "$mode" unlinked_or_die
  if [[ $dir == /var/lib/aboutme ]]; then notice_recheck_mount || die "invalid data mounts"; fi
  "$@"
}

with_bundle_lock() (
  local path=/srv/data/host-operations/.bundle.lock entry
  safe_bundle_lock "$path"
  # Installation and notice adoption already hold an inherited exclusive lock.
  # Reuse its open description instead of waiting on our own caller.
  for entry in /proc/"$BASHPID"/fd/*; do
    if [[ $entry -ef $path ]] &&
      grep -qE '^lock:.*FLOCK[[:space:]]+ADVISORY[[:space:]]+WRITE' "/proc/$BASHPID/fdinfo/${entry##*/}"; then
      with_lock -x "$@"
      return
    fi
  done
  take_lock "$path" -x safe_bundle_lock
  with_lock -x "$@"
)

cmd_init() {
  if [[ -e $file ]]; then
    load
    say "kept $file (minimum $minimum)"
    return 0
  fi
  jq -n --argjson r "$floor_release" --arg t "$floor_tag" --arg s "$(now)" \
    '{minimum_release: $r, minimum_tag: $t, updated_at: $s}' | store
  say "created $file at $floor_tag ($floor_release)"
}

cmd_read() {
  load
  jq . <<<"$doc"
}

refuse_owned() {
  local kind next="wait for it; if it stopped, follow \"Passkey release fence\" in docs/runbooks/deploy.md"
  kind=$(jq -r .operation_kind <<<"$doc")
  case $kind in
    account_delete | totp_reencrypt | view_pass_rotate) next="run operations.sh status $owner on the laptop" ;;
  esac
  refuse "an operation already holds the lock ($kind since $(jq -r .operation_started_at <<<"$doc")); nothing changed" "$next"
}

cmd_lock() {
  local kind=$1 candidate oid ts
  case $kind in
    deploy | rollback | activate | totp_reencrypt | account_delete | view_pass_rotate | cutover | notice_restore | notice_run) ;;
    *) die "unknown operation kind '$kind'" ;;
  esac
  candidate=$(candidate_of "$2")
  load
  refuse_delivery owned changing
  if [[ $delivery != absent && $kind =~ ^(deploy|rollback|activate)$ ]]; then
    die "this host is enrolled for pull deployment; '$kind' belongs to the deployment program"
  fi
  [[ -z $owner ]] || refuse_owned
  ((candidate >= minimum)) || die "$2 ($candidate) is below the minimum release $minimum"
  oid=$(head -c32 /dev/urandom | basenc --base64url | tr -d '=')
  ts=$(now)
  jq --arg o "$oid" --arg k "$kind" --arg s "$ts" --arg tag "$2" \
    '.operation_id = $o | .operation_kind = $k | .operation_started_at = $s | .operation_checked_at = $s
     | if $k=="notice_restore" then .operation_tag=$tag else . end' <<<"$doc" | store
  printf '%s\n' "$oid"
}

cmd_lock_for() {
  local kind=$1 tag=$2 id=$3 candidate ts
  case $kind in account_delete | totp_reencrypt | view_pass_rotate) ;; *) die "unsupported bound operation" ;; esac
  [[ $id =~ ^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$ ]] || die "invalid request id"
  candidate=$(candidate_of "$tag")
  load
  refuse_delivery owned changing
  ((candidate >= minimum)) || die "release is below the floor"
  if [[ -n $owner ]]; then
    [[ $owner == "$id" && $(jq -r .operation_kind <<<"$doc") == "$kind" && $(jq -r .operation_tag <<<"$doc") == "$tag" ]] || die "another binding owns the fence"
    printf '%s\n' "$id"
    return
  fi
  ! present "$database_file" || refuse_database_change
  ts=$(now)
  jq --arg id "$id" --arg kind "$kind" --arg tag "$tag" --arg ts "$ts" \
    '.operation_id=$id | .operation_kind=$kind | .operation_tag=$tag | .operation_started_at=$ts | .operation_checked_at=$ts' <<<"$doc" | store
  printf '%s\n' "$id"
}

cmd_rebind_for() {
  local kind=$1 old=$2 new=$3 id=$4 candidate current
  case $kind in totp_reencrypt | view_pass_rotate) ;; *) die "unsupported bound operation" ;; esac
  candidate=$(candidate_of "$new")
  owned_or_die "$id"
  [[ -f $key_change_file && ! -L $key_change_file ]] || die "a rebind needs the key-change marker"
  current=$(jq -r .operation_tag <<<"$doc")
  [[ $(jq -r .operation_kind <<<"$doc") == "$kind" && ( $current == "$old" || $current == "$new" ) ]] || die "another binding owns the fence"
  ((candidate >= minimum)) || die "release is below the floor"
  jq --arg tag "$new" --arg ts "$(now)" '.operation_tag=$tag | .operation_checked_at=$ts' <<<"$doc" | store
}

operation_release_guard() {
  ! present "$key_change_file" || die "a key-change marker remains"
  if jq -e '.operation_kind=="account_delete" or ((.operation_kind=="totp_reencrypt" or .operation_kind=="view_pass_rotate") and has("operation_tag"))' <<<"$doc" >/dev/null; then
    local safety=${FENCE_SAFETY_LIB:-/usr/local/lib/aboutme/deploy-safety.sh}
    [[ -r $safety && ! -L $safety ]] || die "operation safety helper is missing"
    # shellcheck disable=SC1090
    source "$safety"
    aboutme_assert_operation_release "$owner" || die "the host operation remains unresolved or active"
  fi
}

owned_or_die() {
  load
  [[ -n $owner ]] || die "no operation holds the lock"
  [[ $owner == "$1" ]] || die "the lock belongs to another operation"
}

cmd_checkpoint() {
  local candidate
  candidate=$(candidate_of "$2")
  owned_or_die "$1"
  if [[ $(jq -r '.operation_tag // empty' <<<"$doc") != '' ]]; then
    [[ $(jq -r .operation_tag <<<"$doc") == "$2" ]] || die "the bound operation tag differs"
  fi
  ((candidate >= minimum)) || die "$2 ($candidate) is below the minimum release $minimum"
  jq --arg s "$(now)" '.operation_checked_at = $s' <<<"$doc" | store
}

cmd_raise() {
  local candidate
  candidate=$(candidate_of "$2")
  ((candidate <= floor_release)) ||
    die "$2 ($candidate) is above the tracked floor $floor_tag ($floor_release); install a fence.sh that tracks it first"
  owned_or_die "$1"
  ((candidate >= minimum)) || die "$2 ($candidate) is below the minimum release $minimum"
  load_delivery
  jq --argjson r "$candidate" --arg t "$2" --arg s "$(now)" \
    '.minimum_release = $r | .minimum_tag = $t | .updated_at = $s
     | if try (.delivery.expectation | (.installed.minimum_tag | type) == "string" and (.revision | type) == "number" and .revision <= 9007199254740991) catch false
       then if .delivery.expectation.revision == 9007199254740991 then error("the delivery revision is exhausted")
         else .delivery.expectation |= (.installed.minimum_tag = $t | .revision += 1) end
       else . end' <<<"$doc" | store
  say "raised the minimum to $2 ($candidate)"
}

refresh_delivery_status() {
  [[ $delivery != absent ]] || return 0
  { timeout -k 5 30 "$delivery_program" refresh-status; } </dev/null >/dev/null 2>&1 ||
    say "the floor is raised, but the public deployment status was not refreshed"
}

refuse_database_change() {
  refuse "a failed or unfinished deploy may have changed the database; the app and its jobs stay stopped" \
    "deploy a fixed release, or run deploy.sh --rollback to one that fits the database (docs/runbooks/deploy.md, \"Failed deploy\")"
}

cmd_database_change() {
  load
  if present "$database_file"; then echo set; else echo unset; fi
}

cmd_database_change_start() {
  local tmp
  candidate_of "$2" >/dev/null
  owned_or_die "$1"
  ! present "$database_file" || return 0
  tmp=$(mktemp "$dir/.database-change.XXXXXX") &&
    jq -n --arg o "$1" --arg t "$2" --arg s "$(now)" '{operation_id: $o, release_tag: $t, started_at: $s}' >"$tmp" &&
    chmod 0600 "$tmp" && sync "$tmp" && mv -f "$tmp" "$database_file" && sync "$dir" || {
    rm -f "${tmp:-$dir/.database-change}"
    die "could not write $database_file"
  }
}

cmd_database_change_clear() {
  owned_or_die "$1"
  rm -f "$database_file" && sync "$dir" || die "could not remove $database_file"
}

cmd_database_change_undo() {
  owned_or_die "$1"
  present "$database_file" || return 0
  [[ -f $database_file && ! -L $database_file && $(jq -r .operation_id "$database_file" 2>/dev/null) == "$1" ]] ||
    refuse_database_change
  cmd_database_change_clear "$1"
}

mutation_kind_or_die() {
  case $1 in quiesce | reset-db | dump-restore | media) ;; *) die "unknown cutover mutation kind '$1'" ;; esac
}

load_mutation() {
  [[ -f $mutation_file && ! -L $mutation_file ]] || die "$mutation_file is missing"
  mutation=$(jq -ce '
    if type == "object" and keys == ["mutation_kind", "operation_id", "started_at", "state"]
      and (.operation_id | type == "string" and test("^[A-Za-z0-9_-]{43}$"))
      and (.mutation_kind | IN("quiesce", "reset-db", "dump-restore", "media"))
      and .state == "active" and (.started_at | type == "string")
    then . else error("malformed") end' "$mutation_file" 2>/dev/null) || die "$mutation_file is malformed"
}

store_mutation() {
  local tmp
  tmp=$(mktemp "$dir/.cutover-mutation.XXXXXX")
  cat >"$tmp"
  chmod 0600 "$tmp"
  sync "$tmp"
  mv -f "$tmp" "$mutation_file"
  sync "$dir"
}

assert_cutover_owner() {
  owned_or_die "$1"
  [[ $(jq -r '.operation_kind // empty' <<<"$doc") == cutover ]] || die "the operation is not a cutover"
}

cutover_owner_is_valid() {
  jq -e '
    (.operation_id | type == "string" and test("^[A-Za-z0-9_-]{43}$"))
      and .operation_kind == "cutover"
      and (.operation_started_at | type == "string")
      and (.operation_checked_at | type == "string")
  ' <<<"$doc" >/dev/null 2>&1
}

assert_cutover_quiescent() {
  local safety=${FENCE_SAFETY_LIB:-/usr/local/lib/aboutme/deploy-safety.sh}
  [[ -r $safety && ! -L $safety ]] || die "$safety is missing or is a symlink"
  # shellcheck disable=SC1090
  source "$safety"
  aboutme_assert_cutover_quiescent || die "the host is not quiescent"
}

cmd_mutation_start() {
  local candidate
  mutation_kind_or_die "$3"
  candidate=$(candidate_of "$2")
  assert_cutover_owner "$1"
  ((candidate >= minimum)) || die "$2 ($candidate) is below the minimum release $minimum"
  [[ ! -e $mutation_file && ! -L $mutation_file ]] || die "a cutover mutation marker already exists"
  jq -n --arg o "$1" --arg k "$3" --arg s "$(now)" \
    '{operation_id: $o, mutation_kind: $k, state: "active", started_at: $s}' | store_mutation
}

cmd_mutation_clear() {
  mutation_kind_or_die "$2"
  assert_cutover_owner "$1"
  load_mutation
  [[ $(jq -r .operation_id <<<"$mutation") == "$1" && $(jq -r .mutation_kind <<<"$mutation") == "$2" ]] ||
    die "the cutover mutation marker belongs to another operation or kind"
  assert_cutover_quiescent
  rm -f "$mutation_file"
  sync "$dir"
}

# Releasing an already released lock succeeds, so a retried release after a
# lost SSH reply settles the same way the first one did.
cmd_release() {
  load
  if [[ -z $owner ]]; then
    return 0
  fi
  refuse_delivery owned
  [[ $owner == "$1" ]] || die "the lock belongs to another operation; the manual clear owns it"
  [[ $(jq -r .operation_kind <<<"$doc") != notice_restore ]] || die "notice restore needs exact completion"
  if [[ $(jq -r '.operation_kind // empty' <<<"$doc") == cutover && ( -e $mutation_file || -L $mutation_file ) ]]; then
    die "the cutover mutation marker remains; recover or clear it first"
  fi
  operation_release_guard
  jq 'del(.operation_id, .operation_kind, .operation_tag, .operation_started_at, .operation_checked_at)' <<<"$doc" | store
}

cmd_check() {
  local release=$1 unit=$2
  [[ $release =~ ^[0-9]+$ ]] || die "release '$release' is not a number"
  load start
  mountpoint -q /srv/data || die "the data mount is missing"
  case $unit in
    aboutme-maintenance | postgresql@18-main | postgresql@18-main.service) ;;
    aboutme-crowdsec-retention-startup.service | aboutme-crowdsec-retention.service) ;;
    crowdsec.service | crowdsec-firewall-bouncer.service) ;;
    *)
      ! present "$key_change_file" || die "a key-change marker blocks starts"
      case $unit in
        aboutme-db-setup | aboutme-migrate | deploy-host-render | aboutme-crowdsec-vacuum.service) ;;
        *) ! present "$database_file" || refuse_database_change ;;
      esac
      ;;
  esac
  if ((release < minimum)); then
    echo "aboutme-fence-refused unit=$unit release=$release minimum=$minimum"
    exit 1
  fi
  if [[ $(jq -r '.operation_kind // empty' <<<"$doc") == notice_restore ||
    $(jq -r '.notice_authority.state // empty' <<<"$doc") == initializing ]]; then
    case $unit in aboutme-maintenance | postgresql@18-main | postgresql@18-main.service) return 0 ;; esac
    die "notice restore blocks starts"
  fi
  if [[ $dir == /var/lib/aboutme ]]; then
    case $unit in
      aboutme-maintenance | postgresql@18-main | postgresql@18-main.service) ;;
      *) notice_absent /var/lib/aboutme/privacy-notice/capture-in-progress || die "notice capture blocks starts" ;;
    esac
    case $unit in
      crowdsec* | aboutme-crowdsec*)
        notice_absent /var/lib/aboutme/privacy-notice/restore-reconciliation &&
          notice_safe_file /var/lib/aboutme/privacy-notice/activation.json || die "notice activation required" ;;
    esac
  fi
  if [[ $(jq -r '.operation_kind // empty' <<<"$doc") != cutover && ! -e $mutation_file && ! -L $mutation_file ]]; then
    return 0
  fi
  if [[ $unit == aboutme-db-setup ]] && cutover_owner_is_valid; then
    load_mutation
    if [[ $(jq -r .operation_id <<<"$mutation") == "$owner" &&
      $(jq -r .mutation_kind <<<"$mutation") == reset-db ]]; then
      return 0
    fi
  fi
  echo "aboutme-fence-refused unit=$unit retained-cutover-state"
  exit 1
}

cmd_clear() {
  local reason=$1
  [[ -n $reason ]] || die "clear needs a reason"
  if pgrep -f /usr/local/lib/aboutme/deploy-host.sh >/dev/null; then
    die "a deploy-host.sh process is running; wait for it to stop"
  fi
  [[ ! -e $mutation_file && ! -L $mutation_file ]] || die "a cutover mutation marker remains; recover it first"
  load
  [[ $(jq -r '.operation_kind // empty' <<<"$doc") != notice_restore ]] || die "notice restore requires exact-owner recovery"
  refuse_delivery owned changing
  [[ -n $owner ]] || {
    say "no lock to clear"
    return 0
  }
  logger -t aboutme-fence "manual clear of $(jq -c '{operation_kind, operation_started_at, operation_checked_at}' <<<"$doc") by ${SUDO_USER:-root}: $reason"
  operation_release_guard
  jq 'del(.operation_id, .operation_kind, .operation_tag, .operation_started_at, .operation_checked_at)' <<<"$doc" | store
  say "cleared"
}

recover_processes_stopped() {
  ! pgrep -f '[/]usr/local/lib/aboutme/deploy-host.sh' >/dev/null || die "a deploy-host.sh process is running"
  case $1 in
    quiesce) ;;
    reset-db)
      ! pgrep -f '([d]ropdb|[c]reatedb).*aboutme' >/dev/null || die "a database reset process is running"
      ! systemctl is-active --quiet aboutme-db-setup.service || die "aboutme-db-setup.service is running"
      ;;
    dump-restore) ! pgrep -f '([p]g_restore.*aboutme|[a]ge -d .*cutover)' >/dev/null || die "a dump restore process is running" ;;
  esac
}

recover_marker() {
  local id=$1 kind=$2 reason=$3 attestation=${4-}
  [[ -n $reason ]] || die "recovery needs a reason"
  assert_cutover_owner "$id"
  load_mutation
  [[ $(jq -r .operation_id <<<"$mutation") == "$id" && $(jq -r .mutation_kind <<<"$mutation") == "$kind" ]] ||
    die "the cutover mutation marker belongs to another operation or kind"
  recover_processes_stopped "$kind"
  assert_cutover_quiescent
  logger -t aboutme-fence "cutover mutation recovery marker=$mutation by ${SUDO_USER:-root} attestation=${attestation:-none}: $reason"
  rm -f "$mutation_file"
  sync "$dir"
  say "cleared the cutover mutation marker; the operation lock remains"
}

cmd_recover_cutover() {
  case $2 in quiesce | reset-db | dump-restore) ;; *) die "unknown host cutover mutation kind '$2'" ;; esac
  recover_marker "$1" "$2" "$3"
}

cmd_recover_cutover_media() {
  [[ $2 == media-writer-stopped-and-result-inspected ]] || die "media recovery needs the exact stop-and-inspect attestation"
  recover_marker "$1" media "$3" "$2"
}

cmd_notice_authority() {
  local id=$1 state=$2 kind previous
  [[ $id =~ ^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$ && ( $state == initializing || $state == adopted ) ]] || die "invalid notice evidence"
  owned_or_die "$id"
  kind=$(jq -r .operation_kind <<<"$doc")
  if [[ $kind == cutover ]]; then
    load_mutation
    [[ $(jq -r .operation_id <<<"$mutation") == "$id" && $(jq -r .mutation_kind <<<"$mutation") == quiesce ]] || die "notice adoption needs quiescence"
  else [[ $kind == notice_restore ]] || die "invalid notice operation"; fi
  previous=$(jq -r '.notice_authority.state // empty' <<<"$doc")
  [[ $previous != adopted || $state == adopted ]] || die "notice adoption cannot regress"
  if [[ $previous != '' ]]; then
    [[ $(jq -r .notice_authority.operation_id <<<"$doc") == "$id" ]] || die "notice evidence belongs to another operation"
  fi
  if [[ $state == adopted ]]; then
    notice_authority_check && notice_safe_file /var/lib/aboutme/privacy-notice/restore-reconciliation &&
      [[ ! -s /var/lib/aboutme/privacy-notice/restore-reconciliation ]] &&
      notice_absent /var/lib/aboutme/privacy-notice/send.json && notice_absent /var/lib/aboutme/privacy-notice/activation.json &&
      sync /var/lib/aboutme/privacy-notice || die "invalid adopted authority"
  fi
  jq --arg id "$id" --arg state "$state" '.notice_authority={version:1,state:$state,operation_id:$id}' <<<"$doc" | store
}
cmd_notice_restore_release() {
  owned_or_die "$1"
  [[ $(jq -r .operation_kind <<<"$doc") == notice_restore && $(jq -r .notice_authority.state <<<"$doc") == adopted ]] || die "invalid restore owner"
  operation_release_guard
  notice_authority_check && notice_safe_file /var/lib/aboutme/privacy-notice/restore-reconciliation &&
    [[ ! -s /var/lib/aboutme/privacy-notice/restore-reconciliation ]] &&
    notice_absent /var/lib/aboutme/privacy-notice/send.json && notice_absent /var/lib/aboutme/privacy-notice/activation.json || die "restore denial is incomplete"
  jq 'del(.operation_id,.operation_kind,.operation_tag,.operation_started_at,.operation_checked_at)' <<<"$doc" | store
}

cmd_check_current() {
  load start
  local number
  notice_safe_file /var/lib/aboutme/release.json 644 || die "release record missing"
  number=$(jq -er .release_number /var/lib/aboutme/release.json) || die "release number missing"
  cmd_check "$number" "$1"
}

if [[ $#:${1-} == 1:floor ]]; then
  printf '%s\n' "$floor_tag"
  exit 0
fi
[[ $(id -u) == 0 ]] || die "run as root on the host"
umask 022
if [[ $dir == /var/lib/aboutme ]]; then
  notice_library=$(dirname "${BASH_SOURCE[0]}")/crowdsec-privacy-notice-host.sh
  if [[ ! -f $notice_library ]]; then notice_library=$(dirname "${BASH_SOURCE[0]}")/../host/crowdsec-privacy-notice-host.sh; fi
  # shellcheck source=../host/crowdsec-privacy-notice-host.sh
  source "$notice_library"
  # shellcheck disable=SC2034 # Used by the sourced canonical mount recheck.
  notice_identity=$(notice_mount_identity) || die "invalid data mounts"
fi
mkdir -p "$dir"

case "$#:${1-}" in
  1:init) with_lock -x cmd_init ;;
  1:read) with_lock -s cmd_read ;;
  3:lock) with_bundle_lock cmd_lock "$2" "$3" ;;
  4:lock-for) with_lock -x cmd_lock_for "$2" "$3" "$4" ;;
  5:rebind-for) with_lock -x cmd_rebind_for "$2" "$3" "$4" "$5" ;;
  3:checkpoint) with_lock -x cmd_checkpoint "$2" "$3" ;;
  4:mutation-start) with_lock -x cmd_mutation_start "$2" "$3" "$4" ;;
  3:mutation-clear) with_lock -x cmd_mutation_clear "$2" "$3" ;;
  3:raise)
    with_lock -x cmd_raise "$2" "$3"
    exec {fd}>&-
    refresh_delivery_status
    ;;
  1:database-change) with_lock -s cmd_database_change ;;
  3:database-change-start) with_lock -x cmd_database_change_start "$2" "$3" ;;
  2:database-change-clear) with_lock -x cmd_database_change_clear "$2" ;;
  2:database-change-undo) with_lock -x cmd_database_change_undo "$2" ;;
  2:release) with_lock -x cmd_release "$2" ;;
  3:notice-authority) with_lock -x cmd_notice_authority "$2" "$3" ;;
  2:notice-restore-release) with_lock -x cmd_notice_restore_release "$2" ;;
  3:check) with_lock -s cmd_check "$2" "$3" ;;
  2:check-current) with_lock -s cmd_check_current "$2" ;;
  2:clear) with_lock -x cmd_clear "$2" ;;
  4:recover-cutover) with_lock -x cmd_recover_cutover "$2" "$3" "$4" ;;
  4:recover-cutover-media) with_lock -x cmd_recover_cutover_media "$2" "$3" "$4" ;;
  *)
    say "usage: fence.sh init | read | floor | lock <kind> <tag> | rebind-for <kind> <old-tag> <new-tag> <id> | checkpoint <id> <tag> | mutation-start <id> <tag> <kind> | mutation-clear <id> <kind> | raise <id> <tag> | database-change | database-change-start <id> <tag> | database-change-clear <id> | database-change-undo <id> | release <id> | check <release> <unit> | clear <reason> | recover-cutover <id> <kind> <reason> | recover-cutover-media <id> media-writer-stopped-and-result-inspected <reason>"
    exit 2
    ;;
esac
