#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

cd "$(dirname "${BASH_SOURCE[0]}")/../.."
REPO=$(pwd -P)
# shellcheck source=scripts/lib/platform.sh
source "$REPO/scripts/lib/platform.sh"
require_modern_bash || exit 1

PACKAGE=$REPO/deploy/dev-https-browser
PROOF_ROOT=$REPO/.dev/native-proof

fail() {
  printf 'dev-https-browser-install: %s\n' "$*" >&2
  exit 1
}

[ "$(uname -s)" = Darwin ] || fail 'native browsers are for macOS; Linux uses the container runner'
if [ "${1-}" != --locked ]; then
  ensure_dev_ignored || exit 1
  lock=$(local_check_lock_path "$REPO") || exit 1
  exec python3 "$REPO/scripts/lib/local-check.py" "$lock" 0 \
    bash "$REPO/scripts/run-owned.sh" --timeout 1200 -- \
    bash "$PACKAGE/install-native.sh" --locked
fi

[ "$(uname -m)" = arm64 ] || fail 'native browsers require Apple silicon'
[ "$(sysctl -n sysctl.proc_translated 2>/dev/null || true)" != 1 ] ||
  fail 'Rosetta is not supported'
[ ! -e "$REPO/.dev/native-https/run/session" ] ||
  fail 'stop the HTTPS stack first: make dev-https-down'
bash "$REPO/scripts/pre-push.sh" --check-dependencies deploy/dev-https-browser/node_modules ||
  fail 'refusing linked dependencies'
node "$PACKAGE/native-browsers.mjs" runtime "$REPO/.tool-versions"

install -d -m 0700 "$PROOF_ROOT" "$PROOF_ROOT/browsers"
[ ! -L "$PROOF_ROOT" ] && [ ! -L "$PROOF_ROOT/browsers" ] ||
  fail 'the browser directory is a link'
pnpm --dir "$PACKAGE" install --frozen-lockfile --ignore-scripts
export PLAYWRIGHT_BROWSERS_PATH=$PROOF_ROOT/browsers
"$PACKAGE/node_modules/.bin/playwright" install chromium webkit
node "$PACKAGE/native-browsers.mjs" check "$REPO/.tool-versions" >/dev/null
printf 'dev-https-browser-install: PASS\n'
