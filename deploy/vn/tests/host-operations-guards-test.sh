#!/usr/bin/env bash
set -euo pipefail
umask 077
here=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
fail() { echo "host-operations-guards-test: $1" >&2; exit 1; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
uid=$(id -u)
id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
mkdir -p "$work"/{bin,fence,operations,secrets,podman,lib}
for name in mountpoint logger; do printf '#!/usr/bin/env bash\nexit 0\n' >"$work/bin/$name"; done
printf '#!/usr/bin/env bash\nexit 1\n' >"$work/bin/pgrep"
printf '#!/usr/bin/env bash\n[[ ${1-} == -u ]] && echo 0\n' >"$work/bin/id"
cat >"$work/bin/podman" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
case "$1 $2" in
  'secret exists') [[ -e $GUARDS/podman/$3 ]] ;;
  'secret create') : >"$GUARDS/podman/$3" ;;
  'secret rm') rm "$GUARDS/podman/$3" ;;
esac
STUB
chmod +x "$work/bin/"*
export PATH=$work/bin:$PATH FENCE_DIR=$work/fence GUARDS=$work
printf '{"release_number":10009}\n' >"$work/live-release.json"
sed -e "s|/srv/data/host-operations|$work/operations|g" -e "s|/var/lib/aboutme/release.json|$work/live-release.json|g" \
  -e 's/^umask 022$/&\nnotice_safe_file() { [[ -f $1 \&\& ! -L $1 ]]; }/' "$here/scripts/fence.sh" >"$work/lib/fence.sh"
fence() { FENCE_SAFETY_LIB=$work/lib/safety.sh bash "$work/lib/fence.sh" "$@" >/dev/null 2>&1; }
fence init || fail init
floor=$(sed -n 's/^floor_tag=//p' "$here/scripts/fence.sh")
number=$(sed -n 's/^floor_release=//p' "$here/scripts/fence.sh")
marker=$work/operations/key-change.json
mapfile -t gated < <(sed -n 's/^ExecStartPre=.*fence.sh check-current //p' "$here"/host/etc/systemd/system/*.service "$here"/host/etc/systemd/system/*.d/*.conf | LC_ALL=C sort)
[[ ${gated[*]} == 'aboutme-crowdsec-retention-startup.service aboutme-crowdsec-retention.service aboutme-crowdsec-vacuum.service crowdsec-firewall-bouncer.service crowdsec.service' ]] ||
  fail 'a unit with a current-release check has no marker decision'
for unit in "${gated[@]}"; do fence check-current "$unit" || fail "$unit refused without a marker"; done
for condition in PathExists PathIsSymbolicLink; do
  grep -qxF "Condition$condition=!/srv/data/host-operations/key-change.json" "$here/host/quadlet/aboutme-caddy.container.in" || fail "Caddy lacks $condition"
done
for shape in valid malformed symlink; do
  rm -f "$marker"
  case $shape in
    valid) printf '{}\n' >"$marker" ;;
    malformed) printf '{' >"$marker" ;;
    symlink) ln -s "$work/absent" "$marker" ;;
  esac
  for unit in aboutme-server aboutme-caddy aboutme-web aboutme-migrate aboutme-db-setup deploy-host-render; do
    if fence check "$number" "$unit"; then fail "$shape marker started $unit"; fi
  done
  for unit in "${gated[@]}"; do
    if [[ $unit == aboutme-crowdsec-vacuum.service ]]; then
      if fence check-current "$unit"; then fail "$shape marker started $unit"; fi
    else fence check-current "$unit" || fail "$shape marker blocked $unit"; fi
  done
  for unit in aboutme-maintenance postgresql@18-main; do fence check "$number" "$unit" || fail "$shape marker blocked $unit"; done
done
rm -f "$marker"
next=v0.99.0
for kind in totp_reencrypt view_pass_rotate; do
  printf 'aboutme_assert_operation_release() { return 1; }\n' >"$work/lib/safety.sh"
  fence lock-for "$kind" "$floor" "$id" || fail 'bound lock refused'
  fence check "$number" aboutme-server || fail 'a retained rotation lock blocked serving'
  if fence release "$id" || fence clear 'manual clear'; then fail "unresolved $kind released"; fi
  if fence rebind-for "$kind" "$floor" "$next" "$id"; then fail 'rebind without the marker'; fi
  printf '{}\n' >"$marker"
  if fence rebind-for "$kind" v0.98.0 "$next" "$id" || fence rebind-for "$kind" "$floor" v0.4.7 "$id" ||
    fence rebind-for "$kind" "$floor" "$next" "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA"; then fail 'wrong rebind accepted'; fi
  fence rebind-for "$kind" "$floor" "$next" "$id" || fail 'owner rebind refused'
  fence rebind-for "$kind" "$floor" "$next" "$id" || fail 'interrupted rebind refused'
  [[ $(jq -r .operation_tag "$work/fence/fence.json"):$(jq -r .minimum_release "$work/fence/fence.json") == "$next:$number" ]] || fail 'rebind changed the floor'
  printf 'aboutme_assert_operation_release() { return 0; }\n' >"$work/lib/safety.sh"
  if fence release "$id"; then fail 'released under the marker'; fi
  rm "$marker"
  fence release "$id" || fail 'resolved rotation kept the fence'
done
echo 'rotation fence guards passed'

release_filter=$(sed -n "/^aboutme_assert_operation_release()/,/^}/p" "$here/scripts/deploy-safety.sh" | sed -n "/jq -e '/,/'/p" | tr '\n' ' ' | sed "s/^[^']*'//; s/'.*//")
filter() { jq -en "$1 | $release_filter" >/dev/null; }
base='{closureQuiescent:true,fenceHeld:false,reserved:false,pendingVerb:"none",intent:"none",kind:"totp-rotate",phase:"closed",outcome:"complete",action:{}}'
filter "$base" || fail 'complete rotation refused'
filter "$base | .outcome=\"suspended\" | .reserved=true" || fail 'suspended rotation refused'
for change in '.phase="serving"' '.phase="waiting"' '.phase="reencrypting"' '.fenceHeld=true' '.closureQuiescent=false' '.outcome="suspended"' '.pendingVerb="resume"'; do
  if filter "$base | $change"; then fail "unresolved rotation released: $change"; fi
done
echo 'rotation release state passed'

release=$work/release.json
sed -e "s|^dir=.*|dir=$work/secrets|" -e "s|^pgb_conf=.*|pgb_conf=$work/pgbackrest.conf|" -e "s|/var/lib/aboutme/release.json|$release|" -e "s|/usr/local/lib/aboutme/operation-run.sh|$work/lib/operation-run.sh|" \
  -e "s|== \"0 \$2\"|== \"$uid \$2\"|" "$here/scripts/secrets-host.sh" >"$work/lib/secrets-host.sh"
chmod 0700 "$work/secrets"
secrets() { bash "$work/lib/secrets-host.sh" "$@" 2>/dev/null; }
for replace in '' --replace; do
  if printf other | secrets import view-pass-key $replace; then fail 'a view-pass key was imported'; fi
done
[[ ! -e $work/secrets/view-pass-key ]] || fail 'refused import wrote a view-pass key'
printf first | secrets import totp-key-b || fail 'bootstrap import refused'
if printf second | secrets import totp-key-b --replace; then fail 'existing key replaced before the first release'; fi
[[ $(<"$work/secrets/totp-key-b") == first ]] || fail 'refused replacement wrote the key'
printf '{}\n' >"$release"
for name in totp-key-a totp-key-b view-pass-key; do
  if printf other | secrets import "$name" || printf other | secrets import "$name" --replace; then fail "generic import changed $name"; fi
done
[[ $(<"$work/secrets/totp-key-b") == first && ! -e $work/secrets/totp-key-a ]] || fail 'generic import wrote a rotation key'
secrets podman-sync || fail 'generic sync failed'
[[ ! -e $work/podman/totp-key-b ]] || fail 'generic sync mapped a rotation key'
printf other | secrets import smtp-username || fail 'other imports refused'
secrets podman-sync && [[ -e $work/podman/smtp-username ]] || fail 'other secrets not synchronized'
printf '#!/usr/bin/env bash\nprintf "%%s" "$*"\n' >"$work/lib/operation-run.sh"
chmod +x "$work/lib/operation-run.sh"
[[ $(secrets operation-copy "$id") == "export $id" ]] || fail 'operation copy dispatch'
if secrets operation-copy "$id" extra; then fail 'operation copy accepted a path or recipient'; fi
echo 'rotation key import and sync guards passed'

printf '#!/usr/bin/env bash\n[[ $1 == -r && $# == 2 ]] && cat\n' >"$work/bin/age"
chmod +x "$work/bin/age"
mkdir -p "$work/secrets/staging/$id" "$work/secrets/archive"
printf synthetic | tee "$work/secrets/staging/$id/totp-key" "$work/secrets/archive/retired" "$work/pgbackrest.conf" >"$work/secrets/view-pass-key"
secrets age-copy "age1$(printf 'q%.0s' {1..58})" | tar -tf - >"$work/copied" || fail 'age copy refused'
for name in secrets/totp-key-b secrets/archive/retired pgbackrest.conf; do grep -qxF "${work#/}/$name" "$work/copied" || fail "age copy lacks $name"; done
! grep -qE 'staging|view-pass-key' "$work/copied" || fail 'age copy holds a staged or view-pass key'
rm -f "$release" "$work/secrets/view-pass-key"
secrets generate || fail 'generation on a rebuilt host refused'
[[ -s $work/secrets/view-pass-key && $(<"$work/secrets/view-pass-key") != synthetic ]] || fail 'a rebuilt host has no fresh view-pass key'
echo 'age copy and view-pass key custody passed'
