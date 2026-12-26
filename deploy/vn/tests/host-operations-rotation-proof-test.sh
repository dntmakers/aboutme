#!/usr/bin/env bash
set -euo pipefail
umask 077
repo=$(cd "$(dirname "$0")/../../.." && pwd -P)
work=$(mktemp -d)
work=$(cd "$work" && pwd -P)
trap 'rm -rf "$work"' EXIT
fail() { echo "host-operations-rotation-proof-test: $1" >&2; exit 1; }

id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
nonce=BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA
digest=sha256:$(printf '%064d' 0)
client=$work/client
input=$client/.dev/host-operations/production-input
export T=$work

mkdir -p "$client/scripts/lib" "$client/deploy/vn/host" "$client/deploy/vn/scripts" \
  "$client/deploy/dev-https-browser" "$work/bin"
cp "$repo/scripts/host-operations-proof.sh" "$repo/scripts/run-owned.sh" "$client/scripts/"
cp "$repo"/scripts/lib/*.sh "$repo"/scripts/lib/*.py "$client/scripts/lib/"
cp "$repo/deploy/vn/host/operation-state.sh" "$client/deploy/vn/host/"
cp "$repo/deploy/vn/scripts/ssh-lib.sh" "$client/deploy/vn/scripts/"
printf 'proof.spec.ts\n' >"$client/deploy/dev-https-browser/spec-sources.txt"
: >"$client/deploy/dev-https-browser/proof.spec.ts"

cat >"$client/deploy/vn/scripts/operations.sh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$1" >>"$T/verbs"
if [[ $1 == verify ]]; then
  jq -c --arg nonce BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA --arg expiry "$(date -u -d '+5 minutes' +%Y-%m-%dT%H:%M:%SZ)" \
    '.challenge={phase:"prepared",nonce:$nonce,expiresAt:$expiry}' "$T/state.json" >"$T/state.next"
  mv "$T/state.next" "$T/state.json"
fi
cat "$T/state.json"
STUB
cat >"$client/deploy/dev-https-browser/run.sh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$5" >"$T/mode"
cp "$2/request.json" "$T/request.json"
control=$6 reply=$7 last=''
for ((i = 0; i < 300; i++)); do
  if [[ -f $control/phase.json ]]; then
    current=$(jq -r .nonce "$control/phase.json")
    if [[ $current != "$last" ]]; then
      last=$current
      jq -r .phase "$control/phase.json" >>"$T/phases"
      jq -c --arg result pass --arg extra "${BROWSER_EXTRA:-}" \
        '. + {result:$result} + (if $extra=="" then {} else {extra:$extra} end)' "$control/phase.json" >"$reply/.next"
      mv "$reply/.next" "$reply/result.json"
      [[ $(jq -r .phase "$control/phase.json") != finish ]] || exit 0
    fi
  fi
  sleep 0.1
done
exit 1
STUB
chmod +x "$client/deploy/dev-https-browser/run.sh"
cat >"$work/bin/podman" <<'STUB'
#!/usr/bin/env bash
printf 'build\n' >>"$T/builds"
while (($# > 1)); do [[ $1 != --iidfile ]] || printf 'sha256:%064d' 1 >"$2"; shift; done
STUB
cat >"$work/bin/ssh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
cat >>"$T/receipts"
jq -c '.phase="closed" | .outcome="complete" | .challenge=null' "$T/state.json" >"$T/state.next"
mv "$T/state.next" "$T/state.json"
STUB
chmod +x "$work/bin/podman" "$work/bin/ssh"

reset() {
  rm -rf "$client/.dev" "$work"/{verbs,mode,request.json,phases,builds,receipts}
  install -d -m 0700 "$client/.dev" "$client/.dev/host-operations" "$input"
  printf 'synthetic=1\nABOUTME_TEST_IDENTITY=disposable-proof-account\n' >"$input/account.env"
  chmod 0600 "$input/account.env"
  jq -cn --arg id "$id" --arg kind "$1" --arg tag "$2" --arg digest "$digest" '{requestId:$id,kind:$kind,phase:"prepared",
    outcome:"pending",release:{release_tag:$tag,server_image:("ghcr.io/dannyota/aboutme-server@"+$digest)},challenge:null}' >"$work/state.json"
}
proof() {
  env PATH="$work/bin:$PATH" DEPLOY_HOST=host.invalid ABOUTME_HOSTOPS_PROOF_CAPPED=1 ABOUTME_HOSTOPS_POLL_SECONDS=1 \
    bash "$client/scripts/host-operations-proof.sh" "$@" >"$work/output" 2>&1
}

reset totp-rotate v0.10.9
proof "$id" valid-slug || fail "proof refused: $(cat "$work/output")"
[[ $(<"$work/mode") == hostops-prod-totp ]] || fail 'wrong browser mode'
[[ $(tr '\n' ' ' <"$work/phases") == 'prepared finish ' ]] || fail 'phase order'
jq -e --arg id "$id" --arg nonce "$nonce" '. == {verb:"proof",requestId:$id,phase:"prepared",nonce:$nonce,result:"pass"}' \
  "$work/receipts" >/dev/null || fail 'forwarded receipt'
jq -e --arg id "$id" --arg digest "$digest" \
  '. == {requestId:$id,action:"totp-rotate",digest:$digest,slugs:["valid-slug"],replacementWitness:false}' \
  "$work/request.json" >/dev/null || fail 'proof request'
[[ ! -e $input/request.json && -z $(find "$client/.dev/host-operations" -name 'run.*') ]] || fail 'channel files kept'
grep -qvxE 'status|verify' "$work/verbs" && fail 'the wrapper ran an effect'

reset view-pass-rotate v0.10.9
proof "$id" valid-slug || fail "view-pass proof refused: $(cat "$work/output")"
[[ $(<"$work/mode") == hostops-prod-view-pass && $(jq -r .witnessSlug "$work/request.json") == valid-slug ]] ||
  fail 'view-pass request'

reset totp-rotate v0.10.9
jq -c '.phase="accepted"' "$work/state.json" >"$work/state.next" && mv "$work/state.next" "$work/state.json"
# shellcheck disable=SC2016
python3 "$repo/deploy/vn/tests/lib/signal-group.py" HUP "$work/mode" env PATH="$work/bin:$PATH" DEPLOY_HOST=host.invalid \
  ABOUTME_HOSTOPS_PROOF_CAPPED=1 ABOUTME_HOSTOPS_POLL_SECONDS=1 bash "$client/scripts/host-operations-proof.sh" "$id" valid-slug || fail 'the proof ignored a hangup'
[[ ! -e $input/request.json && -z $(find "$client/.dev/host-operations" -name 'run.*') ]] || fail 'a hangup kept the channel files'

reset totp-rotate v0.10.9
BROWSER_EXTRA=1 proof "$id" valid-slug && fail 'open reply accepted'
[[ ! -e $work/receipts ]] || fail 'open reply forwarded'

for tag in v0.10.6 v0.10.8; do
  reset totp-rotate "$tag"
  proof "$id" valid-slug && fail "proof ran on $tag"
  [[ ! -e $work/builds && ! -e $work/receipts ]] || fail "proof started on $tag"
done
reset view-pass-rotate v0.10.9
proof "$id" valid-slug --replacement-witness && fail 'view-pass replacement witness accepted'
reset account-delete v0.10.9
proof "$id" valid-slug && fail 'deletion request accepted as a rotation'
for marker in '' 'ABOUTME_TEST_IDENTITY=owner' '#ABOUTME_TEST_IDENTITY=disposable-proof-account'; do
  reset totp-rotate v0.10.9
  printf 'synthetic=1\n%s\n' "$marker" >"$input/account.env"
  proof "$id" valid-slug && fail "unmarked account accepted: $marker"
  [[ ! -e $work/verbs && ! -e $work/builds ]] || fail 'unmarked account reached the host'
done
reset totp-rotate v0.10.9
chmod 0644 "$input/account.env"
proof "$id" valid-slug && fail 'readable account file accepted'
[[ ! -e $work/verbs ]] || fail 'unsafe input reached the host'
for args in "$id ../bad" "$id valid-slug --other" 'short valid-slug'; do
  read -r -a words <<<"$args"
  proof "${words[@]}" && fail "malformed arguments accepted: $args"
done
echo 'host operation rotation proof channel passed'
