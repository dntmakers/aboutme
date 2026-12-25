#!/usr/bin/env bash
set -Eeuo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/aboutme-run-owned.XXXXXX")
trap 'rm -rf "$WORK"' EXIT
fail() { printf 'run-owned-test: %s\n' "$*" >&2; cat "$WORK/out" >&2; exit 1; }
check() {
  local want=$1 rc=0
  shift
  "$@" >"$WORK/out" 2>&1 || rc=$?
  [ "$rc" -eq "$want" ] || fail "exit $rc, want $want"
}
python3 -B - "$ROOT/scripts/lib/run-owned.py" <<'IDENTITY'
import importlib.util
import sys
from unittest.mock import call, patch
spec = importlib.util.spec_from_file_location("watchdog", sys.argv[1])
watchdog = importlib.util.module_from_spec(spec)
spec.loader.exec_module(watchdog)
old = (20, "Mon Oct 26 10:00:00 2026")
new = (20, "Mon Oct 26 10:01:00 2026")
rows = [(20, 1, 99, new[1], "S"), (21, 20, 99, new[1], "S")]
assert not watchdog.members(rows, 10, {old}, None)
assert watchdog.members([(20, 1, 99, old[1], "S")], 10, {old}, None) == {old}
for owned in (False, True):
    assert not watchdog.members([(10, 1, 10, new[1], "S")], 10,
                                set(), (10, old[1]), group_owned=owned)
replacement = (22, new[1])
assert watchdog.members([(22, 1, 10, new[1], "S")], 10,
                        {old}, (10, old[1]), group_owned=True) == {replacement}
for malformed in ("1 0 1", "1 0 1 invalid start time fields here S"):
    with patch.object(watchdog.subprocess, "check_output", return_value=malformed):
        try:
            watchdog.snapshot()
        except ValueError:
            pass
        else:
            raise AssertionError("malformed identity sample accepted")
with patch.object(watchdog, "snapshot", return_value=rows), patch.object(watchdog.os, "kill") as kill:
    watchdog.signal_members({old}, 15)
    kill.assert_not_called()
with patch.object(watchdog, "snapshot", side_effect=[[(20, 1, 10, old[1], "S")], rows]), patch.object(watchdog.os, "kill") as kill:
    watchdog.signal_members({old, (21, old[1])}, 9)
    assert kill.call_args_list == [call(20, 9)]
with patch.object(watchdog.subprocess, "check_output", return_value="10 1 10 Mon Oct 26 10:00:00 2026 S") as observe:
    watchdog.snapshot()
    assert "rss" not in " ".join(observe.call_args.args[0]).lower()
IDENTITY
export RUN_CAPPED_TOTAL_KIB=invalid RUN_CAPPED_RESERVE_KIB=999999999 RUN_CAPPED_REPORT=1
for entry in run-owned run-capped; do
  check 17 bash "$ROOT/scripts/$entry.sh" -- bash -c 'exit 17'
  [[ ! -s $WORK/out ]] || fail 'unexpected memory report'
  check 124 bash "$ROOT/scripts/$entry.sh" --timeout 1 -- sleep 30
  check 0 bash "$ROOT/scripts/$entry.sh" -- python3 -c 'x=bytearray(2*1024*1024)'
done
priority=$(ps -o nice= -p "$$" | tr -d ' ')
check 0 bash "$ROOT/scripts/run-owned.sh" -- bash -c 'ps -o nice= -p "$$"' > /dev/null
[[ $(tr -d '[:space:]' <"$WORK/out") == "$priority" ]] || fail 'priority changed'
for timeout in 0 -1 nan inf bad; do
  check 125 bash "$ROOT/scripts/run-owned.sh" --timeout "$timeout" -- touch "$WORK/started"
  [[ ! -e $WORK/started ]] || fail 'invalid timeout launched a command'
done
check 127 bash "$ROOT/scripts/run-owned.sh" -- "$WORK/missing"
REAL_PS=$(command -v ps)
export REAL_PS
stub_ps() {
  mkdir -p "$WORK/$1"
  printf '#!/usr/bin/env bash\nn=$(($(cat "$0.calls" 2>/dev/null || echo 0) + 1))\necho "$n" >"$0.calls"\n%s\nexec "$REAL_PS" "$@"\n' "$2" >"$WORK/$1/ps"
  chmod 0700 "$WORK/$1/ps"
}
wrapper_error() {
  grep -Fq 'run-owned: wrapper error, not a check failure: ' "$WORK/out" || fail 'no wrapper error'
}
cat >"$WORK/bounded.py" <<'BOUNDED'
import importlib.util
import sys
spec = importlib.util.spec_from_file_location("watchdog", sys.argv.pop(1))
watchdog = importlib.util.module_from_spec(spec)
spec.loader.exec_module(watchdog)
watchdog.SNAPSHOT_SECONDS = 10
sys.exit(watchdog.main())
BOUNDED
bounded=(python3 -B "$WORK/bounded.py" "$ROOT/scripts/lib/run-owned.py")

stub_ps slow '[ "$n" -gt 2 ] || sleep 3'
PATH="$WORK/slow:$PATH" check 17 bash "$ROOT/scripts/run-owned.sh" -- bash -c 'exit 17'

stub_ps hung 'exec sleep 60'
PATH="$WORK/hung:$PATH" check 125 "${bounded[@]}" -- touch "$WORK/unverified"
wrapper_error
[[ ! -e $WORK/unverified ]] || fail 'command launched without verified ownership'

stub_ps stalled '[ "$n" -ne 2 ] || exec sleep 60'
PATH="$WORK/stalled:$PATH" check 126 "${bounded[@]}" -- \
  bash -c 'echo "$$" >"$1"; exec sleep 60' owned "$WORK/owned.pid"
wrapper_error
[[ -s $WORK/owned.pid ]] || fail 'the command never ran'
if kill -0 "$(<"$WORK/owned.pid")" 2>/dev/null; then
  fail 'command survived a stalled inspection'
fi
cat >"$WORK/drain.py" <<'DRAIN'
import importlib.util
import subprocess
import sys
spec = importlib.util.spec_from_file_location("watchdog", sys.argv.pop(1))
watchdog = importlib.util.module_from_spec(spec)
spec.loader.exec_module(watchdog)
snapshot, signal_members = watchdog.snapshot, watchdog.signal_members
state = {"signaled": False, "stalled": False}


def observe():
    if state["signaled"] and not state["stalled"]:
        state["stalled"] = True
        raise subprocess.TimeoutExpired("ps", watchdog.SNAPSHOT_SECONDS)
    return snapshot()


def signal_then_stall(*args):
    signal_members(*args)
    state["signaled"] = True


watchdog.signal_members = signal_then_stall
sys.exit(watchdog.main(observe=observe))
DRAIN
check 126 python3 -B "$WORK/drain.py" "$ROOT/scripts/lib/run-owned.py" -- bash -c 'trap "" TERM; sleep 60 & exit 0'
grep -Fq 'cleanup observation failed: ps did not answer within 30 seconds' "$WORK/out" ||
  fail 'silent cleanup stall'
cat >"$WORK/exited.py" <<'EXITED'
import importlib.util
import os
import subprocess
import sys
spec = importlib.util.spec_from_file_location("watchdog", sys.argv.pop(1))
watchdog = importlib.util.module_from_spec(spec)
spec.loader.exec_module(watchdog)
case = sys.argv.pop(1)
snapshot, launch = watchdog.snapshot, subprocess.Popen
child = None
calls = 0
reaped = 0
stalled = False


def popen(args, **kwargs):
    global child
    if not kwargs.get("start_new_session"):
        return launch(args, **kwargs)
    child = launch(args, **kwargs)
    return child


def observe():
    global calls, reaped, stalled
    calls += 1
    if child is not None and child.returncode is not None:
        reaped += 1
    due = False
    if case == "loop" and calls == 2:
        os.waitid(os.P_PID, child.pid, os.WEXITED | os.WNOWAIT)
        due = True
    if case == "final" and child is not None and child.returncode is not None:
        due = not stalled
    if due:
        stalled = True
        raise subprocess.TimeoutExpired("ps", watchdog.SNAPSHOT_SECONDS)
    return snapshot()


watchdog.subprocess.Popen = popen
status = watchdog.main(observe=observe)
if case == "count":
    print(f"samples after exit: {reaped}")
sys.exit(status)
EXITED
exited=(python3 -B "$WORK/exited.py" "$ROOT/scripts/lib/run-owned.py")
exited_case() {
  case $1 in
  loop | final)
    check 1 "${exited[@]}" "$1" -- bash -c 'exit 1'
    grep -Fq 'run-owned: wrapper error: ' "$WORK/out" || fail "$1: no wrapper error"
    if grep -Fq 'not a check failure' "$WORK/out"; then fail "$1: hid the command failure"; fi
    ;;
  count)
    check 0 "${exited[@]}" count -- bash -c 'sleep 1'
    grep -Fxq 'samples after exit: 1' "$WORK/out" || fail 'extra sample after the group closed'
    ;;
  esac
}
for case in ${EXITED_CASES:-loop final count}; do exited_case "$case"; done
(cd "$WORK" && python3 -B "$ROOT/scripts/test/test_run_owned_lifecycle.py")
printf 'run-owned tests passed\n'
