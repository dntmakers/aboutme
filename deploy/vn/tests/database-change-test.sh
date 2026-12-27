#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
source_vn=${1:-$root/deploy/vn}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
fail() { printf 'database-change-test: %s\n' "$*" >&2; failures=1; }
abort() { printf 'database-change-test: %s\n' "$*" >&2; exit 1; }

export VN_HOST=$work/host VN_REPO=$work/repo VN_TESTS=$root/deploy/vn/tests
uid=$(id -u)
mkdir -p "$work/bin" "$VN_HOST"/{lib/quadlet,units,state,data/host-operations,etc/secrets,run,active,known,timers} "$VN_REPO/deploy/vn" "$VN_REPO/scripts"
chmod 0755 "$VN_HOST/run"
chmod 0700 "$VN_HOST/data/host-operations"
: >"$VN_HOST/data/host-operations/.bundle.lock"
chmod 0600 "$VN_HOST/data/host-operations/.bundle.lock"

rewrite() {
  sed -e "s|/usr/local/lib/aboutme|$VN_HOST/lib|g" -e "s|/etc/containers/systemd|$VN_HOST/units|g" \
    -e "s|/var/lib/aboutme|$VN_HOST/state|g" -e "s|/srv/data|$VN_HOST/data|g" \
    -e "s|/etc/aboutme|$VN_HOST/etc|g" -e "s|/run/aboutme|$VN_HOST/run|g" \
    -e "s/== 0:700/== $uid:700/; s/== 0:600/== $uid:600/" "$1"
}
for script in scripts/fence.sh scripts/deploy-host.sh scripts/deploy-safety.sh scripts/image-prune.sh host/job-run.sh; do
  rewrite "$source_vn/$script" | sed -e "s|\[\[ \$dir == $VN_HOST/state |[[ \$dir == /not-a-host |" >"$VN_HOST/lib/${script##*/}"
done
cat >"$VN_HOST/lib/workload-lock.sh" <<'STUB'
#!/usr/bin/env bash
shift
exec "$@"
STUB
printf '#!/usr/bin/env bash\nexit 0\n' | tee "$VN_HOST/lib/crowdsec-db.sh" >"$VN_HOST/lib/crowdsec-retention-lease-check.sh"
chmod +x "$VN_HOST"/lib/*.sh
for template in "$source_vn"/host/quadlet/*; do rewrite "$template" >"$VN_HOST/lib/quadlet/${template##*/}"; done
cp "$source_vn/host/env/server.env" "$VN_HOST/etc/server.env"
cp "$source_vn/host/env/flags.env.example" "$VN_HOST/etc/flags.env"
: >"$VN_HOST/etc/smtp.env"
printf synthetic >"$VN_HOST/etc/secrets/db-migrator-password"

git init -q "$VN_REPO"
git -C "$VN_REPO" config user.name fixture
git -C "$VN_REPO" config user.email fixture@example.test
git -C "$VN_REPO" config commit.gpgsign false
git -C "$VN_REPO" config tag.gpgsign false
cp -R "$source_vn/scripts" "$VN_REPO/deploy/vn/scripts"
printf 'provenance_verify() { :; }\n' >"$VN_REPO/deploy/vn/scripts/provenance.sh"
cat >"$VN_REPO/scripts/release-eligibility.sh" <<'STUB'
#!/usr/bin/env bash
[[ $1 != --owner ]] || { echo dntmakers; exit; }
git -C "$VN_REPO" rev-parse --verify "$2^{commit}"
STUB
migrations=$VN_REPO/apps/server/migrations
mkdir -p "$migrations" "$VN_REPO/packages/schema"
printf '{"acceptedVersions":[1]}\n' >"$VN_REPO/packages/schema/released-versions.json"
release() {
  local tag=$1 number
  shift
  rm -f "$migrations"/*.sql
  for number in "$@"; do printf 'SELECT %s;\n' "$number" >"$migrations/$(printf '%05d' "$number")_step.sql"; done
  git -C "$VN_REPO" add .
  git -C "$VN_REPO" commit -q --allow-empty -m "$tag"
  git -C "$VN_REPO" tag "$tag"
  (IFS=,; printf '%s\n' "$*") >"$VN_HOST/known/$tag"
}
release v0.10.1 1 2
release v0.10.2 1 2 3
release v0.10.3 1 2 3 4
release v0.10.4 1 2

stub() { { printf '#!/usr/bin/env bash\nset -euo pipefail\n'; cat; } >"$work/bin/$1"; chmod +x "$work/bin/$1"; }
stub id <<<'if [[ ${1-} == -u ]]; then echo 0; else exec /usr/bin/id "$@"; fi'
stub sleep <<<':'
stub logger <<<':'
stub pgrep <<<'exit 1'
stub mountpoint <<<':'
stub runuser <<<':'
stub cscli <<<'case $* in *add*) touch "$VN_HOST/banned" ;; *) rm -f "$VN_HOST/banned" ;; esac'
REAL_SYNC=$(command -v sync)
export REAL_SYNC
stub sync <<'STUB'
[[ -z ${FAIL_SYNC:-} || $* != *$FAIL_SYNC* ]] || exit 1
exec "$REAL_SYNC" "$@"
STUB
stub podman <<'STUB'
case $* in
  pull*) ;;
  'image inspect'*) echo linux/amd64 ;;
  'secret exists'*) ;;
  'container exists'*) exit 1 ;;
  run*)
    [[ $* =~ DEPLOY_RELEASE_TAG=(v[0-9.]+) ]]
    "$VN_HOST/serve" job "${BASH_REMATCH[1]}" ;;
  *) exit 125 ;;
esac
STUB
cat >"$VN_HOST/serve" <<'STUB'
#!/usr/bin/env bash
[[ $1 != aboutme-maintenance ]] || exit 0
printf '%s %s\n' "$1" "$2" >>"$VN_HOST/served"
[[ $(<"$VN_HOST/known/$2") == "$(<"$VN_HOST/db")" ]] ||
  printf '%s of %s on a database that holds %s\n' "$1" "$2" "$(<"$VN_HOST/db")" >>"$VN_HOST/misfits"
STUB
chmod +x "$VN_HOST/serve"
stub psql <<'STUB'
sql=${!#}
db=$(<"$VN_HOST/db")
case $sql in
  *to_regclass*) [[ -n $db ]] && echo t || echo f ;;
  *'coalesce(max(id)'*) [[ -n $db ]] || exit 1; echo "${db##*,}:${db##*,}" ;;
  *'AS latest'*) echo "$db" ;;
  *pg_attribute*) [[ -z $db ]] || echo public.resumes ;;
  *'FROM public.resumes'*) echo 1 ;;
  *oauth_clients*) echo f ;;
  *) exit 1 ;;
esac
STUB
stub ss <<'STUB'
if [[ -e $VN_HOST/active/aboutme-caddy || -e $VN_HOST/active/aboutme-maintenance ]]; then echo 'LISTEN users:(("caddy",pid=1))'; fi
STUB
stub systemctl <<'STUB'
state_of() {
  local unit=${1%.service}
  if [[ -e $VN_HOST/active/$unit ]]; then echo active
  elif [[ -e $VN_HOST/retrying/$unit ]]; then echo activating
  else echo inactive; fi
}
start() {
  local unit=${1%.service} file line path tag
  file=$VN_HOST/units/$unit.container
  if [[ $unit == aboutme-job@* ]]; then "$VN_HOST/lib/job-run.sh" "${unit#aboutme-job@}"; return; fi
  [[ $unit != *.timer ]] || { touch "$VN_HOST/active/$unit"; return; }
  [[ -f $file ]] || return 5
  while IFS= read -r line; do
    path=${line#*=!}
    case $line in
      ConditionPathExists=*) [[ ! -e $path ]] || return 0 ;;
      ConditionPathIsSymbolicLink=*) [[ ! -L $path ]] || return 0 ;;
    esac
  done < <(grep '^Condition' "$file")
  while IFS= read -r line; do
    ${line#ExecStartPre=} >>"$VN_HOST/journal" 2>&1 && continue
    if grep -qx Restart=on-failure "$file"; then mkdir -p "$VN_HOST/retrying"; touch "$VN_HOST/retrying/$unit"; fi
    return 1
  done < <(grep '^ExecStartPre=' "$file")
  tag=$(sed -n 's/^Environment=DEPLOY_RELEASE_TAG=//p' "$file")
  case $unit in
    aboutme-db-setup) [[ -s $VN_HOST/db ]] || : >"$VN_HOST/db" ;;
    aboutme-migrate)
      touch "$VN_HOST/migrating"
      case $(cat "$VN_HOST/migrate" 2>/dev/null) in
        fail) return 1 ;;
        partial) echo "$(<"$VN_HOST/db"),3" >"$VN_HOST/db"; return 1 ;;
      esac
      cp "$VN_HOST/known/$tag" "$VN_HOST/db" ;;
    *) "$VN_HOST/serve" "$unit" "$tag"; touch "$VN_HOST/active/$unit" ;;
  esac
}
stop() { rm -f "$VN_HOST/active/${1%.service}" "$VN_HOST/retrying/${1%.service}"; }
verb=$1
shift
case $verb in
  is-active) [[ $(state_of "$2") == active ]] ;;
  daemon-reload) ;;
  enable) for unit in "${@:2}"; do touch "$VN_HOST/timers/$unit"; start "$unit"; done ;;
  start) for unit in "$@"; do start "$unit"; done ;;
  stop) for unit in "$@"; do stop "$unit"; done ;;
  restart) stop "$1"; start "$1" ;;
  list-units) ;;
  show)
    unit=${!#}
    case $* in
      *'-p Result'*) echo success ;;
      *'-p ActiveState --value'*) state_of "$unit" ;;
      *MainPID*)
        printf 'ActiveState=%s\nJob=\nMainPID=%s\nControlPID=0\n' "$(state_of "$unit")" "$([[ $(state_of "$unit") == active ]] && echo 1 || echo 0)" ;;
      *) printf 'ActiveState=%s\nJob=\n' "$(state_of "$unit")" ;;
    esac ;;
  *) echo "unexpected systemctl $verb" >&2; exit 2 ;;
esac
STUB
stub curl <<'STUB'
args=" $* "
code=000 body=''
digest=sha256:$(printf '%064d' 7)
case $args in
  *--limit-rate*) exit 0 ;;
  *ghcr.io/token*) echo '{"token":"synthetic"}'; exit ;;
  *aboutme-observer/manifests*) printf 404; exit ;;
  *ghcr.io/v2*-fsSI* | *-fsSI*ghcr.io/v2*) printf 'docker-content-digest: %s\r\n' "$digest"; exit ;;
  *ghcr.io/v2*) printf '{"manifests":[{"digest":"%s","platform":{"os":"linux","architecture":"amd64"}}]}\n' "$digest"; exit ;;
  *127.0.0.1:3000*) [[ -e $VN_HOST/active/aboutme-web ]]; exit ;;
  *127.0.0.1:8080*) [[ -e $VN_HOST/active/aboutme-server ]]; exit ;;
esac
if [[ -e $VN_HOST/active/aboutme-maintenance ]]; then code=503 body='<!-- aboutme:maintenance -->'
elif [[ -e $VN_HOST/active/aboutme-caddy ]]; then
  code=200
  [[ ! -e $VN_HOST/banned ]] || code=403
fi
[[ -z ${MAINTENANCE_UNSEEN:-} || $code != 503 ]] || code=200
if [[ $args == *-fsSI* ]]; then
  [[ -n ${SMOKE_FAIL:-} ]] || printf 'strict-transport-security: max-age=1\r\n'
  printf 'x-content-type-options: nosniff\r\n'
  exit
fi
[[ $args != *'\n%{http_code}'* ]] || printf '%s\n' "$body"
printf '%s' "$code"
[[ $code != 000 ]] || exit 7
STUB
stub ssh <<'STUB'
[[ $* != *' -O exit '* ]] || exit 0
while [[ $1 != *@* ]]; do shift; done
shift
command=$*
printf '%s\n' "$command" >>"$VN_HOST/commands"
[[ ! -e $VN_HOST/laptop-gone ]] || exit 255
if [[ -n ${SSH_FAIL:-} && $command =~ $SSH_FAIL ]]; then exit 255; fi
case $command in
  'sha256sum '*) sha256sum "$VN_REPO/deploy/vn/scripts/${command##*/}" ;;
  *SSH_CLIENT*) printf 198.51.100.10 ;;
  *'ss -Htn'*) echo 1 ;;
  *'podman exec aboutme-caddy'*) echo 10s ;;
  'sudo '*)
    command=${command#sudo }
    rc=0
    bash -c "${command//\/usr\/local\/lib\/aboutme/$VN_HOST/lib}" || rc=$?
    if [[ -n ${LAPTOP_GONE:-} && $command =~ $LAPTOP_GONE ]]; then touch "$VN_HOST/laptop-gone"; exit 255; fi
    exit "$rc" ;;
  *) echo "unexpected ssh command: $command" >&2; exit 2 ;;
esac
STUB

export PATH=$work/bin:$PATH DEPLOY_HOST=vn.example.test DEPLOY_SITE=https://vn.example.test
unset SSH_PORT FENCE_DIR FENCE_SAFETY_LIB
fence=$VN_HOST/lib/fence.sh
marker=$VN_HOST/state/database-change.json
"$fence" init 2>/dev/null
: >"$VN_HOST/db"
: >"$VN_HOST/served"

deploy() {
  local want=$1
  shift
  rm -f "$VN_HOST/laptop-gone"
  : >"$VN_HOST/commands"
  status=0
  bash "$VN_REPO/deploy/vn/scripts/deploy.sh" "$@" >"$work/out" 2>&1 || status=$?
  case $want in
    pass) ((status == 0)) || fail "$label: deploy $* failed: $(tail -n 5 "$work/out")" ;;
    refuse) ((status != 0)) || fail "$label: deploy $* passed" ;;
  esac
}
migrate_will() { printf '%s\n' "$1" >"$VN_HOST/migrate"; }
is_active() { [[ -e $VN_HOST/active/$1 ]]; }
served_release() { sed -n 's/^Environment=DEPLOY_RELEASE_TAG=//p' "$VN_HOST/units/aboutme-server.container"; }
boot() {
  local unit
  rm -rf "${VN_HOST:?}/active" "${VN_HOST:?}/retrying" "${VN_HOST:?}/run"
  mkdir -m 0755 "$VN_HOST/active" "$VN_HOST/run"
  for unit in aboutme-web aboutme-server aboutme-caddy aboutme-maintenance; do
    ! grep -qx WantedBy=multi-user.target "$VN_HOST/units/$unit.container" || systemctl start "$unit" || true
  done
  for unit in "$VN_HOST"/timers/*; do
    unit=${unit##*/aboutme-job-}
    systemctl start "aboutme-job@${unit%.timer}.service" >/dev/null 2>&1 || true
  done
}
no_misfit() {
  [[ ! -e $VN_HOST/misfits ]] || { fail "$label: served $(sort -u "$VN_HOST/misfits" | paste -sd '; ' -)"; rm "$VN_HOST/misfits"; }
}
lock_free() { jq -e '.operation_id == null' "$VN_HOST/state/fence.json" >/dev/null || fail "$label: kept the operation lock"; }
serving() {
  no_misfit
  is_active aboutme-server && is_active aboutme-caddy && is_active aboutme-web && ! is_active aboutme-maintenance ||
    fail "$label: the site does not serve"
  [[ $(served_release) == "$1" ]] || fail "$label: serves $(served_release), not $1"
  [[ ! -e $marker ]] || fail "$label: the marker remains"
}
stopped() {
  local unit
  no_misfit
  for unit in "$@"; do
    ! is_active "$unit" || fail "$label: $unit runs"
  done
}
edges_settled() {
  (
    # shellcheck source=/dev/null
    source "$VN_HOST/lib/deploy-safety.sh"
    aboutme_edges_stable
  )
}
stays_stopped() {
  local unit all=(aboutme-server aboutme-caddy aboutme-web)
  stopped aboutme-server aboutme-caddy
  boot
  stopped "${all[@]}"
  edges_settled || fail "$label: a boot left an edge between states, which fails the CrowdSec retention pass"
  ! is_active aboutme-maintenance || fail "$label: a boot started the maintenance page"
  for unit in "${all[@]}" aboutme-job@media-orphan-sweep.service; do
    systemctl start "$unit" >/dev/null 2>&1 || true
  done
  stopped "${all[@]}"
  boot
}
failed_migration() {
  label=$1
  migrate_will "$2"
  deploy refuse v0.10.2
  rm "$VN_HOST/migrate"
  lock_free
  is_active aboutme-maintenance || fail "$label: maintenance is not up"
}

key_marker=$VN_HOST/data/host-operations/key-change.json
number=10001
operation=$("$fence" lock deploy v0.10.1)
other=$(printf 'A%.0s' {1..43})
serving_units=(aboutme-server aboutme-web aboutme-caddy)
for job in "$source_vn"/host/etc/systemd/system/aboutme-job-*.timer; do
  job=${job##*/aboutme-job-}
  serving_units+=("aboutme-job@${job%.timer}")
done
allowed=(aboutme-maintenance postgresql@18-main postgresql@18-main.service aboutme-crowdsec-retention-startup.service
  aboutme-crowdsec-retention.service crowdsec.service crowdsec-firewall-bouncer.service)
migration_units=(aboutme-db-setup aboutme-migrate deploy-host-render)
for path in "$marker" "$key_marker"; do
  for shape in file malformed symlink directory; do
    label="${path##*/} as a $shape"
    case $shape in
      file) printf '{}\n' >"$path" ;;
      malformed) printf '{' >"$path" ;;
      symlink) ln -s "$work/absent" "$path" ;;
      directory) mkdir "$path" ;;
    esac
    for unit in "${serving_units[@]}"; do
      if "$fence" check "$number" "$unit" >/dev/null 2>&1; then fail "$label started $unit"; fi
    done
    for unit in "${allowed[@]}"; do
      "$fence" check "$number" "$unit" >/dev/null 2>&1 || fail "$label blocked $unit"
    done
    for unit in "${migration_units[@]}"; do
      rc=0
      "$fence" check "$number" "$unit" >/dev/null 2>&1 || rc=1
      [[ $path == "$marker" && $rc == 0 || $path == "$key_marker" && $rc == 1 ]] || fail "$label judged $unit wrong"
    done
    rm -rf "$path"
  done
done

label='unit conditions'
conditions() { grep -E "^Condition.*$1\$" "$2" | sed "s|=!.*||" | sort; }
conditional=0
while IFS= read -r file; do
  [[ $(conditions /key-change.json "$file") == "$(conditions /database-change.json "$file")" ]] ||
    fail "${file##*/} has the conditions of one marker and lacks those of the other"
  [[ -z $(conditions /key-change.json "$file") ]] || conditional=$((conditional + 1))
  if grep -qE '^ConditionPath.*(key|database)-change' "$file"; then
    grep -qxF "ConditionPathExists=!/var/lib/aboutme/database-change.json" "$file" &&
      grep -qxF "ConditionPathIsSymbolicLink=!/var/lib/aboutme/database-change.json" "$file" || fail "${file##*/} names another marker"
  fi
done < <(find "$source_vn/host/quadlet" "$source_vn/host/etc/systemd" -type f)
((conditional == 1)) || fail "$conditional units carry marker conditions, not only Caddy"

label='marker ownership'
if "$fence" database-change-start "$other" v0.10.1 2>/dev/null || [[ -e $marker ]]; then fail "$label: another operation set it"; fi
"$fence" database-change-start "$operation" v0.10.1
[[ $("$fence" database-change) == set && $(jq -r .release_tag "$marker") == v0.10.1 ]] || fail "$label: not set"
for verb in clear undo; do
  if "$fence" "database-change-$verb" "$other" 2>/dev/null || [[ ! -e $marker ]]; then fail "$label: another operation used $verb"; fi
done
jq --arg id "$other" '.operation_id=$id' "$marker" >"$work/foreign"
cp "$work/foreign" "$marker"
"$fence" database-change-start "$operation" v0.10.2
cmp -s "$work/foreign" "$marker" || fail "$label: a later deploy took over the marker"
if "$fence" database-change-undo "$operation" 2>/dev/null || [[ ! -e $marker ]]; then fail "$label: a later deploy undid it"; fi
"$fence" release "$operation" 2>/dev/null
if "$fence" lock-for totp_reencrypt v0.10.1 "$other" >/dev/null 2>"$work/err" ||
  ! grep -q '^fence: next: deploy a fixed release' "$work/err"; then
  fail "$label: a key rotation started: $(cat "$work/err")"
fi
rm "$marker"
[[ $("$fence" database-change) == unset ]] || fail "$label: still set"

label='first deploy'
deploy pass v0.10.1 --first-deploy
serving v0.10.1
((failures == 0)) || abort 'the fixture host does not deploy'
boot
serving v0.10.1

failed_migration 'failed migration' fail
grep -qF 'state: a migration or schema-floor raise may have run: maintenance is up and the app stays stopped, also after a reboot; the operation lock is released' "$work/out" &&
  grep -qF 'next: deploy a fixed release, or --rollback to one that fits the database' "$work/out" || fail "$label: $(tail -n 3 "$work/out")"
boot
systemctl start aboutme-maintenance || fail "$label: the operator cannot start the maintenance page"
sed -i '/^Condition.*database-change/d' "$VN_HOST/units/aboutme-caddy.container"
boot
if edges_settled; then fail "$label: Caddy settles without its conditions, so they prove nothing"; fi
sed -e '/^\[Unit\]$/a ConditionPathExists=!'"$marker" -i "$VN_HOST/units/aboutme-caddy.container"
stays_stopped

label='second deploy that fails before its migration'
for case in unseen render check; do
  case $case in
    unseen) MAINTENANCE_UNSEEN=1 deploy refuse v0.10.3 ;;
    render) SSH_FAIL=' render ' deploy refuse v0.10.3 ;;
    check) SSH_FAIL='fence.sh checkpoint|release-json' deploy refuse v0.10.3 ;;
  esac
  lock_free
  stays_stopped
done

label='rollback after a failed migration'
deploy pass --rollback v0.10.1
serving v0.10.1

failed_migration 'half applied migrations' partial
stays_stopped
label='rollback to a release that does not know the applied migration'
deploy refuse --rollback v0.10.1
grep -qF 'does not have: 3' "$work/out" &&
  grep -qF 'state: the app was already stopped by an earlier deploy and stays stopped; the operation lock is released' "$work/out" &&
  grep -qF 'next: deploy a release that has every version named above' "$work/out" || fail "$label: $(tail -n 4 "$work/out")"
stays_stopped
label='fix forward'
deploy pass v0.10.3
serving v0.10.3
boot
serving v0.10.3

label='interrupted before the migration'
echo 1,2 >"$VN_HOST/db"
deploy pass --rollback v0.10.1
LAPTOP_GONE=' render ' deploy refuse v0.10.2
[[ $(<"$VN_HOST/db") == 1,2 ]] || fail "$label: the migration ran"
stays_stopped
"$fence" clear 'the laptop is gone' 2>/dev/null
stays_stopped
deploy pass v0.10.2
serving v0.10.2

label='interrupted after the migration'
LAPTOP_GONE=' migrate ' deploy refuse v0.10.3
boot
serving v0.10.3
"$fence" clear 'the laptop is gone' 2>/dev/null

label='failed smoke check after a migration'
echo 1,2 >"$VN_HOST/db"
deploy pass --rollback v0.10.1
SMOKE_FAIL=1 deploy refuse v0.10.2
lock_free
stays_stopped
label='failed smoke check without a new migration over an earlier failure'
SMOKE_FAIL=1 deploy refuse v0.10.2
lock_free
stays_stopped
deploy pass v0.10.2
serving v0.10.2

label='migration that adds nothing after a failed one'
echo 1,2 >"$VN_HOST/db"
deploy pass --rollback v0.10.1
failed_migration "$label" fail
SMOKE_FAIL=1 deploy refuse v0.10.4
lock_free
stays_stopped
deploy pass --rollback v0.10.1
serving v0.10.1

label='failure before the migration without an earlier one'
MAINTENANCE_UNSEEN=1 deploy refuse v0.10.2
lock_free
serving v0.10.1
SSH_FAIL=' migration-state ' LAPTOP_GONE='' FAIL_SYNC='' deploy pass v0.10.4
serving v0.10.4
label='rollback past the database'
deploy refuse --rollback v0.10.3
grep -qF 'state: the running release was not touched; the operation lock is released' "$work/out" &&
  grep -qF 'next: run deploy.sh v0.10.3 without --rollback' "$work/out" || fail "$label: $(tail -n 4 "$work/out")"
serving v0.10.4
label='smoke failure with an unchanged database'
SMOKE_FAIL=1 deploy refuse v0.10.1
lock_free
serving v0.10.4
label='failed render'
mv "$VN_HOST/lib/quadlet/aboutme-web.container.in" "$work/saved-template"
printf '@UNKNOWN@\n' >"$VN_HOST/lib/quadlet/aboutme-web.container.in"
SSH_FAIL=' app-up ' deploy refuse v0.10.2
stays_stopped
mv "$work/saved-template" "$VN_HOST/lib/quadlet/aboutme-web.container.in"
"$fence" clear 'the restore failed' 2>/dev/null
deploy pass --rollback v0.10.1
serving v0.10.1

label='marker that cannot be written'
cp -R "$VN_HOST/units" "$work/units-before"
FAIL_SYNC=.database-change deploy refuse v0.10.2
diff -r "$work/units-before" "$VN_HOST/units" >/dev/null || fail "$label: a unit changed"
! compgen -G "$VN_HOST/state/.database-change*" >/dev/null || fail "$label: left a temporary file"
grep -qF 'could not write' "$work/out" || fail "$label: $(cat "$work/out")"
lock_free
serving v0.10.1

((failures == 0)) || exit 1
echo 'a release never served a database that it does not fit'
