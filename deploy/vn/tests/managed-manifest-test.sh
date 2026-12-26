#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd -P)
work=$(cd "$(mktemp -d)" && pwd -P)
trap 'rm -rf -- "$work"' EXIT
manifest=$root/deploy/vn/ansible/managed.json
bundle=$work/bundle
host=$work/host
export FIXTURE_HOST=$host FIXTURE_CALLS=$work/copies TMPDIR=$work/tmp

die() {
  echo "managed-manifest-test: $*" >&2
  exit 1
}

mkdir -p "$TMPDIR"
cp -R "$root/deploy/vn" "$bundle"
while IFS= read -r -d '' script; do
  printf '#!/usr/bin/env bash\nexit 0\n' >"$script"
done < <(find "$bundle" -name '*.sh' -print0)
printf 'notice_mount_identity() { :; }\n' >"$bundle/host/crowdsec-privacy-notice-host.sh"
printf 'crowdsec_install_offline() { "$@"; }\n' >"$bundle/host/crowdsec-offline.sh"
printf 'operation_state() { :; }\n' >"$bundle/host/operation-state.sh"

cat >"$work/stubs.sh" <<'SH'
id() { echo 0; }
mountpoint() { return 0; }
flock() { return 0; }
timeout() {
  while [[ $1 == -* || $1 =~ ^[0-9]+$ ]]; do shift; done
  "$@"
}
stat() {
  local format=$2 path=${!#}
  case $format in
    '%u:%a') if [[ -d $path ]]; then echo 0:700; else echo 0:600; fi ;;
    '%u:%g:%a') if [[ -d $path ]]; then echo 0:0:755; else echo 0:0:644; fi ;;
    '%u:%g:%a:%h') echo 0:0:600:1 ;;
    *) return 2 ;;
  esac
}
findmnt() {
  case "$*" in
    *OPTIONS*) echo rw,nosuid,nodev,noexec,size=65536k,mode=750,uid=10001,gid=10001 ;;
    *) echo tmpfs ;;
  esac
}
systemctl() {
  case $1 in
    show)
      local state=active
      [[ ${!#} != crowdsec.service || -e $FIXTURE_HOST/usr/local/lib/aboutme/crowdsec-retention.sh ]] || state=inactive
      printf 'ActiveState=%s\nJob=\n' "$state"
      ;;
    is-active) return 1 ;;
  esac
}
dpkg-query() {
  local version
  case ${!#} in
    crowdsec) version=$CROWDSEC_VERSION ;;
    crowdsec-firewall-bouncer-nftables) version=$CROWDSEC_BOUNCER_VERSION ;;
    pgbackrest) version=$PGBACKREST_VERSION ;;
    postgresql-common | postgresql-client-common) version=$POSTGRESQL_COMMON_VERSION ;;
    *) version=$POSTGRESQL_VERSION ;;
  esac
  printf 'install ok installed\t%s' "$version"
}
apt-get() { :; }
apt-mark() { :; }
gpg() {
  if [[ $1 == --dearmor ]]; then : >"$4"; return; fi
  local fpr=$PGDG_SIGNER_FPR
  [[ ${!#} != *crowdsec.asc ]] || fpr=$CROWDSEC_SIGNER_FPR
  printf 'pub:\nfpr:::::::::%s:\n' "$fpr"
}
chown() { :; }
chmod() { :; }
sysctl() { :; }
journalctl() { :; }
swapon() { :; }
setpriv() { :; }
systemd-tmpfiles() { :; }
sync() { :; }
openssl() { echo 0; }
cscli() { :; }
install() {
  local directory=no owner=root group=root mode=0755 operands=()
  while (($#)); do
    case $1 in
      -d) directory=yes ;;
      -o) owner=$2; shift ;;
      -g) group=$2; shift ;;
      -m) mode=$2; shift ;;
      --compare | --verbose) ;;
      *) operands+=("$1") ;;
    esac
    shift
  done
  if [[ $directory == yes ]]; then
    command mkdir -p "${operands[@]}"
    return
  fi
  command mkdir -p "$(dirname "${operands[1]}")"
  command cp "${operands[0]}" "${operands[1]}"
  command chmod u+rwx "${operands[1]}"
  printf '%s\t%s\t%s\t%s\t%s\n' "${operands[0]}" "${operands[1]}" "$owner" "$group" "$mode" >>"$FIXTURE_CALLS"
}
SH

sed -E \
  -e "s#/usr/local/lib/aboutme#$host/usr/local/lib/aboutme#g" \
  -e "s#(^|[ =\"'>(])/(etc|srv|var|run)([/ )\"]|\$)#\\1$host/\\2\\3#g" \
  "$root/deploy/vn/host/install.sh" >"$work/install.sh"
sed -i "/^set -euo pipefail\$/a source '$work/stubs.sh'" "$work/install.sh"

mkdir -p "$host"/etc/apt/sources.list.d "$host"/var/lib/aboutme "$host"/var/log "$host"/run "$host"/srv/data
: >"$host/var/lib/aboutme/fence.lock"
run_installer() {
  : >"$FIXTURE_CALLS"
  bash "$work/install.sh" "$bundle" >"$work/out" 2>&1 || {
    cat "$work/out" >&2
    die "install.sh failed in the fixture"
  }
}
run_installer
run_installer

while IFS=$'\t' read -r source path owner group mode; do
  [[ $source == "$bundle"/* && $path != "$TMPDIR"/* ]] || continue
  printf '%s\t%s\t%s\t%s\t%04o\n' "${source#"$bundle"/}" "${path#"$host"}" "$owner" "$group" "$((8#$mode))"
done <"$FIXTURE_CALLS" | LC_ALL=C sort -u >"$work/copied"
[[ -f $manifest ]] || die "deploy/vn/ansible/managed.json is missing"
self=$'ansible/managed.json\t/usr/local/lib/aboutme/managed.json\troot\troot\t0644'
grep -qxF "$self" "$work/copied" || printf '%s\n' "$self" >>"$work/copied"
LC_ALL=C sort -u -o "$work/copied" "$work/copied"
jq -r '.files[] | [.source, .path, .owner, .group, .mode] | @tsv' "$manifest" |
  sed 's/\\\\/\\/g' | LC_ALL=C sort >"$work/listed"
diff -u "$work/copied" "$work/listed" || die "managed.json differs from what install.sh copies (- installed, + listed)"

converged=$(jq -r '.files[] | select(.converge) | .source' "$manifest" | LC_ALL=C sort)
want='host/etc/apt/apt.conf.d/52aboutme-unattended-upgrades
host/etc/sysctl.d/90-aboutme.conf
host/etc/systemd/journald.conf.d/90-aboutme.conf
host/etc/systemd/zram-generator.conf
host/etc/tmpfiles.d/aboutme.conf'
[[ $converged == "$want" ]] || die "converge marks are not exactly the five static files"
jq -e '[.files[].path] == ([.files[].path] | sort)' "$manifest" >/dev/null || die "entries are not sorted by path"
echo "managed-manifest-test: ok"
