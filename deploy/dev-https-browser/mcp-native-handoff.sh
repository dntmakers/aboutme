# shellcheck shell=bash
# Sourced by scripts/mcp-owner-workflow.sh for a local run on macOS.

NATIVE=1
# The native runner joins its own process tree and checks the stack after the
# helper returns, so it needs longer than a container removal.
STOP_GRACE=120
BROWSER_STOP_TICKS=120

start_native_browser() {
  "$REPO/scripts/run-owned.sh" --timeout "$RUN_LIMIT_SECONDS" -- \
    "$CONTEXT/run-native.sh" "$CA_INPUT" "$STAGING" "$BROWSER_EVIDENCE" mcp-sdk local \
    "$RUN/browser" "$CREDENTIAL" </dev/null >"$BROWSER_LOG" 2>&1 {ERR_FD}>&- {LOCK_FD}>&- &
  BROWSER_PID=$!
}

# wait_native_ready relays the attended import steps and returns once the
# helper can take a request, so the runner's browser wait starts after them.
wait_native_ready() {
  local deadline=$1 relayed=0 alive status refusal
  local -a lines=()
  while :; do
    alive=1
    kill -0 "$BROWSER_PID" 2>/dev/null || alive=0
    mapfile -t lines < <(grep -E '^dev-https-browser: attended: [A-Za-z0-9 .,_/+-]+$' "$BROWSER_LOG" || true)
    while ((relayed < ${#lines[@]})); do
      say "${lines[relayed]#dev-https-browser: }"
      relayed=$((relayed + 1))
    done
    [ ! -f "$RUN/browser/browser-ready" ] || return 0
    [ "$alive" -eq 1 ] && ((SECONDS < deadline)) || break
    sleep 0.2
  done
  report_browser_stage
  refusal=$(grep -E '^dev-https-browser: [A-Za-z -]+$' "$BROWSER_LOG" | tail -n 1 || true)
  [ -z "$refusal" ] || say "browser ${refusal#dev-https-browser: }"
  [ "$alive" -eq 0 ] || fail 'browser helper did not become ready'
  if wait "$BROWSER_PID"; then status=0; else status=$?; fi
  BROWSER_PID=
  fail "browser helper exited with status $status before it was ready"
}
