#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail() { printf 'server unit: %s\n' "$*" >&2; exit 1; }
host=$root/deploy/vn/scripts/deploy-host.sh
helpers=(flags_refuse flags_file_hash record_served_flags release_number release_read flags_json flag server_secrets native_app_check flags_values_check flags_check flags_preflight
  write_web_env render_unit render_all step_secrets_check step_restore_previous
  cimd_env_mcp_flag cimd_effective_mcp_flag)
{
  grep -E '^fence_epoch[a-z_]*=[0-9]+$' "$host"
  sed -n "/^release_shape='/,/end'\$/p" "$host"
  for helper in "${helpers[@]}"; do
    sed -n "/^$helper() {/,/^}/p" "$host"
  done
} | sed -e "s|/etc/aboutme/flags.env|$work/flags.env|g" -e "s|/etc/aboutme/web-flags.env|$work/web-flags.env|g" >"$work/deploy-functions"
[[ $(grep -c '^fence_epoch' "$work/deploy-functions") == 4 ]] || fail 'the release fence epochs are missing'
[[ $(grep -c '^[a-z_]*() {$' "$work/deploy-functions") == "${#helpers[@]}" ]] ||
  fail 'a deploy-host.sh helper is missing'
sed -n '/^imported=(/,/)$/p; /^replaceable=(/,/)$/p; /^podman_names=(/,/)$/p
  /^member() {/,/^}/p; /^store() {/,/^}/p; /^cmd_import() {/,/^}/p; /^cmd_podman_sync() {/,/^}/p' \
  "$root/deploy/vn/scripts/secrets-host.sh" >"$work/secrets-functions"
# shellcheck source=/dev/null
source "$work/deploy-functions"
# shellcheck source=/dev/null
source "$work/secrets-functions"

say() { printf 'deploy-host: %s\n' "$*" >&2; }
die() { say "$*"; exit 1; }
fence_stub() {
  case $1 in
    read) printf '{"minimum_release":%s}\n' "${fence_minimum:-0}" ;;
    check) ;;
    *) return 1 ;;
  esac
}
aboutme_edge_transition() { printf '%s\n' "$*" >>"$work/effects"; }
write_release_json() { printf 'release state\n' >>"$work/effects"; }
podman() {
  printf '%s\n' "$*" >>"$work/podman-calls"
  [[ $1 == secret ]] || return 125
  case $2:$# in
    exists:3)
      [[ ! -e $work/podman-broken ]] || return 125
      if grep -qxF -- "$3" "$work/secrets"; then return 0; fi
      return 1
      ;;
    create:4 | rm:3) ;;
    *) return 125 ;;
  esac
}
attempt() {
  local out=$1
  shift
  set +e
  (set -e; "$@") >"$out" 2>&1
  status=$?
  set -e
}

# shellcheck disable=SC2034
database_change() { printf 'marker %s\n' "$*" >>"$work/effects"; }
state=$work/state
mkdir "$state"
# shellcheck disable=SC2034
templates=$root/deploy/vn/host/quadlet fence=fence_stub flags='{}' secrets_block='' tag=v0.9.0
cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
{
  sed -n 's/^Secret=\([^,]*\),.*/\1/p' "$templates"/*.container.in
  echo totp-key-a
} | sort -u >"$work/base-secrets"
digest=$(printf '%064d' 0)
server=ghcr.io/dannyota/aboutme-server@sha256:$digest
web=ghcr.io/dannyota/aboutme-web@sha256:$digest
caddy=ghcr.io/dannyota/aboutme-caddy@sha256:$digest
totp_line='Secret=totp-key-a,type=env,target=TOTP_ACTIVE_KEY'
id_line='Secret=github-evidence-client-id,type=env,target=GITHUB_EVIDENCE_CLIENT_ID'
secret_line='Secret=github-evidence-client-secret,type=env,target=GITHUB_EVIDENCE_CLIENT_SECRET'

use_secrets() {
  {
    cat "$work/base-secrets"
    [[ $# == 0 ]] || printf '%s\n' "$@"
  } >"$work/secrets"
}
# shellcheck disable=SC2034
render() {
  units=$work/$1/units
  mkdir -p "$work/$1"
  : >"$work/effects"
  : >"$work/podman-calls"
  attempt "$work/$1/out" render_all v0.9.0 9000 "$server" "$web" "$caddy" "$caddy" v0.9.0 9000
}
expected_server_unit() {
  sed -e 's|@RELEASE_TAG@|v0.9.0|g' -e 's|@RELEASE_NUMBER@|9000|g' -e "s|@SERVER_IMAGE@|$server|g" \
    -e "s|@WEB_IMAGE@|$web|g" -e "s|^@SERVER_SECRETS@$|$1|" "$templates/aboutme-server.container.in"
}

use_secrets
render absent
((status == 0)) || fail "render without evidence secrets failed: $(cat "$work/absent/out")"
expected_server_unit "$totp_line" >"$work/absent/expected"
cmp -s "$work/absent/expected" "$work/absent/units/aboutme-server.container" ||
  fail 'the server unit without evidence secrets is not the template with only the TOTP secret'

use_secrets github-evidence-client-id github-evidence-client-secret
render present
((status == 0)) || fail "render with both evidence secrets failed: $(cat "$work/present/out")"
expected_server_unit "$totp_line\n$id_line\n$secret_line" >"$work/present/expected"
cmp -s "$work/present/expected" "$work/present/units/aboutme-server.container" ||
  fail 'the server unit lacks the exact GitHub evidence secret lines'
[[ $(cat "$work/podman-calls") == $'secret exists github-evidence-client-id\nsecret exists github-evidence-client-secret' ]] ||
  fail "render made unexpected Podman calls: $(cat "$work/podman-calls")"
grep -qxF 'timeout --kill-after=1s 10 systemctl daemon-reload' "$work/effects" ||
  fail 'render with both evidence secrets did not reload units'
[[ $(cd "$work/absent/units" && ls) == "$(cd "$work/present/units" && ls)" ]] ||
  fail 'evidence secrets changed the rendered unit set'
for unit in "$work/absent/units"/*; do
  [[ ${unit##*/} == aboutme-server.container ]] || cmp -s "$unit" "$work/present/units/${unit##*/}" ||
    fail "evidence secrets changed ${unit##*/}"
done

for unit in "$work/absent/units/aboutme-server.container" "$work/present/units/aboutme-server.container"; do
  [[ $(grep -c '^Ulimit=' "$unit") == 1 ]] || fail 'the server unit must set exactly one Ulimit'
  [[ $(awk '/^\[/ { section = $0 } $0 == "Ulimit=core=0:0" { print section }' "$unit") == '[Container]' ]] ||
    fail 'the server unit must turn core dumps off in [Container]'
  [[ $(grep -c '^PodmanArgs=' "$unit") == 1 ]] || fail 'the server unit must set exactly one PodmanArgs'
  [[ $(awk '/^\[/ { section = $0 } /^PodmanArgs=(.* )?--stop-timeout=22( |$)/ { print section }' "$unit") == '[Container]' ]] ||
    fail 'the server unit must give Podman a 22 s stop timeout in [Container]'
  [[ $(grep -c '^TimeoutStopSec=' "$unit") == 1 ]] || fail 'the server unit must set exactly one TimeoutStopSec'
  [[ $(awk '/^\[/ { section = $0 } $0 == "TimeoutStopSec=25s" { print section }' "$unit") == '[Service]' ]] ||
    fail 'the server unit must give systemd a 25 s stop timeout in [Service]'
  if grep -q '^StopTimeout=' "$unit"; then fail 'Podman 4.9 rejects the Quadlet StopTimeout key'; fi
done
sed "s|/etc/aboutme/|$work/guard-|g" "$work/present/units/aboutme-server.container" >"$work/guard.container"
cp "$root/deploy/vn/host/env/server.env" "$work/guard-server.env"
cp "$work/flags.env" "$work/guard-flags.env"
printf 'SMTP_HOST=smtp.example\n' >"$work/guard-smtp.env"
[[ $(cimd_effective_mcp_flag "$work/guard.container") == true ]] ||
  fail 'the MCP rollback guard refused the rendered server unit'

for name in github-evidence-client-id github-evidence-client-secret; do
  case $name in
    github-evidence-client-id) missing=github-evidence-client-secret ;;
    *) missing=github-evidence-client-id ;;
  esac
  message="deploy-host: Podman secret $missing is missing; GitHub evidence needs both its secrets or neither"
  use_secrets "$name"
  render "only-$name"
  ((status != 0)) || fail "render accepted only $name"
  grep -qxF "$message" "$work/only-$name/out" || fail "render did not name $missing: $(cat "$work/only-$name/out")"
  [[ ! -e $work/only-$name/units && ! -s $work/effects ]] || fail "only $name wrote a unit or changed a service"
  attempt "$work/only-$name/check" step_secrets_check
  ((status != 0)) || fail "secrets-check accepted only $name"
  grep -qxF "$message" "$work/only-$name/check" || fail "secrets-check did not name $missing"
done

use_secrets github-evidence-client-id github-evidence-client-secret
touch "$work/podman-broken"
render broken
((status != 0)) || fail 'render accepted a failed Podman secret check'
grep -qxF 'deploy-host: could not check Podman secret github-evidence-client-id' "$work/broken/out" ||
  fail "render did not report the failed check: $(cat "$work/broken/out")"
[[ ! -e $work/broken/units && ! -s $work/effects ]] || fail 'a failed Podman check wrote a unit or changed a service'
rm "$work/podman-broken"

for secrets in '' 'github-evidence-client-id github-evidence-client-secret'; do
  # shellcheck disable=SC2086
  use_secrets $secrets
  attempt "$work/check.out" step_secrets_check
  ((status == 0)) || fail "secrets-check refused a whole set: $(cat "$work/check.out")"
  grep -qxF 'deploy-host: every referenced secret exists' "$work/check.out" || fail 'secrets-check did not pass'
done
for kind in missing unreadable; do
  # shellcheck disable=SC2034
  templates=$work/templates-$kind
  [[ $kind == missing ]] || { mkdir "$templates"; ln -s "$work/absent" "$templates/aboutme-server.container.in"; }
  attempt "$work/check.out" step_secrets_check
  ((status != 0)) && grep -qF 'could not read the unit templates' "$work/check.out" ||
    fail "secrets-check passed with $kind templates: $(cat "$work/check.out")"
done
# shellcheck disable=SC2034
templates=$root/deploy/vn/host/quadlet
sed -i 's/^TOTP_ACTIVE_KEY_SLOT=.*/TOTP_ACTIVE_KEY_SLOT=c/' "$work/flags.env"
attempt "$work/check.out" step_secrets_check
((status != 0)) || fail 'secrets-check accepted a malformed TOTP slot'
grep -qxF 'deploy-host: TOTP_ACTIVE_KEY_SLOT must be a or b' "$work/check.out" ||
  fail 'secrets-check did not name the malformed TOTP slot'

# shellcheck disable=SC2034
dir=$work/secret-files
mkdir -m 0700 "$dir"
: >"$work/secrets"
: >"$work/podman-calls"
for name in github-evidence-client-id github-evidence-client-secret; do
  attempt "$work/import.out" cmd_import "$name" < <(printf 'synthetic-%s' "$name")
  ((status == 0)) || fail "secrets.sh cannot import $name: $(cat "$work/import.out")"
  [[ $(stat -c %a "$dir/$name") == 400 ]] || fail "$name is not stored 0400"
  # shellcheck disable=SC2154
  member "$name" "${replaceable[@]}" || fail "$name cannot be rotated"
done
attempt "$work/sync.out" cmd_podman_sync
((status == 0)) || fail "podman-sync failed: $(cat "$work/sync.out")"
for name in github-evidence-client-id github-evidence-client-secret; do
  grep -qxF "secret create $name $dir/$name" "$work/podman-calls" || fail "podman-sync did not create $name"
done

enrol_message='deploy-host: flags.env turns TOTP_ENROLLMENT_ENABLED on'
use_secrets
cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
sed -i 's/^TOTP_ENROLLMENT_ENABLED=.*/TOTP_ENROLLMENT_ENABLED=true/' "$work/flags.env"
# shellcheck disable=SC2034
render_release() {
  units=$work/$1/units
  mkdir -p "$work/$1"
  : >"$work/effects"
  attempt "$work/$1/out" render_all "$2" "$3" "$server" "$web" "$caddy" "$caddy" "$2" "$3"
}
refused() {
  local name=$1 message=$2
  ((status != 0)) || fail "$name: render accepted a flag below its floor"
  grep -qxF "$message" "$work/$name/out" || fail "$name: wrong refusal: $(cat "$work/$name/out")"
  [[ ! -e $work/$name/units && ! -s $work/effects ]] || fail "$name: a refused render wrote a unit or changed a service"
}
fence_minimum=4006
render_release totp-fence v0.4.7 4007
refused totp-fence "$enrol_message while the release fence is below v0.4.7; run deploy.sh --activate first"
fence_minimum=4007
render_release totp-candidate v0.4.6 4006
refused totp-candidate "$enrol_message but the candidate is below v0.4.7"
render_release totp-floor v0.4.7 4007
((status == 0)) || fail "render refused TOTP enrollment at the floor: $(cat "$work/totp-floor/out")"
cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
sed -i 's/^SIGN_IN_TO_VIEW_ENABLED=.*/SIGN_IN_TO_VIEW_ENABLED=true/' "$work/flags.env"
signin_message='deploy-host: flags.env turns SIGN_IN_TO_VIEW_ENABLED on'
fence_minimum=6025
render_release signin-fence v0.6.26 6026
refused signin-fence "$signin_message while the release fence is below v0.6.26; run deploy.sh --activate first"
fence_minimum=6026
render_release signin-candidate v0.6.25 6025
refused signin-candidate "$signin_message but the candidate is below v0.6.26"
render_release signin-floor v0.6.26 6026
((status == 0)) || fail "render refused sign in to view at the floor: $(cat "$work/signin-floor/out")"
unset fence_minimum

cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
sed -i -e 's/^PROVIDER_LOGIN_ENABLED=.*/PROVIDER_LOGIN_ENABLED=google,linkedin/' \
  -e 's/^TOTP_PREVIOUS_KEY_SLOT=.*/TOTP_PREVIOUS_KEY_SLOT=b/' "$work/flags.env"
use_secrets github-evidence-client-id github-evidence-client-secret
render every
((status == 0)) || fail "render with every secret failed: $(cat "$work/every/out")"
secret() { printf 'Secret=%s,type=env,target=%s\n' "$1" "$2"; }
unit_secrets() {
  case $1 in
    aboutme-server.container)
      secret db-app-password PGPASSWORD
      secret auth-email-active-key-id AUTH_EMAIL_ACTIVE_KEY_ID
      secret auth-email-active-key AUTH_EMAIL_ACTIVE_KEY
      secret password-rate-hmac-key PASSWORD_RATE_HMAC_KEY
      secret view-pass-key VIEW_PASS_KEY
      secret media-access-key-id MEDIA_ACCESS_KEY_ID
      secret media-secret-access-key MEDIA_SECRET_ACCESS_KEY
      secret smtp-username SMTP_USERNAME
      secret smtp-password SMTP_PASSWORD
      secret totp-key-a TOTP_ACTIVE_KEY
      secret totp-key-b TOTP_PREVIOUS_KEY
      secret google-client-id GOOGLE_CLIENT_ID
      secret google-client-secret GOOGLE_CLIENT_SECRET
      secret linkedin-client-id LINKEDIN_CLIENT_ID
      secret linkedin-client-secret LINKEDIN_CLIENT_SECRET
      secret github-evidence-client-id GITHUB_EVIDENCE_CLIENT_ID
      secret github-evidence-client-secret GITHUB_EVIDENCE_CLIENT_SECRET
      ;;
    aboutme-caddy.container | aboutme-maintenance.container) secret crowdsec-bouncer-key CROWDSEC_API_KEY ;;
    aboutme-db-setup.container)
      secret db-admin-password PGPASSWORD
      secret db-migrator-password MIGRATOR_PASSWORD
      secret db-app-password APP_PASSWORD
      ;;
    aboutme-migrate.container) secret db-migrator-password PGPASSWORD ;;
    aboutme-web.container) ;;
    *) fail "no secret set is listed for $1" ;;
  esac
}
rendered=$(cd "$work/every/units" && printf '%s\n' *.container)
[[ $rendered == "$(printf 'aboutme-%s.container\n' caddy db-setup maintenance migrate server web)" ]] ||
  fail "unexpected rendered units: $rendered"
for unit in $rendered; do
  [[ $(sed -n '/^Secret=/p' "$work/every/units/$unit" | sort) == "$(unit_secrets "$unit" | sort)" ]] ||
    fail "$unit does not receive exactly its own secrets"
  if grep -q -e '/etc/aboutme/secrets' -e '--secret' "$work/every/units/$unit"; then
    fail "$unit takes a secret outside its Secret= lines"
  fi
done
if grep -q -e 'Secret=' -e '--secret' -e '/etc/aboutme/secrets' "$templates/aboutme-observer.container.in"; then
  fail 'the observer receives a secret'
fi
if grep -rqE 'LoadCredential|SetCredential|--secret|/etc/aboutme/secrets' "$root/deploy/vn/host/etc/systemd"; then
  fail 'a host unit takes a secret directly'
fi

mkdir -p "$work/job/lib" "$work/job/bin"
printf 'MEDIA_BUCKET=synthetic\n' >"$work/job/server.env"
sed -e "s|^lib=.*|lib=$work/job/lib|" -e "s|/etc/aboutme/|$work/job/|g" \
  "$root/deploy/vn/host/job-run.sh" >"$work/job/job-run.sh"
cat >"$work/job/lib/deploy-host.sh" <<'STUB'
#!/usr/bin/env bash
printf '{"release_tag":"v0.9.0","release_number":9000,"server_image":"synthetic-image"}\n'
STUB
printf '#!/usr/bin/env bash\n' >"$work/job/lib/fence.sh"
cat >"$work/job/bin/podman" <<'STUB'
#!/usr/bin/env bash
while (($#)); do
  [[ $1 != --secret* ]] || { [[ $1 == --secret ]] && printf '%s\n' "$2" || printf '%s\n' "$1"; }
  shift
done
STUB
chmod +x "$work/job/lib/"*.sh "$work/job/bin/podman"
job_secrets=$(printf '%s,type=env,target=%s\n' db-app-password PGPASSWORD \
  media-access-key-id MEDIA_ACCESS_KEY_ID media-secret-access-key MEDIA_SECRET_ACCESS_KEY)
for job in idempotency-expiry-sweep media-deletion-sweep privacy-retention-sweep media-orphan-sweep; do
  got=$(PATH=$work/job/bin:$PATH bash "$work/job/job-run.sh" --locked "$job") || fail "$job did not run"
  [[ $got == "$job_secrets" ]] || fail "$job does not receive exactly its own secrets"
done

cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
flag_check() {
  local floor_now=$1 candidate=$2
  shift 2
  # shellcheck disable=SC2034
  flags=$(flags_json | jq -c 'reduce $ARGS.positional[] as $p (.; . + {($p|split("=")[0]): ($p|split("=")[1])})' --args "$@")
  fence_stub() { printf '{"minimum_release":%s}\n' "$floor_now"; }
  attempt "$work/flags.out" flags_check "$candidate"
}
flag_check 0 9000
((status == 0)) || fail "the example flags were refused: $(cat "$work/flags.out")"
flag_check 10007 10007 CHANGE_REVIEW_ENABLED=true
((status == 0)) || fail "change review was refused at its floor: $(cat "$work/flags.out")"
for floors in '10006 10007' '10007 10006'; do
  # shellcheck disable=SC2086
  flag_check $floors CHANGE_REVIEW_ENABLED=true
  ((status != 0)) && grep -qF v0.10.7 "$work/flags.out" || fail "change review accepted below its floor: $floors"
done
cert=$(printf 'AB:%.0s' {1..31})CD
flag_check 0 9000 NATIVE_APP_ENABLED=true NATIVE_APP_IOS_APP_ID=ABCDE12345.vn.aboutme.app
((status == 0)) || fail "an iOS native app was refused: $(cat "$work/flags.out")"
flag_check 0 9000 NATIVE_APP_ENABLED=true "NATIVE_APP_ANDROID_CERT_SHA256=$cert"
((status == 0)) || fail "an Android native app was refused: $(cat "$work/flags.out")"
for setting in NATIVE_APP_ENABLED=true NATIVE_APP_ENABLED=yes NATIVE_APP_DEV_REDIRECT=true NATIVE_APP_IOS_APP_ID=vn.aboutme.app \
  NATIVE_APP_ANDROID_CERT_SHA256=AB:CD "NATIVE_APP_ANDROID_CERT_SHA256=$cert,$cert" NATIVE_APP_MIN_BUILD_IOS=0 \
  NATIVE_APP_MIN_BUILD_ANDROID=2147483648; do
  flag_check 0 9000 "$setting"
  ((status != 0)) && grep -qE "^deploy-host: .*${setting%%=*}( |\$)" "$work/flags.out" || fail "native app setting accepted or not named: $setting"
  grep -q '^deploy-host: next: correct .*flags.env on the host' "$work/flags.out" || fail "no next step for $setting"
done

web_unit=$work/present/units/aboutme-web.container
[[ $(grep '^EnvironmentFile=' "$web_unit") == $'EnvironmentFile=/etc/aboutme/web.env\nEnvironmentFile=/etc/aboutme/web-flags.env' ]] ||
  fail 'the web unit must load only its own environment and the derived web flags'
[[ $(grep -c '^Environment=' "$web_unit") == 2 ]] || fail 'the web unit gained an inline setting'
use_secrets
for value in absent false true; do
  cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
  case $value in
    absent) sed -i '/^CHANGE_REVIEW_ENABLED=/d' "$work/flags.env" ;;
    true) sed -i 's/^CHANGE_REVIEW_ENABLED=.*/CHANGE_REVIEW_ENABLED=true/' "$work/flags.env" ;;
  esac
  rm -f "$work/web-flags.env"
  fence_stub() { [[ $1 == check ]] || printf '{"minimum_release":10007}\n'; }
  mkdir -p "$work/web-$value"
  # shellcheck disable=SC2034
  units=$work/web-$value/units
  attempt "$work/web-$value/out" render_all v0.10.7 10007 "$server" "$web" "$caddy" "$caddy" v0.10.7 10007
  ((status == 0)) || fail "render with change review $value failed: $(cat "$work/web-$value/out")"
  want=false
  [[ $value != true ]] || want=true
  [[ $(<"$work/web-flags.env") == "CHANGE_REVIEW_ENABLED=$want" && $(stat -c %a "$work/web-flags.env") == 644 ]] ||
    fail "the derived web flag does not match flags.env: $value"
done
rm "$work/web-flags.env"
# shellcheck disable=SC2034
units=$work/web-floor/units
mkdir -p "$work/web-floor"
fence_stub() { [[ $1 == check ]] || printf '{"minimum_release":0}\n'; }
attempt "$work/web-floor/out" render_all v0.10.7 10007 "$server" "$web" "$caddy" "$caddy" v0.10.7 10007
((status != 0)) && [[ ! -e $work/web-flags.env && ! -e $units ]] || fail 'a refused floor still wrote the web flag or a unit'

use_secrets
fence_stub() { [[ $1 == check ]] || printf '{"minimum_release":10007}\n'; }
# shellcheck disable=SC2034
tag=v0.10.7
for setting in NATIVE_APP_MIN_BUILD_IOS=0 NATIVE_APP_ENABLED=yes CHANGE_REVIEW_ENABLED=True CHANGE_REVIEW_ENABLED=yes \
  CHANGE_REVIEW_ENABLED=1 SIGN_IN_TO_VIEW_ENABLED=TRUE PREVIEW_CARD_ENABLED=on PASSWORD_REGISTRATION_ENABLED=0; do
  cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
  sed -i "s|^${setting%%=*}=.*|$setting|" "$work/flags.env"
  grep -qxF "$setting" "$work/flags.env" || fail "fixture lacks $setting"
  : >"$work/effects"
  attempt "$work/check.out" step_secrets_check
  want=${setting%%=*}
  ((status != 0)) && grep -qF "$want" "$work/check.out" || fail "secrets-check accepted $setting"
  [[ ! -s $work/effects ]] || fail "a refused $setting changed a service"
done
cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
sed -i 's/^CHANGE_REVIEW_ENABLED=.*/CHANGE_REVIEW_ENABLED=true/' "$work/flags.env"
attempt "$work/check.out" step_secrets_check
((status == 0)) || fail "secrets-check refused change review at its floor: $(cat "$work/check.out")"
# shellcheck disable=SC2034
tag=v0.10.6
attempt "$work/check.out" step_secrets_check
((status != 0)) && grep -qF v0.10.7 "$work/check.out" || fail 'secrets-check accepted a candidate below a flag floor'

checkpoint() { :; }
cimd_rollback_check() { :; }
previous=$(jq -cn --arg s "$server" --arg w "$web" --arg c "$caddy" '{release_tag:"v0.9.0",release_number:9000,maintenance_tag:"v0.9.0",
  maintenance_number:9000,server_image:$s,web_image:$w,caddy_image:$c,maintenance_image:$c}')
fence_stub() { [[ $1 == check ]] || printf '{"minimum_release":9000}\n'; }
for setting in NATIVE_APP_MIN_BUILD_IOS=0 NATIVE_APP_ENABLED=yes CHANGE_REVIEW_ENABLED=True CHANGE_REVIEW_ENABLED=true; do
  cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
  sed -i "s|^${setting%%=*}=.*|$setting|" "$work/flags.env"
  rm -rf "$work/restored" "$work/web-flags.env"
  mkdir -p "$work/restored"
  # shellcheck disable=SC2034
  units=$work/restored/units
  attempt "$work/restored/out" step_restore_previous "$previous"
  ((status == 0)) || fail "$setting blocked the previous release: $(cat "$work/restored/out")"
  [[ -f $units/aboutme-server.container && $(<"$work/web-flags.env") =~ ^CHANGE_REVIEW_ENABLED=(true|false)$ ]] ||
    fail "the previous release was not rendered with $setting"
done
cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
sed -i 's/^TOTP_ENROLLMENT_ENABLED=.*/TOTP_ENROLLMENT_ENABLED=true/' "$work/flags.env"
fence_stub() { [[ $1 == check ]] || printf '{"minimum_release":0}\n'; }
attempt "$work/restored/out" step_restore_previous "$previous"
((status != 0)) || fail 'restore dropped the floor of a setting the previous release reads'

# shellcheck source=/dev/null
source <(sed -n '/^step_app_up() {/,/^}/p' "$host")
# shellcheck disable=SC2034
state=$work/served-state units=$work/present/units release_json=$work/release.json
mkdir -p "$state"
release_read() { printf '%s\n' "$previous"; }
systemctl() { :; }
sleep() { :; }
active() { :; }
caddy_listeners() { echo 1; }
aboutme_edge_start() { :; }
http_ok() { [[ ! -e $work/not-ready ]]; }
cp "$root/deploy/vn/host/env/flags.env.example" "$work/flags.env"
# shellcheck disable=SC2034
flags=$(flags_json)
write_web_env
[[ $(<"$state/flags.rendered.sha256") == "$(sha256sum "$work/flags.env" | cut -d' ' -f1)" ]] || fail 'a render did not record its flags'
touch "$work/not-ready"
attempt "$work/check.out" step_app_up
((status != 0)) && [[ ! -e $state/flags.served.sha256 ]] || fail 'flags recorded as served by an app that never became ready'
rm "$work/not-ready"
attempt "$work/check.out" step_app_up
((status == 0)) || fail "app-up failed: $(cat "$work/check.out")"
[[ $(<"$state/flags.served.sha256") == "$(sha256sum "$work/flags.env" | cut -d' ' -f1)" && $(stat -c %a "$state/flags.served.sha256") == 644 ]] ||
  fail 'app-up did not record the flags it served'
printf 'SYNTHETIC=1\n' >>"$work/flags.env"
attempt "$work/check.out" step_app_up
((status == 0)) && [[ ! -e $state/flags.served.sha256 ]] && grep -qF 'flags.env is not the rendered one' "$work/check.out" ||
  fail 'app-up recorded an unrendered flags edit as served'
write_web_env
attempt "$work/check.out" step_app_up
((status == 0)) && [[ $(<"$state/flags.served.sha256") == "$(sha256sum "$work/flags.env" | cut -d' ' -f1)" ]] ||
  fail 'a rendered flags edit was not recorded as served'

init=$(sed -n '/^\[\[ \$(id -u) == 0 \]\]/,/^case "\$step:\$#" in$/p' "$host" | sed '1d;$d')
[[ $init == *'secrets_block=""'* ]] || fail 'the deployer argument setup moved'
(
  export restoring=1
  set -- - v0.10.7 status
  eval "$init"
  [[ -z ${restoring:-} ]]
) || fail 'the environment turned on restore mode'
