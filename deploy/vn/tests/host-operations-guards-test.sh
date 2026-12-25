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
sed "s|/srv/data/host-operations|$work/operations|g" "$here/scripts/fence.sh" >"$work/lib/fence.sh"
fence() { FENCE_SAFETY_LIB=$work/lib/safety.sh bash "$work/lib/fence.sh" "$@" >/dev/null 2>&1; }
fence init || fail init
floor=$(sed -n 's/^floor_tag=//p' "$here/scripts/fence.sh")
number=$(sed -n 's/^floor_release=//p' "$here/scripts/fence.sh")
marker=$work/operations/key-change.json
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
sed -e "s|^dir=.*|dir=$work/secrets|" -e "s|/var/lib/aboutme/release.json|$release|" -e "s|/usr/local/lib/aboutme/operation-run.sh|$work/lib/operation-run.sh|" \
  -e "s|== \"0 \$2\"|== \"$uid \$2\"|" "$here/scripts/secrets-host.sh" >"$work/lib/secrets-host.sh"
chmod 0700 "$work/secrets"
secrets() { bash "$work/lib/secrets-host.sh" "$@" 2>/dev/null; }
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
