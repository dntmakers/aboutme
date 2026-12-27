#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
source scripts/lib/platform.sh
work=$(mktemp -d "${TMPDIR:-/tmp}/platform-helpers.XXXXXX")
trap 'if [ -n "${anchor_pid:-}" ]; then kill -KILL -- "-$anchor_pid" 2>/dev/null || true; fi; rm -rf -- "$work"' EXIT
real_ps=$(command -v ps)
stall_message='tooling error, not an identity result'

stub() {
  printf '#!/usr/bin/env bash\n%s\n' "$2" >"$work/stall/$1"
  chmod 0700 "$work/stall/$1"
}
stall_setup() {
  rm -rf -- "$work/stall"
  mkdir -p "$work/stall/run" "$work/stall/.dev"
  export PATH="$work/stall:$PATH" REAL_PS=$real_ps
  PLATFORM_PROBE_SECONDS=1
  source scripts/lib/dev-https-identity.sh
  source scripts/lib/dev-https-session.sh
  source scripts/lib/dev-https-caddy.sh
  source scripts/lib/dev-https-preflight.sh
  warn() { printf '%s\n' "$*" >&2; }
  info() { printf '%s\n' "$*"; }
  die() { printf '%s\n' "$*" >&2; exit 1; }
  RUN_DIR=$work/stall/run ROOT=$work/stall SESSION_PID=$$ SESSION_TOKEN=token
  SERVICES=(web)
  declare -gA SESSION_LISTENERS_SEEN=()
  pidfile() { printf '%s/%s.pid' "$RUN_DIR" "$1"; }
  port_of() { printf 20443; }
  validate_session_record() { SESSION_TOKEN=token SESSION_PID=$$; }
  session_command() { printf expected; }
  printf '%s\n' "$$" >"$RUN_DIR/web.pid"
  printf 'launch_token=token\nweb=%s\n' "$$" >"$RUN_DIR/session.children"
}
expect_status() {
  local want=$1 status=0
  shift
  ("$@") >"$work/stall/out" 2>"$work/stall/err" || status=$?
  [ "$status" = "$want" ] || {
    printf '%s returned %s, want %s\n' "$*" "$status" "$want" >&2
    cat "$work/stall/out" "$work/stall/err" >&2
    exit 1
  }
}
expect_error() {
  grep -Fq "$1" "$work/stall/err" || {
    printf 'missing on stderr: %s\n' "$1" >&2
    cat "$work/stall/err" >&2
    exit 1
  }
}
reject_error() {
  if grep -Fq "$1" "$work/stall/err"; then
    printf 'unwanted on stderr: %s\n' "$1" >&2
    exit 1
  fi
}

listener_stall() (
  stall_setup
  stub uname "echo $1"
  stub "$2" 'exec sleep 60'
  expect_status 3 platform_listener_pids 20443
  [ ! -s "$work/stall/out" ]
  expect_error "$stall_message: $2 did not answer within 1 seconds"
)
listener_slow() (
  stall_setup
  PLATFORM_PROBE_SECONDS=30
  stub uname "echo $1"
  stub "$2" "sleep 3; printf '%b' '$3'"
  expect_status 0 platform_listener_pids 20443
  [ "$(<"$work/stall/out")" = 123 ]
)
stall_ss() { listener_stall Linux ss; }
stall_lsof() { listener_stall Darwin lsof; }
stall_slow_ss() { listener_slow Linux ss 'LISTEN 0 4096 127.0.0.1:20443 0.0.0.0:* users:(("node",pid=123,fd=8))\n'; }
stall_slow_lsof() { listener_slow Darwin lsof 'p123\nn127.0.0.1:20443\n'; }
stall_port_absent() (
  stall_setup
  stub uname 'echo Darwin'
  stub lsof 'exec sleep 60'
  expect_status 1 require_port_absent 20443 'port is in use'
  expect_error "$stall_message"
  expect_error 'listener probe for port 20443 failed'
  reject_error 'port is in use'
)
stall_port_present() (
  stall_setup
  stub uname 'echo Darwin'
  stub lsof 'exec sleep 60'
  expect_status 1 require_port_listening 20443 'port is free'
  expect_error "$stall_message"
  expect_error 'listener probe for port 20443 failed'
  reject_error 'port is free'
)
stall_service_listeners() (
  stall_setup
  stub uname 'echo Darwin'
  stub lsof 'exec sleep 60'
  service_pid() { printf '%s' "$$"; }
  expect_status 3 validate_service_listeners web 1
  expect_error "$stall_message"
)
stall_snapshot() (
  stall_setup
  stub ps 'exec sleep 60'
  expect_status 3 platform_process_snapshot "$$"
  expect_error "$stall_message: ps did not answer within 1 seconds"
)
stall_group() (
  stall_setup
  stub ps 'exec sleep 60'
  expect_status 3 platform_group_members "$$"
  expect_error "$stall_message: ps did not answer within 1 seconds"
)
stall_slow_snapshot() (
  stall_setup
  PLATFORM_PROBE_SECONDS=30
  stub ps 'sleep 3; exec "$REAL_PS" "$@"'
  expect_status 0 platform_process_snapshot "$$"
  expect_status 0 platform_group_members "$("$REAL_PS" -o pgid= -p "$$" | tr -d ' ')"
)
stall_anchor() (
  stall_setup
  stub ps 'exec sleep 60'
  expect_status 3 service_pid web
  expect_error "$stall_message"
)
stall_child() (
  stall_setup
  stub ps 'exec sleep 60'
  validate_session_anchor() { :; }
  expect_status 3 service_pid web
  expect_error "$stall_message"
)
exited_child() (
  stall_setup
  stub ps 'exit 1'
  validate_session_anchor() { :; }
  expect_status 2 service_pid web
  reject_error "$stall_message"
)
stall_exited_child() { exited_child; }
stall_status() (
  stall_setup
  stub ps 'exec sleep 60'
  source <(sed -n '/^cmd_status() {$/,/^}$/p' scripts/dev-https.sh)
  BASH_BIN=$BASH EXPORTED_ROOT=$work/stall/root CADDYFILE_GEN=$work/stall/caddy
  load_source_digests() { :; }
  validate_state_path_integrity() { :; }
  session_health() { return 1; }
  validate_service_listeners() { return 1; }
  generate_caddyfile() { return 1; }
  validate_effective_config() { return 1; }
  expect_status 1 cmd_status
  grep -Eq "^web +$$ +UNVERIFIED " "$work/stall/out" || { cat "$work/stall/out" >&2; exit 1; }
  expect_error "$stall_message"
)
stall_preflight() (
  stall_setup
  stub ps 'exec sleep 60'
  printf '%s\n' "$$" >"$ROOT/.dev/server.pid"
  expect_status 1 normal_native_active_or_report
  expect_error "$stall_message"
  expect_error 'ownership was not verified'
)
normal_native_active_or_report() (
  if normal_native_active; then exit 0; fi
  echo 'stall read as an inactive stack'
  exit 4
)
stop_with_anchor_status() (
  stall_setup
  platform_group_members() { printf '%s\n' "$$"; }
  eval "validate_session_anchor() { return $1; }"
  expect_status 1 stop_session
  expect_error "$2"
  reject_error "$3"
)
stall_stop() { stop_with_anchor_status 3 'ownership was not verified' mismatched; }
stall_missing_anchor() { stop_with_anchor_status 2 'missing or mismatched anchor' 'not verified'; }

port_probe() (
  local want=$1 tool=$2 body=$3 command
  stall_setup
  mkdir "$work/stall/bin"
  ln -s "$(python3 -c 'import sys; print(sys.executable)')" "$work/stall/bin/python3"
  for command in bash cat grep sleep; do ln -s "$(command -v "$command")" "$work/stall/bin/$command"; done
  stub "$tool" "$body"
  source scripts/lib/platform.sh
  PLATFORM_PROBE_SECONDS=${bound:-30}
  PATH=$work/stall:$work/stall/bin
  expect_status "$want" port_listening 20443
  [ "$want" != 2 ] || expect_error "tooling error, not a port result: $tool ${reason:-failed}"
  [ "$want" = 2 ] || [ ! -s "$work/stall/err" ]
)
stall_port_ss_failed() { port_probe 2 ss 'echo denied >&2; exit 1'; }
stall_port_lsof_stderr() { port_probe 2 lsof 'echo denied >&2; exit 1'; }
stall_port_lsof_code() { port_probe 2 lsof 'exit 9'; }
stall_port_ss_stderr() { port_probe 2 ss 'echo denied >&2; echo "LISTEN 0 4096 127.0.0.1:20443 0.0.0.0:*"'; }
stall_port_ss_stall() { bound=1 reason='did not answer within 1 seconds' port_probe 2 ss 'exec sleep 10'; }
stall_port_lsof_stall() { bound=1 reason='did not answer within 1 seconds' port_probe 2 lsof 'exec sleep 10'; }
stall_port_ss_listening() { port_probe 0 ss 'echo "LISTEN 0 4096 127.0.0.1:20443 0.0.0.0:*"'; }
stall_port_lsof_listening() { port_probe 0 lsof 'echo "node 123 user TCP 127.0.0.1:20443 (LISTEN)"'; }
stall_port_ss_free() { port_probe 1 ss 'exit 0'; }
stall_port_lsof_free() { port_probe 1 lsof 'exit 1'; }

status_setup() {
  stall_setup
  PLATFORM_PROBE_SECONDS=5
  source <(sed -n '/^cmd_status() {$/,/^}$/p' scripts/dev-https.sh)
  BASH_BIN=$BASH EXPORTED_ROOT=$work/stall/root CADDYFILE_GEN=$work/stall/caddy
  load_source_digests() { :; }
  validate_state_path_integrity() { :; }
  generate_caddyfile() { return 1; }
  validate_effective_config() { return 1; }
}
expect_row() {
  grep -Eq "$1" "$work/stall/out" || { cat "$work/stall/out" "$work/stall/err" >&2; exit 1; }
}
expect_unlatched() {
  [ ! -e "$RUN_DIR/session.failed" ] || {
    printf 'a stall latched the session\n' >&2
    exit 1
  }
}
stall_status_ps() (
  status_setup
  platform_validate_anchor() { :; }
  stub ps 'exec sleep 60'
  expect_status 1 cmd_status
  expect_unlatched
  expect_row "^web +$$ +UNVERIFIED +20443 +ERROR"
  expect_error "$stall_message: ps did not answer"
)
stall_status_listener() (
  status_setup
  leader=$(python3 -c 'import os, sys; print(os.getsid(int(sys.argv[1])))' "$$")
  validate_session_record() { SESSION_TOKEN=token SESSION_PID=$leader; }
  platform_validate_anchor() { :; }
  stub uname 'echo Darwin'
  stub ps "echo '$$ $leader $leader $EUID S web'"
  stub lsof 'exec sleep 60'
  expect_status 1 cmd_status
  expect_unlatched
  expect_row "^web +$$ +running +20443 +ERROR"
  expect_error "$stall_message: lsof did not answer"
)
stall_startup() (
  stall_setup
  platform_validate_anchor() { :; }
  validate_service_listeners() { return 3; }
  expect_status 3 session_startup_health
  expect_unlatched
  expect_status 3 session_health
  expect_unlatched
  validate_service_listeners() { return 2; }
  expect_status 1 session_health
  [ -e "$RUN_DIR/session.failed" ]
)
stall_supervisor() (
  stall_setup
  root=$(cd "$work/stall" && pwd -P)
  run=$root/.dev/native-https/run
  mkdir -p "$run"
  cat >"$work/stall/supervisor.sh" <<EOF
source "$PWD/scripts/lib/platform.sh"
source "$PWD/scripts/lib/dev-https-identity.sh"
source "$PWD/scripts/lib/dev-https-session.sh"
pidfile() { printf '%s/%s.pid' "\$RUN_DIR" "\$1"; }
launch_service() { sleep 300 & LAUNCHED_PID=\$!; }
validate_service_listeners() {
  echo sample >>"$root/samples"
  [ -e "$root/lost" ] && return 2
  return 3
}
echo "\$\$" >"$root/anchor"
supervise_session "$root" 00000000000000000000000000000000
EOF
  detach "$BASH" "$work/stall/supervisor.sh" >"$work/stall/supervisor.log" 2>&1 </dev/null
  wait_for_file() {
    local attempt
    for attempt in $(seq 1 600); do
      if eval "$1"; then return 0; fi
      sleep 0.1
    done
    cat "$work/stall/supervisor.log" >&2
    return 1
  }
  trap '[ ! -s "$root/anchor" ] || kill -KILL -- "-$(<"$root/anchor")" 2>/dev/null || true' EXIT
  wait_for_file '[ -e "$run/session.failed" ] || { [ -f "$root/samples" ] && [ "$(wc -l <"$root/samples")" -ge 11 ]; }'
  [ ! -e "$run/session.failed" ] || { printf 'the supervisor latched a stall\n' >&2; exit 1; }
  : >"$root/lost"
  wait_for_file '[ -e "$run/session.failed" ]'
)

wait_setup() {
  stall_setup
  source scripts/lib/dev-https-lifecycle.sh
  service_pid() { printf '%s' "$$"; }
  session_startup_health() { :; }
  notify_proofs() { :; }
  curl() { return 1; }
  EXPORTED_ROOT=$work/stall/root
}
wait_listeners() {
  eval "validate_service_listeners() {
    echo sample >>\"\$work/stall/samples\"
    [ \"\$(wc -l <\"\$work/stall/samples\")\" -ge $1 ] || return 0
    return $2
  }"
  rm -f "$work/stall/samples"
}
stall_wait_http() (
  wait_setup
  wait_listeners 1 3
  expect_status 1 wait_http web unused 5
  expect_unlatched
  wait_listeners 2 3
  expect_status 1 wait_http web unused 5
  expect_unlatched
  wait_listeners 1 2
  expect_status 1 wait_http web unused 5
  [ -e "$RUN_DIR/session.failed" ]
  rm "$RUN_DIR"/session.failed*
  wait_listeners 2 2
  expect_status 1 wait_http web unused 5
  [ -e "$RUN_DIR/session.failed" ]
)
stall_wait_https() (
  wait_setup
  wait_listeners 1 3
  expect_status 1 wait_https unused 5
  expect_unlatched
  wait_listeners 1 2
  expect_status 1 wait_https unused 5
  [ -e "$RUN_DIR/session.failed" ]
)
stall_start_session() (
  stall_setup
  write_service_env() { :; }
  generate_caddyfile() { :; }
  detach() { :; }
  validate_session_anchor() {
    echo attempt >>"$work/stall/attempts"
    return 3
  }
  CADDYFILE_GEN=$work/stall/caddy LOG_DIR=$work/stall BASH_BIN=$BASH
  expect_status 3 start_session
  [ "$(wc -l <"$work/stall/attempts")" -eq 1 ]
)
stall_signal_group() (
  stall_setup
  stub ps 'exec sleep 20'
  platform_validate_anchor() { :; }
  kill() { echo "signalled $*" >&2; }
  expect_status 3 platform_signal_group TERM 999999 ignored
  expect_error "$stall_message: ps did not answer within 1 seconds"
  reject_error signalled
)

stall_cases=(wait_http wait_https start_session signal_group port_ss_stderr port_ss_stall port_lsof_stall status_ps status_listener startup supervisor
  port_ss_failed port_lsof_stderr port_lsof_code port_ss_listening port_lsof_listening
  port_ss_free port_lsof_free ss lsof slow_ss slow_lsof port_absent port_present service_listeners snapshot group
  slow_snapshot anchor child exited_child status preflight stop missing_anchor)
if [ "$#" -gt 0 ]; then
  "stall_$1"
  printf 'platform helper case %s: PASS\n' "$1"
  exit 0
fi
printf abc >"$work/file"
chmod 0600 "$work/file"
mkdir "$work/directory"
chmod 0700 "$work/directory"
ln -s file "$work/link"
[ "$(platform_stat u "$work/file")" = "$(id -u)" ]
[ "$(platform_stat a "$work/file")" = 600 ]
[ "$(platform_stat a "$work/directory")" = 700 ]
[ "$(platform_stat s "$work/file")" = 3 ]
[ "$(platform_stat h "$work/file")" = 1 ]
source <(sed -n '/^browser_stat() {$/,/^}$/p' deploy/dev-https-browser/run.sh)
[ "$(browser_stat u "$work/file")" = "$(id -u)" ]
[ "$(browser_stat a "$work/file")" = 600 ]
[ "$(browser_stat s "$work/file")" = 3 ]
[ "$(browser_stat h "$work/file")" = 1 ]
mkdir "$work/bin"
cat >"$work/bin/uname" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "${LISTENER_OS:-Darwin}"
EOF
cat >"$work/bin/stat" <<'EOF'
#!/usr/bin/env bash
exit 1
EOF
chmod 0700 "$work/bin/uname" "$work/bin/stat"
(
  export PATH="$work/bin:$PATH"
  [ "$(browser_stat u "$work/file")" = "$(id -u)" ]
  [ "$(browser_stat a "$work/file")" = 600 ]
  [ "$(browser_stat s "$work/file")" = 3 ]
  [ "$(browser_stat h "$work/file")" = 1 ]
)
[ "$(platform_realpath "$work/link")" = "$(cd "$work" && pwd -P)/file" ]
[ "$(platform_stat s "$work/link")" = 4 ]
if platform_stat u "$work/missing" 2>/dev/null || platform_realpath "$work/missing" 2>/dev/null; then
  printf '%s\n' 'missing path accepted' >&2
  exit 1
fi
git init -q "$work/main"
git -C "$work/main" -c user.name=Test -c user.email=test@example.invalid commit -q --allow-empty -m fixture
git -C "$work/main" worktree add -q -b fixture "$work/tree"
(
  export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
  exclude=$work/main/.git/info/exclude
  : >"$exclude"
  cd "$work/main"
  ensure_dev_ignored
  [ "$(grep -Fxc '/.dev/' "$exclude")" = 1 ]
  mkdir -p .dev
  : >.dev/probe
  git check-ignore -q -- .dev/probe
  ensure_dev_ignored
  [ "$(grep -Fxc '/.dev/' "$exclude")" = 1 ]
  : >"$exclude"
  cd "$work/tree"
  ensure_dev_ignored
  [ "$(grep -Fxc '/.dev/' "$exclude")" = 1 ]
  mkdir -p .dev
  : >.dev/probe
  git check-ignore -q -- .dev/probe
)
main_real=$(cd "$work/main" && pwd -P)
[ "$(local_check_lock_path "$work/main")" = "$main_real/.dev/locks/local-check.lock" ]
[ "$(local_check_lock_path "$work/tree")" = "$main_real/.dev/locks/local-check.lock" ]
[ "$(cd "$work/tree" && local_check_lock_path)" = "$main_real/.dev/locks/local-check.lock" ]
git init -q --separate-git-dir "$work/separate.git" "$work/separate"
if local_check_lock_path "$work/separate" 2>/dev/null; then
  printf '%s\n' 'unexpected Git layout accepted' >&2
  exit 1
fi
[ "$(platform_sha256sum "$work/file" | awk '{print $1}')" = ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad ]
[ "$(printf abc | platform_sha256sum | awk '{print $1}')" = ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad ]
(
  cd "$work"
  names=('back\slash' $'new\nline' $'carriage\rreturn')
  for name in "${names[@]}"; do
    printf abc >"$name"
  done
  digest=ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad
  printf '\\%s  back\\\\slash\n\\%s  new\\nline\n\\%s  carriage\\rreturn\n' "$digest" "$digest" "$digest" >expected
  platform_sha256sum "${names[@]}" >actual
  if command -v sha256sum >/dev/null && sha256sum --version 2>/dev/null | head -n 1 | grep -q 'GNU coreutils'; then
    sha256sum "${names[@]}" >gnu
    cmp expected gnu
    cmp gnu actual
  else
    cmp expected actual
  fi
)
mkdir "$work/evidence"
for name in 'proof.a space' 'proof.b space' 'proof.c space'; do
  mkdir "$work/evidence/$name"
done
mkdir "$work/unrelated"
ln -s "$work/unrelated" "$work/evidence/proof.link"
python3 - "$work/evidence" <<'PY'
import os, sys
for name in os.listdir(sys.argv[1]):
    path = os.path.join(sys.argv[1], name)
    if not os.path.islink(path):
        os.utime(path, ns=(1000000000, 1000000000))
PY
platform_prune_evidence "$work/evidence" proof 2
[ ! -e "$work/evidence/proof.a space" ]
[ -d "$work/evidence/proof.b space" ] && [ -d "$work/evidence/proof.c space" ]
[ -L "$work/evidence/proof.link" ] && [ -d "$work/unrelated" ]
mkdir "$work/ties"
mkdir "$work/ties/proof.a" "$work/ties/proof.Z"
python3 - "$work/ties" <<'PY'
import os, sys
for name in os.listdir(sys.argv[1]):
    os.utime(os.path.join(sys.argv[1], name), ns=(1000000000, 1000000000))
PY
first=$(printf '1 %s\n' "$work/ties/proof.a" "$work/ties/proof.Z" | LC_ALL=C sort -rn | head -n 1)
survivor=${first##*/}
[ "$survivor" = proof.a ]
LC_ALL=C platform_prune_evidence "$work/ties" proof 1
[ -d "$work/ties/$survivor" ]
[ ! -e "$work/ties/proof.Z" ]
row=$(platform_process_snapshot "$$")
read -r pid ppid pgid uid sid state command <<<"$row"
[ "$pid" = "$$" ] && [ "$uid" = "$EUID" ]
[[ $sid =~ ^[1-9][0-9]*$ && -n $command ]]
for bad in 0 1 -1 invalid; do
  if platform_signal_group TERM "$bad" ignored; then exit 1; fi
done
if platform_signal_group TERM "$pgid" ignored; then
  printf 'signalled own group\n' >&2; exit 1
fi
cat >"$work/bin/lsof" <<'EOF'
#!/usr/bin/env bash
case $LISTENER_CASE in
empty | omitted) exit 1 ;;
hidden) printf 'n[::1]:20443\n' ;;
malformed) printf 'p123\nn127.0.0.1:wrong\n' ;;
error) printf 'inspection denied\n' >&2; exit 1 ;;
*) printf 'p123\nn127.0.0.1:20443\np456\nn[::1]:20443\n' ;;
esac
EOF
chmod 0700 "$work/bin/lsof"
[ "$(PATH="$work/bin:$PATH" LISTENER_CASE=valid platform_listener_pids 20443)" = $'123\n456' ]
for scenario in hidden malformed error; do
  if PATH="$work/bin:$PATH" LISTENER_CASE=$scenario platform_listener_pids 20443; then exit 1; fi
done
status=0
PATH="$work/bin:$PATH" LISTENER_CASE=empty platform_listener_pids 20443 || status=$?
[ "$status" = 1 ]
cat >"$work/bin/ss" <<'EOF'
#!/usr/bin/env bash
case $LISTENER_CASE in
empty) exit 0 ;;
error) printf 'inspection denied\n' >&2; exit 1 ;;
malformed) printf 'malformed\n'; exit 0 ;;
hidden | omitted) printf 'LISTEN 0 4096 [::1]:20443 [::]:*\n'; exit 0 ;;
esac
printf 'LISTEN 0 4096 127.0.0.1:20443 0.0.0.0:* users:(("node",pid=123,fd=8),("node",pid=456,fd=9))\n'
if [ "$LISTENER_CASE" = mixed ]; then
  printf 'LISTEN 0 4096 [::1]:20443 [::]:*\n'
fi
EOF
chmod 0700 "$work/bin/ss"
[ "$(PATH="$work/bin:$PATH" LISTENER_OS=Linux LISTENER_CASE=valid platform_listener_pids 20443)" = $'123\n456' ]
for scenario in hidden omitted mixed malformed error; do
  status=0
  PATH="$work/bin:$PATH" LISTENER_OS=Linux LISTENER_CASE=$scenario platform_listener_pids 20443 || status=$?
  [ "$status" = 2 ] || { printf 'Linux listener %s returned %s, expected busy or unknown\n' "$scenario" "$status" >&2; exit 1; }
done
status=0
PATH="$work/bin:$PATH" LISTENER_OS=Linux LISTENER_CASE=empty platform_listener_pids 20443 || status=$?
[ "$status" = 1 ]
mkdir "$work/fallback"
# A version-manager shim such as pyenv's is a bash script, so the real interpreter is linked (pyenv).
ln -s "$(python3 -c 'import sys; print(sys.executable)')" "$work/fallback/python3"
cat >"$work/anchor with spaces.sh" <<'EOF'
#!/bin/bash
trap 'exit 0' TERM
printf '%s\n' "$$" >"$1"
/bin/sleep 300 &
wait "$!"
EOF
PATH="$work/fallback" detach /bin/bash "$work/anchor with spaces.sh" "$work/anchor.pid" public-token
for _ in $(seq 1 50); do [ -s "$work/anchor.pid" ] && break; sleep 0.02; done
anchor_pid=$(<"$work/anchor.pid")
expected="/bin/bash $work/anchor with spaces.sh $work/anchor.pid public-token"
platform_validate_anchor "$anchor_pid" "$expected"
platform_group_members "$anchor_pid" | grep -Fxq "$anchor_pid"
if platform_signal_group TERM "$anchor_pid" "$expected-other"; then exit 1; fi
kill -0 "$anchor_pid"
cat >"$work/bin/ps" <<'EOF'
#!/usr/bin/env bash
if [ "$1" = -o ]; then exec /bin/ps "$@"; fi
printf '%s\n' "$SNAPSHOT_ROW"
EOF
chmod 0700 "$work/bin/ps"
SNAPSHOT_ROW="$anchor_pid 1 $anchor_pid $EUID S $expected"
export SNAPSHOT_ROW
PATH="$work/bin:$PATH" platform_validate_anchor "$anchor_pid" "$expected"
for SNAPSHOT_ROW in \
  "$anchor_pid 1 $anchor_pid 999999 S $expected" \
  "$anchor_pid 1 $anchor_pid $EUID Z $expected" \
  "$anchor_pid 1 $anchor_pid $EUID S $expected extra" \
  "$anchor_pid 1 $anchor_pid $EUID S" \
  'malformed'; do
  if PATH="$work/bin:$PATH" platform_validate_anchor "$anchor_pid" "$expected"; then exit 1; fi
done
kill -0 "$anchor_pid"
platform_signal_group TERM "$anchor_pid" "$expected"

(
  export PATH="$work/bin:$PATH" GROUP_ANCHOR=$$ GROUP_UID=$EUID
  export GROUP_PS_LOG=$work/group-ps.calls GROUP_PS_CASE=draining GROUP_OS=Darwin
  cat >"$work/bin/uname" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$GROUP_OS"
EOF
  cat >"$work/bin/ps" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$GROUP_PS_LOG"
case $GROUP_PS_CASE in
error) printf 'inspection denied\n' >&2; exit 1 ;;
silent-error) exit 9 ;;
empty) exit 1 ;;
empty-success) exit 0 ;;
absent) printf '1 1\n'; exit 0 ;;
failed-output) printf '%s %s\n' "$GROUP_ANCHOR" "$GROUP_ANCHOR"; exit 1 ;;
malformed) printf 'malformed\n'; exit 0 ;;
duplicate) printf '%s %s\n%s %s\n' "$GROUP_ANCHOR" "$GROUP_ANCHOR" "$GROUP_ANCHOR" "$GROUP_ANCHOR"; exit 0 ;;
foreign) printf '%s 1\n' "$GROUP_ANCHOR"; exit 0 ;;
esac
case " $* " in
*' -axo '*)
  if [[ $* == *pid=,pgid= ]]; then
    printf '900000001 %s\n1 1\n%s %s\n' "$GROUP_ANCHOR" "$GROUP_ANCHOR" "$GROUP_ANCHOR"
  else
    printf '%s 1 %s %s S anchor\n900000001 %s %s %s S exiting-child\n' \
      "$GROUP_ANCHOR" "$GROUP_ANCHOR" "$GROUP_UID" "$GROUP_ANCHOR" "$GROUP_ANCHOR" "$GROUP_UID"
  fi
  ;;
*" -g $GROUP_ANCHOR "*)
  if [[ $* == *pid=,pgid= ]]; then
    printf '%s %s\n' "$GROUP_ANCHOR" "$GROUP_ANCHOR"
  else
    printf '%s\n' "$GROUP_ANCHOR"
  fi
  ;;
*) exit 9 ;;
esac
EOF
  for GROUP_OS in Darwin Linux; do
    : >"$GROUP_PS_LOG"
    members=$(platform_group_members "$GROUP_ANCHOR")
    if [ "$GROUP_OS" = Darwin ]; then
      [ "$members" = "$GROUP_ANCHOR" ]
    else
      [ "$members" = "$(printf '%s\n900000001' "$GROUP_ANCHOR")" ]
    fi
    [ "$(wc -l <"$GROUP_PS_LOG")" -eq 1 ]
    for GROUP_PS_CASE in error silent-error empty-success failed-output malformed duplicate; do
      status=0
      platform_group_members "$GROUP_ANCHOR" || status=$?
      [ "$status" = 2 ]
    done
    GROUP_PS_CASE=empty
    status=0
    members=$(platform_group_members "$GROUP_ANCHOR") || status=$?
    [ -z "$members" ]
    if [ "$GROUP_OS" = Darwin ]; then [ "$status" = 0 ]; else [ "$status" = 2 ]; fi
    if [ "$GROUP_OS" = Linux ]; then
      GROUP_PS_CASE=absent
      members=$(platform_group_members "$GROUP_ANCHOR")
      [ -z "$members" ]
    fi
    GROUP_PS_CASE=draining
  done
  GROUP_OS=Darwin GROUP_PS_CASE=foreign
  status=0
  platform_group_members "$GROUP_ANCHOR" || status=$?
  [ "$status" = 2 ]
  for invalid in 0 1 -1 invalid; do
    : >"$GROUP_PS_LOG"
    status=0
    platform_group_members "$invalid" || status=$?
    [ "$status" = 2 ] && [ ! -s "$GROUP_PS_LOG" ]
  done
)

ln -s "$(command -v bash)" "$work/fallback/bash"
cat >"$work/fallback/uname" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' Linux
EOF
cat >"$work/fallback/ss" <<'EOF'
#!/usr/bin/env bash
if [ "$LISTENER_CASE" = hidden ]; then
  printf 'LISTEN 0 4096 [::1]:20443 [::]:*\n'
else
  printf 'LISTEN 0 4096 127.0.0.1:20443 0.0.0.0:* users:(("node",pid=123,fd=8),("node",pid=456,fd=9))\n'
fi
EOF
chmod 0700 "$work/fallback/ss" "$work/fallback/uname"
[ "$(PATH="$work/fallback" LISTENER_CASE=valid platform_listener_pids 20443)" = $'123\n456' ]
if PATH="$work/fallback" LISTENER_CASE=hidden platform_listener_pids 20443; then exit 1; fi
for name in "${stall_cases[@]}"; do
  "stall_$name"
done
printf '%s\n' 'platform helper tests: PASS'
