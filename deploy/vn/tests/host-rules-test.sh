#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
work=$(cd "$work" && pwd -P)
fail() { printf 'host rules: %s\n' "$*" >&2; exit 1; }

mkdir -p "$work/lock-bin" "$work/run" "$work/lib"
chmod 0755 "$work/run"
: >"$work/run/crowdsec-retention.lock"
chmod 0600 "$work/run/crowdsec-retention.lock"
: >"$work/lib/fence.lock"
export HOST_RULES_REAL_FLOCK HOST_RULES_FLOCK_LOG=$work/flock-calls
HOST_RULES_REAL_FLOCK=$(command -v flock)
cat >"$work/lock-bin/flock" <<'STUB'
#!/usr/bin/env bash
descriptor=${!#}
path=$(readlink "/proc/$PPID/fd/$descriptor")
fence=no
for entry in "/proc/$PPID/fd/"*; do
  if [[ $(readlink "$entry" 2>/dev/null) == */fence.lock ]]; then fence=yes; fi
done
printf '%s fence-open=%s\n' "$path" "$fence" >>"$HOST_RULES_FLOCK_LOG"
exec "$HOST_RULES_REAL_FLOCK" "$@"
STUB
chmod +x "$work/lock-bin/flock"
rewrite_locks() {
  sed -e "s|/run/aboutme|$work/run|g" -e "s|/var/lib/aboutme/fence.lock|$work/lib/fence.lock|g"
}
retention_record="$work/run/crowdsec-retention.lock fence-open=no"

sed -n '/^watch_crowdsec() (/,/^)/p' "$root/deploy/vn/host/bin/watch.sh" | rewrite_locks >"$work/watch-lock.sh"
# shellcheck source=/dev/null
source "$work/watch-lock.sh"
declare -F watch_crowdsec >/dev/null || fail 'watch.sh has no watch_crowdsec'
timeout() { echo 7; }
: >"$HOST_RULES_FLOCK_LOG"
bans=$(PATH=$work/lock-bin:$PATH; watch_crowdsec) || fail 'watch_crowdsec failed with both locks free'
[[ $bans == 7 ]] || fail "watch_crowdsec returned '$bans'"
printf '%s\n' "$retention_record" "$work/lib/fence.lock fence-open=yes" >"$work/watch-expected"
cmp -s "$work/watch-expected" "$HOST_RULES_FLOCK_LOG" ||
  fail "watch.sh must take the retention lock before opening the fence: $(paste -sd'|' "$HOST_RULES_FLOCK_LOG")"
unset -f timeout

sed -n '/^aboutme_edge_transition() (/,/^)/p' "$root/deploy/vn/scripts/deploy-safety.sh" |
  rewrite_locks >"$work/edge-lock.sh"
# shellcheck source=/dev/null
source "$work/edge-lock.sh"
declare -F aboutme_edge_transition >/dev/null || fail 'deploy-safety.sh has no aboutme_edge_transition'
aboutme_edges_stable() { return 0; }
: >"$HOST_RULES_FLOCK_LOG"
(PATH=$work/lock-bin:$PATH; aboutme_edge_transition touch "$work/edge-done") ||
  fail 'aboutme_edge_transition failed with the retention lock free'
[[ -e $work/edge-done ]] || fail 'aboutme_edge_transition did not run its command'
[[ $(cat "$HOST_RULES_FLOCK_LOG") == "$retention_record" ]] ||
  fail "deploy-safety.sh must request the retention lock with no fence open: $(paste -sd'|' "$HOST_RULES_FLOCK_LOG")"
for script in deploy-safety.sh deploy-host.sh image-prune.sh; do
  if grep -n 'fence\.lock' "$root/deploy/vn/scripts/$script" >&2; then fail "$script opens the fence lock itself"; fi
  if grep -nE '(^|[;&|[:space:]])(source|\.)[[:space:]]+[^[:space:]]*crowdsec-db\.sh' \
    "$root/deploy/vn/scripts/$script" >&2; then
    fail "$script must run crowdsec-db.sh as a child, not source it"
  fi
done

mkdir -p "$work/volume-bin" "$work/dev" "$work/root"
export HOST_RULES_WORK=$work HOST_RULES_CALLS=$work/volume-calls HOST_RULES_REAL_MKDIR
HOST_RULES_REAL_MKDIR=$(command -v mkdir)
for tool in lsblk findmnt mountpoint blkid mkfs.ext4 wipefs systemctl mount chown chmod id; do
  cat >"$work/volume-bin/$tool" <<'STUB'
#!/usr/bin/env bash
tool=${0##*/}
printf '%s %s\n' "$tool" "$*" >>"$HOST_RULES_CALLS"
case "$tool $*" in
  'id -u') echo 0 ;;
  'findmnt -no SOURCE /') echo /dev/vda1 ;;
  'lsblk -no PKNAME '*) echo vda ;;
  'lsblk -nro MOUNTPOINT '*)
    [[ -z ${HOST_RULES_MOUNTS_RC:-} ]] || exit "$HOST_RULES_MOUNTS_RC"
    printf '\n%s\n' "${HOST_RULES_MOUNTS:-}" ;;
  'mountpoint '*) exit 1 ;;
  'blkid -p '*)
    [[ -z $HOST_RULES_PROBE_RC ]] || exit "$HOST_RULES_PROBE_RC"
    [[ -n $HOST_RULES_SIGNATURE$HOST_RULES_PARTITION_TABLE ]] || exit 2
    case " $* " in
      *' -o export '*)
        echo "DEVNAME=${!#}"
        [[ -z $HOST_RULES_PARTITION_TABLE ]] || echo "PTTYPE=$HOST_RULES_PARTITION_TABLE"
        [[ -z $HOST_RULES_SIGNATURE ]] || echo "TYPE=$HOST_RULES_SIGNATURE" ;;
      *' -o value -s TYPE '*) [[ -z $HOST_RULES_SIGNATURE ]] || echo "$HOST_RULES_SIGNATURE" ;;
      *) exit 4 ;;
    esac ;;
  'blkid -o value -s LABEL '*) [[ -n $HOST_RULES_LABEL ]] || exit 2; echo "$HOST_RULES_LABEL" ;;
esac
exit 0
STUB
  chmod +x "$work/volume-bin/$tool"
done
cat >"$work/volume-bin/mkdir" <<'STUB'
#!/usr/bin/env bash
printf 'mkdir %s\n' "$*" >>"$HOST_RULES_CALLS"
for arg in "$@"; do
  case $arg in
    -p) ;;
    *..*) echo "mkdir refused: $arg" >&2; exit 1 ;;
    "$HOST_RULES_WORK"/*) ;;
    *) echo "mkdir refused outside the work directory: $arg" >&2; exit 1 ;;
  esac
done
exec "$HOST_RULES_REAL_MKDIR" "$@"
STUB
chmod +x "$work/volume-bin/mkdir"
sed -e "s|^mnt=/srv/data\$|mnt=$work/srv/data|" \
  -e "s|^fstab=/etc/fstab\$|fstab=$work/fstab|" \
  -e 's|\[ -b "\$dev" \]|[ -f "$dev" ]|' \
  -e "s|^\(  \"[^\"]* \)/|\1$work/root/|" \
  "$root/deploy/vn/host/data-volume.sh" >"$work/data-volume.sh"
[[ $(grep -c "^mnt=$work/srv/data\$\|^fstab=$work/fstab\$\|\[ -f \"\$dev\" \]" "$work/data-volume.sh") == 3 &&
  $(grep -c "^  \"[^\"]* $work/root/" "$work/data-volume.sh") == 9 ]] ||
  fail 'data-volume.sh paths changed; update the rewrite'
host_paths=$(grep -oE "(^|[[:space:]\"'=<>(])/[[:alnum:]_.-][^[:space:]\"';|)<>]*" "$work/data-volume.sh" |
  sed -E 's|^[^/]||' | grep -vxF -e /dev/null -e '/dev/$root_disk' | grep -v "^$work/" || true)
[[ -z $host_paths ]] || fail "rewritten data-volume.sh still names host paths: $(paste -sd' ' <<<"$host_paths")"
device=$work/dev/vdb
: >"$device"
run_volume() {
  local signature=$1 partition_table=$2 label=$3
  shift 3
  : >"$HOST_RULES_CALLS"
  rm -rf "${work:?}/srv" "${work:?}/root" "$work/fstab"
  "$HOST_RULES_REAL_MKDIR" -p "$work/root"
  : >"$work/fstab"
  HOST_RULES_SIGNATURE=$signature HOST_RULES_PARTITION_TABLE=$partition_table HOST_RULES_LABEL=$label \
    HOST_RULES_PROBE_RC=${HOST_RULES_PROBE_RC:-} PATH=$work/volume-bin:$PATH \
    bash "$work/data-volume.sh" "$device" "$@" >"$work/volume-out" 2>&1
}
assert_no_format() {
  if grep -nE '^(mkfs\.ext4|wipefs) ' "$HOST_RULES_CALLS" >&2; then fail "$1 formatted or wiped the device"; fi
}

if run_volume '' '' ''; then fail 'data-volume.sh accepted a blank device without --format'; fi
grep -q 're-run with --format' "$work/volume-out" || fail "blank device without --format: $(cat "$work/volume-out")"
assert_no_format 'a blank device without --format'

if run_volume xfs '' '' --format; then fail 'data-volume.sh accepted a foreign xfs signature with --format'; fi
grep -q 'refusing' "$work/volume-out" || fail "foreign signature: $(cat "$work/volume-out")"
assert_no_format 'a foreign signature with --format'

grep -q '^data-volume: next: ' "$work/volume-out" || fail 'a refused device names no next command'
grep -qF "$device was not changed" "$work/volume-out" || fail "a refused device does not say what happened to it: $(cat "$work/volume-out")"
grep -qF "lsblk -fp $device" "$work/volume-out" || fail 'a refused device names no way to inspect it'

run_volume ext4 '' aboutme-data --format || fail "own volume with --format: $(cat "$work/volume-out")"
assert_no_format 'an existing aboutme-data volume with --format'

if run_volume '' gpt '' --format; then fail 'data-volume.sh accepted a partition-table-only device with --format'; fi
grep -q 'refusing' "$work/volume-out" || fail "partition table only: $(cat "$work/volume-out")"
assert_no_format 'a partition-table-only device with --format'

if HOST_RULES_PROBE_RC=8 run_volume '' '' '' --format; then
  fail 'data-volume.sh accepted an ambivalent probe with --format'
fi
assert_no_format 'an ambivalent probe with --format'

if HOST_RULES_MOUNTS=/mnt/other run_volume '' '' '' --format; then
  fail 'data-volume.sh accepted a mounted partition with --format'
fi
grep -q 'is mounted' "$work/volume-out" || fail "mounted partition: $(cat "$work/volume-out")"
assert_no_format 'a mounted partition with --format'

if HOST_RULES_MOUNTS_RC=1 run_volume '' '' '' --format; then
  fail 'data-volume.sh formatted a device whose mounts it could not read'
fi
assert_no_format 'unreadable mounts with --format'

run_volume '' '' '' --format || fail "blank device with --format: $(cat "$work/volume-out")"
[[ $(grep -E '^(mkfs\.ext4|wipefs) ' "$HOST_RULES_CALLS") == "mkfs.ext4 -q -L aboutme-data $device" ]] ||
  fail "blank device with --format must call mkfs.ext4 once: $(grep -E '^(mkfs\.ext4|wipefs) ' "$HOST_RULES_CALLS" | paste -sd'|')"

installer=$root/deploy/vn/host/install.sh
gate=$work/gate
id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
mkdir -p "$gate/host-operations" "$gate/bin" "$gate/bundle/host" "$gate/state"
{
  printf 'set -euo pipefail\nbundle=%q\n' "$gate/bundle"
  sed -n '/^die() {/,/^fence_owner() /p' "$installer"
  sed -n '/^flock -x -w 30 "\$operation_bundle_fd"/,/^lib=/p' "$installer" | sed '1,2d;$d'
  echo 'echo admitted'
} | sed -e "s|/srv/data/host-operations|$gate/host-operations|g" -e "s|/var/lib/aboutme|$gate/state|g" >"$gate/install.sh"
grep -q operation_units= "$gate/install.sh" && grep -q 'notice adoption' "$gate/install.sh" || fail 'the installer gate moved'
printf 'operation_state() { cat "%s/host-operations/$2/state.json"; }\n' "$gate" >"$gate/bundle/host/operation-state.sh"
cat >"$gate/bin/systemctl" <<'STUB'
#!/usr/bin/env bash
[[ -z ${GATE_UNIT:-} ]] || printf '%s loaded activating start operation\n' "$GATE_UNIT"
STUB
chmod +x "$gate/bin/systemctl"
gate_refuses() {
  if PATH=$gate/bin:$PATH bash "$gate/install.sh" >"$gate/out" 2>&1; then fail "the installer accepted $1"; fi
  [[ $(wc -l <"$gate/out") == 2 && $(head -n 1 "$gate/out") == *"$2; no installed file was replaced" &&
    $(tail -n 1 "$gate/out") == "install: next: "*"$3"* ]] || fail "the installer refused $1 with: $(cat "$gate/out")"
}
gate_admits() { PATH=$gate/bin:$PATH bash "$gate/install.sh" >"$gate/out" 2>&1 || fail "the installer refused $1: $(cat "$gate/out")"; }
gate_admits 'an idle host'
GATE_UNIT=aboutme-operation@$id.service gate_refuses 'a running unit' "aboutme-operation@$id.service may still run" "aboutme-operation@$id.service"
mkdir "$gate/host-operations/$id"
gate_refuses 'a malformed operation' "malformed operation state in $gate/host-operations/$id" 'inspect that directory'
printf '{"phase":"waiting"}\n' >"$gate/host-operations/$id/state.json"
gate_refuses 'an unresolved operation' "operation $id remains unresolved" "operations.sh status $id"
rm -r "$gate/host-operations/$id"
printf '{"operation_id":"%s"}\n' "$id" >"$gate/state/fence.json"
gate_refuses 'an owned fence' 'an operation holds the fence' 'fence.sh read'
printf '{}\n' >"$gate/host-operations/key-change.json"
gate_refuses 'a key change' 'an unfinished key change stops the app' "operations.sh resume $id"
rm "$gate/host-operations/key-change.json"
printf '{}\n' | tee "$gate/state/fence.json" >"$gate/state/release.json"
gate_refuses 'a host without notice adoption' 'notice adoption is required' 'crowdsec-privacy-notice.md'
printf '{"notice_authority":{"state":"adopted"}}\n' >"$gate/state/fence.json"
printf '{}\n' >"$gate/state/database-change.json"
gate_admits 'a host that waits for a fixed release'

echo 'host rules tests passed'
