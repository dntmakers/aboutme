#!/usr/bin/env bash
set -Eeuo pipefail

# Checks the native runner without a browser, a stack, or an install.
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
ROOT=$(pwd -P)
SOURCE=$ROOT/deploy/dev-https-browser
# shellcheck source=scripts/lib/platform.sh
source "$ROOT/scripts/lib/platform.sh"
# shellcheck source=scripts/lib/dev-https-browser-stage.sh
source "$ROOT/scripts/lib/dev-https-browser-stage.sh"

WORK=$(mktemp -d "${TMPDIR:-/tmp}/aboutme-native-static.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

fail() {
  printf 'native runner static test: %s\n' "$*" >&2
  exit 1
}

expect_refusal() {
  local expected=$1 output
  shift
  if output=$("$@" 2>&1); then fail "accepted: $expected"; fi
  [[ $output == *"$expected"* ]] || fail "wrong diagnostic, wanted: $expected"
}

for file in run-native.sh install-native.sh native-certs.sh native-static-test.sh mcp-native-handoff.sh proof-modes.sh run.sh; do
  bash -n "$SOURCE/$file" || fail "syntax: $file"
done

node --test "$SOURCE/native-static.test.mjs" || fail 'catalogue, evidence or path contract drifted'

mkdir "$WORK/context" "$WORK/staged" "$WORK/staged-again" "$WORK/unpacked"
printf 'b\n' >"$WORK/context/b.ts"
printf 'a\n' >"$WORK/context/a.ts"
printf 'b.ts\na.ts\n' >"$WORK/context/spec-sources.txt"
stage_dev_https_browser_specs "$WORK/context" "$WORK/staged"
first=$(dev_https_browser_archive pack "$WORK/staged" "$WORK/first.tar" b.ts a.ts)
touch -t 200001010000 "$WORK/context/a.ts"
stage_dev_https_browser_specs "$WORK/context" "$WORK/staged-again"
[ "$(dev_https_browser_archive_sha256 "$WORK/staged-again" a.ts b.ts)" = "$first" ] ||
  fail 'the source archive depends on order or file metadata'
expect_refusal 'archive digest differs' \
  dev_https_browser_archive unpack "$WORK/first.tar" "$WORK/unpacked" "${first//?/0}" a.ts b.ts
expect_refusal 'archive entries differ' \
  dev_https_browser_archive unpack "$WORK/first.tar" "$WORK/unpacked" "$first" a.ts
python3 -I - "$WORK/link.tar" <<'PY'
import sys, tarfile
with tarfile.open(sys.argv[1], "w", format=tarfile.USTAR_FORMAT) as tar:
    entry = tarfile.TarInfo("a.ts")
    entry.type, entry.linkname, entry.mode = tarfile.SYMTYPE, "/etc/hosts", 0o600
    tar.addfile(entry)
PY
expect_refusal 'archive entry is not a plain fixed file' \
  dev_https_browser_archive unpack "$WORK/link.tar" "$WORK/unpacked" \
  "$(platform_sha256sum "$WORK/link.tar" | awk '{print $1}')" a.ts
[ -z "$(find "$WORK/unpacked" -mindepth 1 -print -quit)" ] || fail 'a refused archive wrote files'

mkdir "$WORK/probes"
bash "$SOURCE/native-certs.sh" "$WORK/probes"
[ "$(find "$WORK/probes" -mindepth 1 -maxdepth 1 -exec basename {} \; | LC_ALL=C sort | tr '\n' ' ')" = \
  'expired.crt expired.key probe-root.crt wrong-host.crt wrong-host.key wrong-root.crt wrong-root.key ' ] ||
  fail 'probe certificate set differs'
# LibreSSL, the macOS system openssl, has no -verify_hostname (openssl verify usage).
openssl verify -CAfile "$WORK/probes/probe-root.crt" "$WORK/probes/wrong-host.crt" >/dev/null 2>&1 ||
  fail 'the wrong-host leaf has another defect'
san=$(openssl x509 -in "$WORK/probes/wrong-host.crt" -noout -text | grep -F 'DNS:')
[[ $san == *'DNS:wrong.invalid'* && $san != *localhost* ]] || fail 'the wrong-host leaf names localhost'
expect_refusal 'certificate has expired' \
  openssl verify -CAfile "$WORK/probes/probe-root.crt" "$WORK/probes/expired.crt"
if openssl verify -CAfile "$WORK/probes/probe-root.crt" \
  "$WORK/probes/wrong-root.crt" >/dev/null 2>&1; then
  fail 'the wrong-root leaf chains to the imported root'
fi

install -d -m 0700 "$WORK/input" "$WORK/spec" "$WORK/evidence"
expect_refusal 'mode must be auth' \
  bash "$SOURCE/run-native.sh" "$WORK/input" "$WORK/spec" "$WORK/evidence" nonsense
expect_refusal 'production proofs run only in the container runner' \
  bash "$SOURCE/run-native.sh" "$WORK/input" "$WORK/spec" "$WORK/evidence" totp-prod-cleanup
expect_refusal 'production proofs run only in the container runner' \
  bash "$SOURCE/run-native.sh" "$WORK/input" "$WORK/spec" "$WORK/evidence" hostops-prod-totp
expect_refusal 'production proofs run only in the container runner' \
  bash "$SOURCE/run-native.sh" "$WORK/input" "$WORK/spec" "$WORK/evidence" hostops-prod-view-pass
expect_refusal 'refuses production mcp-sdk' \
  bash "$SOURCE/run-native.sh" "$WORK/input" "$WORK/spec" "$WORK/evidence" mcp-sdk production
mkdir "$WORK/bin"
cat >"$WORK/bin/uname" <<'FAKE_UNAME'
#!/usr/bin/env bash
printf 'Linux\n'
FAKE_UNAME
chmod 0700 "$WORK/bin/uname"
expect_refusal 'Linux uses run.sh' env "PATH=$WORK/bin:$PATH" \
  bash "$SOURCE/run-native.sh" "$WORK/input" "$WORK/spec" "$WORK/evidence" auth
expect_refusal 'Linux uses the container runner' env "PATH=$WORK/bin:$PATH" \
  bash "$SOURCE/install-native.sh"

for flag in '--ignore-certificate' 'ignoreHTTPSErrors' 'add-trusted-cert' 'ignoreDefaultArgs'; do
  if grep -Fq -e "$flag" "$SOURCE"/native-*.mjs "$SOURCE"/proof-runtime.ts \
    "$SOURCE/run-native.sh" "$SOURCE/playwright.config.ts"; then
    fail "native trust bypass: $flag"
  fi
done

printf 'native runner static test: PASS\n'
