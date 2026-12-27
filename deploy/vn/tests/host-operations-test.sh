#!/usr/bin/env bash
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")/.." && pwd)
# shellcheck source=../host/operation-state.sh
source "$here/host/operation-state.sh"
fail() { echo "host-operations-test: $1" >&2; exit 1; }
valid_id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
valid_uuid=018f5b6a-9a3e-7c21-8b1e-000000000030
key_a=tk1_t0FlWyjQnyTqF7sRwJ3dpg
key_b=tk1_IGfWZJe_8w6pkQMZQQ96Bg
operation_id_valid "$valid_id" || fail id
for tag in v0.10.9 v0.11.0 v1.0.0; do operation_rotation_supported "$tag" || fail "rotation release refused: $tag"; done
for tag in v0.10.6 v0.10.8 v0.10.5 v0.9.999 v0.7.9 '' v0.10.9-rc1; do
  if operation_rotation_supported "$tag"; then fail "rotation release accepted: $tag"; fi
done
for id in '' ../escape "${valid_id}A" AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAB; do
  if operation_id_valid "$id"; then fail 'noncanonical id accepted'; fi
done
for envelope in \
  '{"verb":"show","kind":"account-delete","slug":"valid-slug"}' \
  "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"delete-account:$valid_id:$valid_uuid:valid-slug\"}" \
  "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"rotate-totp:$valid_id:v0.10.9:a:b\"}" \
  "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"end-all-view-passes:$valid_id:v0.10.9\"}" \
  "{\"verb\":\"rebind\",\"requestId\":\"$valid_id\",\"confirmation\":\"resume-totp:$valid_id:v0.10.9:$key_a:$key_b\"}" \
  "{\"verb\":\"recovery-copy\",\"requestId\":\"$valid_id\",\"sha256\":\"$(printf '%064d' 0)\"}" \
  "{\"verb\":\"proof\",\"requestId\":\"$valid_id\",\"phase\":\"maintenance\",\"nonce\":\"$valid_id\",\"result\":\"pass\"}" \
  '{"verb":"plan","kind":"totp-rotate"}' \
  '{"verb":"plan","kind":"view-pass-rotate"}' \
  "{\"verb\":\"retire\",\"requestId\":\"$valid_id\"}" \
  "{\"verb\":\"status\",\"requestId\":\"$valid_id\"}"; do
  operation_envelope "$envelope" >/dev/null || fail 'valid envelope refused'
done
for envelope in \
  '{"verb":"show","kind":"account-delete","slug":"../bad"}' \
  '{"verb":"show","kind":"account-delete","slug":"valid-slug","extra":true}' \
  '{"verb":"show","verb":"status","kind":"account-delete","slug":"valid-slug"}' \
  '{"verb":"plan","kind":"account-delete"}' \
  '{"verb":"plan","kind":"totp-rotate","slot":"b"}' \
  "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"rotate-totp:$valid_id:v0.10.9:a:a\"}" \
  "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"end-all-view-passes:$valid_id:latest\"}" \
  "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"resume-totp:$valid_id:v0.10.9:$key_a:$key_b\"}" \
  "{\"verb\":\"rebind\",\"requestId\":\"$valid_id\",\"confirmation\":\"resume-totp:$valid_id:v0.10.9:$key_a:$key_a\"}" \
  "{\"verb\":\"recovery-copy\",\"requestId\":\"$valid_id\",\"sha256\":\"abc\"}" \
  "{\"verb\":\"proof\",\"requestId\":\"$valid_id\",\"phase\":\"closed\",\"nonce\":\"$valid_id\",\"result\":\"pass\"}" \
  "{\"verb\":\"run\",\"requestId\":\"$valid_id\"}" \
  "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"delete-account:$valid_id:$valid_uuid:other-slug\"}"; do
  if operation_envelope "$envelope" >/dev/null 2>&1; then
    [[ $envelope == *other-slug* ]] || fail 'invalid envelope accepted'
  fi
done
! grep -qE 'account-delete|media-deletion-status' "$here/host/job-run.sh" || fail 'generic job allowlist expanded'
grep -qF -- '--no-healthcheck' "$here/host/job-run.sh" || fail 'scheduled jobs inherit image healthchecks'
for text in '--no-healthcheck' '--network none' '--memory-swap 256m' '--log-driver none' '--ulimit core=0:0' '--cap-drop ALL' '--read-only' '--security-opt no-new-privileges'; do
  grep -qF -- "$text" "$here/host/operation-account.sh" || fail "missing isolation: $text"
done
! grep -qE 'secret (media-|smtp-|google-|linkedin-)' "$here/host/operation-account.sh" || fail 'credential overreach'
! grep -qE -- '--deploy-checkout v[0-9]' "$here/scripts/operations.sh" || fail 'checkout proof pinned to a fixed release'
[[ $(grep -c '^operation_release_supported() {' "$here/host/operation-state.sh") == 1 ]] || fail 'shared release check missing'
grep -qxF 'operation_release_supported "$tag" || fail refused' "$here/scripts/operations.sh" || fail 'wrapper skips the shared release check'
grep -qxF '  operation_release_supported "$tag" || return 1' "$here/host/operation-account.sh" || fail 'host skips the shared release check'
! grep -qE 'v0\.7\.[0-9]|7009|_supported\(\)' "$here/scripts/operations.sh" "$here/host/operation-account.sh" "$here/host/operation-run.sh" ||
  fail 'release pinned outside the shared check'
grep -qF 'StrictHostKeyChecking=yes' "$here/scripts/operations.sh" || fail 'unpinned SSH'
grep -qF 'ForwardAgent=no' "$here/scripts/operations.sh" || fail 'SSH forwarding enabled'
grep -qF 'KillMode=control-group' "$here/host/etc/systemd/system/aboutme-operation@.service" || fail 'unit kill boundary'
grep -qF 'Restart=no' "$here/host/etc/systemd/system/aboutme-operation@.service" || fail 'unit automatic replay'
echo 'host operation grammar and isolation passed'

for verb in show plan apply status resume verify abort retire rebind proof recovery-copy; do
  if operation_envelope "{\"verb\":\"$verb\",\"requestId\":\"$valid_id\",\"extra\":true}" >/dev/null 2>&1; then fail 'extra fields accepted'; fi
done
if operation_envelope "$(printf '%05000d' 0)" >/dev/null 2>&1; then fail 'oversized envelope accepted'; fi
for envelope in \
  "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"delete-account:BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA:$valid_uuid:valid-slug\"}" \
  '{"verb":"show","kind":"account-delete","slug":"admin"}' \
  '{"verb":"show","kind":"account-delete","slug":"UPPER"}'; do
  if operation_envelope "$envelope" >/dev/null 2>&1; then fail 'invalid target binding accepted'; fi
done
for text in 'operation-run.sh run %i' 'TimeoutStartSec=45min' 'TimeoutStopSec=60s' 'LimitCORE=0' 'StandardOutput=null' 'StandardError=null'; do
  grep -qF "$text" "$here/host/etc/systemd/system/aboutme-operation@.service" || fail "missing unit limit: $text"
done
for text in '--secret db-app-password,type=env,target=PGPASSWORD' '--volume /run/postgresql:/run/postgresql' '--restart no'; do
  grep -qF -- "$text" "$here/host/operation-account.sh" || fail 'container authority changed'
done
# shellcheck source=deploy/vn/host/operation-repair.sh
source <(sed -n '/^operation_files=(/,/^)/p; /^operation_file_target() {/,/^}/p; /^repair_install() {/,/^}/p' "$here/host/operation-repair.sh")
listed=$(printf '%s\n' "${operation_files[@]}")
[[ $(sed 's|.*/||' <<<"$listed" | sort | uniq -d) == '' ]] || fail 'two operation files share a name in the flat repair bundle'
((${#operation_files[@]} <= 64)) || fail 'the saved repair record holds at most 64 files'
while IFS= read -r file; do
  grep -qxF "$file" <<<"$listed" || fail "the operation file list omits $file"
done < <(cd "$here" && printf '%s\n' host/operation-*.sh host/quadlet/* host/etc/systemd/system/aboutme-operation* | grep -vF aboutme-observer
  cat "${operation_files[@]}" | grep -oE '(\$lib|\$here|/usr/local/lib/aboutme)/(\.\./)?[a-z-]+\.sh' | sed 's|.*/||' | sort -u |
    grep -vE '^(secrets|crowdsec-.*)\.sh$' | while IFS= read -r name; do git ls-files "host/$name" "host/bin/$name" "scripts/$name"; done)
for file in "${operation_files[@]}"; do
  [[ -f $here/$file ]] || fail "the operation file list names a missing file: $file"
  case $file in
    host/quadlet/*) installed='for f in "$bundle"/host/quadlet/*; do' ;;
    host/etc/systemd/system/*) installed='copy_tree "$etc" /etc \' ;;
    host/bin/*) installed='for f in "$bundle"/host/bin/*.sh; do' ;;
    *crowdsec-privacy-notice-host.sh) installed='for required in host/crowdsec-privacy-notice-host.sh host/workload-lock.sh \' ;;
    *) installed="copy_script \"\$bundle/$file\"" ;;
  esac
  sed 's/^ *//' "$here/host/install.sh" | grep -xF -- "$installed" >/dev/null || fail "install.sh does not install $file"
done
mapfile -t required_files < <(sed -n '/^for required in /,/; do$/p' "$here/host/install.sh" | tr ' ;\\' '\n\n\n' | grep -E '^scripts/')
((${#required_files[@]} >= 4)) && grep -qxF scripts/image-prune.sh <<<"$(printf '%s\n' "${required_files[@]}")" ||
  fail 'install.sh required list parsed wrongly'
for required in "${required_files[@]}"; do
  [[ $required != scripts/crowdsec-privacy-notice.sh ]] || continue
  grep -qxF "$required" <<<"$listed" || fail "the operation file list omits $required"
done
grep -qF 'mountpoint -q /srv/data' "$here/scripts/fence.sh" || fail 'missing mount accepted'
grep -qF 'key-change.json' "$here/scripts/fence.sh" || fail 'marker not checked'
grep -qF 'operation_release_guard' "$here/scripts/fence.sh" || fail 'direct release bypass'
echo 'host operation bounds and bundle checks passed'

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
review=018f5b6a-9a3e-7c21-8b1e-000000000040
operation_envelope "{\"verb\":\"show-review\",\"kind\":\"account-delete\",\"reviewId\":\"$review\"}" >/dev/null || fail 'review envelope refused'
operation_envelope "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"delete-account:$valid_id:$valid_uuid:review:$review\"}" >/dev/null ||
  fail 'review confirmation refused'
for envelope in \
  '{"verb":"show-review","kind":"account-delete","reviewId":"00000000-0000-0000-0000-000000000000"}' \
  '{"verb":"show-review","kind":"account-delete","reviewId":"valid-slug"}' \
  "{\"verb\":\"show-review\",\"kind\":\"account-delete\",\"reviewId\":\"$review\",\"slug\":\"valid-slug\"}" \
  "{\"verb\":\"apply\",\"requestId\":\"$valid_id\",\"confirmation\":\"delete-account:$valid_id:$valid_uuid:review:valid-slug\"}"; do
  if operation_envelope "$envelope" >/dev/null 2>&1; then fail 'invalid review target accepted'; fi
done
operation_envelope "{\"verb\":\"shown\",\"requestId\":\"$valid_id\"}" >/dev/null || fail 'shown envelope refused'

review_line="review id=$review saved=2026-09-06T01:02:03Z name=\"Ada\\u202e \$(touch $work/pwned)\""
hostile_comment='comment "\u001b]0;owned\u0007\u001b[2J `id` ; rm -rf / && \"q\" \\ \ndeleted user=x slugs=\naccount-delete: end"'
printf '%s\n' "$review_line" "$hostile_comment" 'comment "not found: x"' >"$work/good-review"
operation_review_lines_valid "$work/good-review" "$review" || fail 'quoted hostile review refused'
for bad in escape bell carriage nul unicode status marker unterminated trailing other long no-newline; do
  cp "$work/good-review" "$work/bad-review"
  case $bad in
    escape) printf 'comment "\033[2J"\n' >>"$work/bad-review" ;;
    bell) printf 'comment "\007"\n' >>"$work/bad-review" ;;
    carriage) printf 'comment "a\rb"\n' >>"$work/bad-review" ;;
    nul) printf 'comment "a\0b"\n' >>"$work/bad-review" ;;
    unicode) printf 'comment "\342\200\256"\n' >>"$work/bad-review" ;;
    status) printf 'deleted user=%s slugs=\n' "$valid_uuid" >>"$work/bad-review" ;;
    marker) printf 'account-delete: end\n' >>"$work/bad-review" ;;
    unterminated) printf '%s\n' 'comment "a\"' >>"$work/bad-review" ;;
    trailing) printf '%s\n' 'comment "a" deleted' >>"$work/bad-review" ;;
    other) sed -i "s/$review/$valid_uuid/" "$work/bad-review" ;;
    long) for _ in {1..20}; do echo 'comment "a"'; done >>"$work/bad-review" ;;
    no-newline) printf 'comment "a"' >>"$work/bad-review" ;;
  esac
  if operation_review_lines_valid "$work/bad-review" "$review"; then fail "unsafe review lines accepted: $bad"; fi
done
echo 'host operation review grammar passed'

mkdir -p "$work/client/deploy/vn" "$work/client/scripts" "$work/bin"
cp -R "$here/host" "$here/scripts" "$work/client/deploy/vn/"
cat >"$work/client/scripts/release-eligibility.sh" <<'STUB'
#!/usr/bin/env bash
printf 'eligibility %s\n' "$*" >>"$CLIENT_FIXTURE/calls"
[[ ${REJECT_ELIGIBILITY:-0} == 0 ]] || exit 1
if [[ $1 == --owner ]]; then
  [[ $# == 2 && $2 =~ ^[0-9a-f]{40}$ && ${REJECT_OWNER:-0} == 0 ]] || exit 1
  printf '%s\n' "${TAG_OWNER:-dannyota}"
  exit 0
fi
[[ $# == 1 || ${REJECT_TAG_ELIGIBILITY:-0} == 0 ]] || exit 1
printf '%040d\n' 0
STUB
cat >"$work/client/deploy/vn/scripts/provenance.sh" <<'STUB'
provenance_verify() { printf '%s %s %s\n' "$repo" "$1" "$2" >>"$CLIENT_FIXTURE/provenance"; [[ ${REJECT_PROVENANCE:-0} == 0 ]]; }
STUB
cat >"$work/bin/ssh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
printf 'ssh\n' >>"$CLIENT_FIXTURE/calls"
command=${!#}
case $command in
  sha256sum*)
    [[ ${REJECT_HASH:-0} == 0 ]] || { echo wrong; exit 0; }
    target=${command#sha256sum }
    name=${target##*/}
    printf '%s\n' "$target" >>"$CLIENT_FIXTURE/hashed"
    [[ $name != "${LOSE_FILE:-}" ]] || exit "$LOSE_RC"
    match=$(find "$CLIENT_FIXTURE/client/deploy/vn" -type f -name "$name" -print -quit)
    sha256sum "$match"
    ;;
  *'deploy-host.sh - - release-json') cat "$CLIENT_FIXTURE/release"; exit "${RELEASE_RC:-0}" ;;
  *'operation-run.sh request')
    cat >"$CLIENT_FIXTURE/envelope"
    cat "$CLIENT_FIXTURE/envelope" >>"$CLIENT_FIXTURE/envelopes"
    if [[ $(jq -r .verb "$CLIENT_FIXTURE/envelope") == shown ]]; then
      ! grep -rqF Ada "$CLIENT_FIXTURE/tmp" || touch "$CLIENT_FIXTURE/leaked"
      cat "$CLIENT_FIXTURE/ack"
      exit "${ACK_RC:-0}"
    fi
    case ${SSH_LOSS:-none} in
      before) exit 255 ;;
      after) touch "$CLIENT_FIXTURE/dispatched"; exit 255 ;;
      *)
        cat "$CLIENT_FIXTURE/reply"
        [[ ! -f $CLIENT_FIXTURE/host-error ]] || cat "$CLIENT_FIXTURE/host-error" >&2
        exit "${HOST_RC:-0}"
        ;;
    esac
    ;;
  *) exit 1 ;;
esac
STUB
cat >"$work/bin/curl" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "${!#}" >>"$CLIENT_FIXTURE/registry"
case ${!#} in
  *'/token?'*) echo '{"token":"synthetic-public-pull"}' ;;
  *) printf '{"manifests":[{"platform":{"os":"linux","architecture":"amd64"},"digest":"sha256:%064d"}]}\n' "${REGISTRY_DIGEST:-0}" ;;
esac
STUB
chmod +x "$work/bin/"* "$work/client/scripts/release-eligibility.sh"
export CLIENT_FIXTURE=$work
export PATH=$work/bin:$PATH DEPLOY_HOST=fixture.example SSH_PORT=22922
release_fixture() {
  local server=${3:-dannyota}
  jq -cn --arg tag "$1" --argjson number "$2" --arg s "$server" --arg w "${4:-$server}" --arg c "${5:-$server}" \
    --arg m "${6:-$server}" '{release_tag:$tag,release_number:$number,maintenance_tag:$tag,maintenance_number:$number,
   server_image:("ghcr.io/"+$s+"/aboutme-server@sha256:"+("0"*64)),web_image:("ghcr.io/"+$w+"/aboutme-web@sha256:"+("0"*64)),
   caddy_image:("ghcr.io/"+$c+"/aboutme-caddy@sha256:"+("0"*64)),maintenance_image:("ghcr.io/"+$m+"/aboutme-caddy@sha256:"+("0"*64))}' >"$work/release"
}
release_fixture v0.8.29 8029
wrapper=$work/client/deploy/vn/scripts/operations.sh
if REJECT_ELIGIBILITY=1 bash "$wrapper" status "$valid_id" >/dev/null 2>&1; then fail 'ineligible checkout accepted'; fi
[[ $(<"$work/calls") == 'eligibility --deploy-checkout' ]] || fail 'SSH preceded the tagless checkout proof'
if REJECT_HASH=1 bash "$wrapper" status "$valid_id" >/dev/null 2>&1; then fail 'wrong bundle hash accepted'; fi
[[ ! -e $work/envelope ]] || fail 'wrong bundle reached dispatch'
if REJECT_PROVENANCE=1 bash "$wrapper" status "$valid_id" >/dev/null 2>&1; then fail 'wrong provenance accepted'; fi
[[ ! -e $work/envelope ]] || fail 'wrong provenance reached dispatch'
for loss in before after; do
  rm -f "$work/envelope" "$work/dispatched"
  if SSH_LOSS=$loss bash "$wrapper" resume "$valid_id" >"$work/output" 2>"$work/error"; then fail 'lost SSH returned success'; fi
  [[ $(<"$work/error") == transport_failed && ! -s $work/output ]] || fail 'transport diagnostic leaked'
  [[ $(jq -r .verb "$work/envelope") == resume ]] || fail 'transport loss replayed apply'
  if [[ $loss == before ]]; then [[ ! -e $work/dispatched ]] || fail 'pre-dispatch loss ran unit'
  else [[ -e $work/dispatched ]] || fail 'post-dispatch fixture failed'; fi
done
echo 'host operation eligibility, hash and SSH-loss cases passed'

: >"$work/reply"
for verb in status resume verify abort apply; do
  args=("$verb" "$valid_id")
  [[ $verb != apply ]] || args+=(--confirm "delete-account:$valid_id:$valid_uuid:valid-slug")
  printf 'not_found\n' >"$work/host-error"
  rc=0
  HOST_RC=1 bash "$wrapper" "${args[@]}" >"$work/output" 2>"$work/error" || rc=$?
  [[ $rc == 1 && ! -s $work/output ]] || fail "unknown $verb exit or stdout"
  cmp -s "$work/host-error" "$work/error" || fail "unknown $verb diagnostic"
done
for code in refused protocol_failed; do
  printf '%s\n' "$code" >"$work/host-error"
  rc=0
  HOST_RC=1 bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || rc=$?
  [[ $rc == 1 && ! -s $work/output ]] || fail 'host failure exit or stdout'
  cmp -s "$work/host-error" "$work/error" || fail 'host failure became transport failure'
done
for host_rc in 2 4 255 3; do
  case $host_rc in
    2) expected=invalid_request; expected_rc=2 ;;
    4) expected=not_found; expected_rc=4 ;;
    255) expected=transport_failed; expected_rc=1 ;;
    *) expected=protocol_failed; expected_rc=1 ;;
  esac
  rc=0
  HOST_RC=$host_rc bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || rc=$?
  [[ $rc == "$expected_rc" && ! -s $work/output && $(<"$work/error") == "$expected" ]] || fail "remote exit mapping: $host_rc"
done
for malformed in empty unknown multiline oversized no-newline nul stdout; do
  : >"$work/reply"
  case $malformed in
    empty) : >"$work/host-error" ;;
    unknown) printf 'raw fixture diagnostic\n' >"$work/host-error" ;;
    multiline) printf 'not_found\nraw fixture diagnostic\n' >"$work/host-error" ;;
    oversized) printf '%040d\n' 0 >"$work/host-error" ;;
    no-newline) printf refused >"$work/host-error" ;;
    nul) printf 'refused\0\n' >"$work/host-error" ;;
    stdout) printf 'not_found\n' >"$work/host-error"; printf '{}\n' >"$work/reply" ;;
  esac
  rc=0
  HOST_RC=1 bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || rc=$?
  [[ $rc == 1 && ! -s $work/output && $(<"$work/error") == protocol_failed ]] || fail "malformed failure accepted: $malformed"
done
rm "$work/host-error"
jq -cn --arg id "$valid_id" --arg user "$valid_uuid" --slurpfile release "$work/release" '
  {schemaVersion:1,requestId:$id,kind:"account-delete",phase:"planned",outcome:"pending",release:$release[0],
   expiresAt:"2099-01-01T00:00:00Z",confirmation:("delete-account:"+$id+":"+$user+":valid-slug"),
   action:{userId:$user,reportedSlug:"valid-slug",shownSlugs:["valid-slug"],returnedSlugs:null,
     writeOutcome:"not_started",publicVerification:"pending",physicalCleanup:"pending"},challenge:null,recoveryCopy:null}' >"$work/reply"
bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || fail 'known status reply refused'
[[ ! -s $work/error && $(jq -cS . "$work/output") == "$(jq -cS . "$work/reply")" ]] || fail 'known status reply changed'
echo 'host operation remote errors and known status passed'

call_order() { uniq "$work/calls" | tr '\n' ' '; }
known_reply() { [[ ! -s $work/error && $(jq -cS . "$work/output") == "$(jq -cS . "$work/known-reply")" ]]; }
cp "$work/reply" "$work/known-reply"
for release in v0.7.9:7009 v0.7.10:7010 v0.8.29:8029 v1.0.0:1000000 v999.999.999:999999999; do
  tag=${release%:*}
  release_fixture "$tag" "${release#*:}"
  rm -f "$work/calls"
  bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || fail "supported release refused: $tag"
  known_reply || fail "supported release reply changed: $tag"
  [[ $(call_order) == "eligibility --deploy-checkout ssh eligibility --deploy-checkout $tag eligibility --owner $(printf '%040d' 0) ssh " ]] ||
    fail "checkout proof, hashes, deployed tag eligibility, tag owner or dispatch out of order: $tag"
done
for tag in v0.7.8 v0.6.999 v0.0.0 '' v0.8 v0.8.29.1 v0.8.29-rc1 v0.8.29+build 'v0.8.29 ' v08.29.0 v0.08.29 V0.8.29 0.8.29 v1000.0.0 'v0.8.29;true'; do
  release_fixture "$tag" 0
  rm -f "$work/calls" "$work/envelope"
  rc=0
  bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || rc=$?
  [[ $rc == 1 && ! -s $work/output && $(<"$work/error") == refused && ! -e $work/envelope ]] || fail "unsupported release accepted: $tag"
  [[ $(call_order) == 'eligibility --deploy-checkout ssh ' ]] || fail "unsupported release reached eligibility: $tag"
done
release_fixture v0.8.29 8029

post_ssh_refused() {
  local rc=0
  rm -f "$work/calls" "$work/envelope"
  bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || rc=$?
  [[ $rc == 1 && ! -s $work/output && $(<"$work/error") == "$2" && ! -e $work/envelope ]] || fail "$1 reached dispatch"
  grep -qx ssh "$work/calls" || fail "$1 refused before SSH"
}
REJECT_HASH=1 post_ssh_refused 'wrong bundle hash' refused
for file in operation-keys.sh aboutme-server.container.in; do
  LOSE_FILE=$file LOSE_RC=1 post_ssh_refused "an installed bundle without $file" refused
  LOSE_FILE=$file LOSE_RC=255 post_ssh_refused "a lost connection at $file" transport_failed
done
RELEASE_RC=1 post_ssh_refused 'a host without a release record' refused
RELEASE_RC=255 post_ssh_refused 'a lost connection at the release record' transport_failed
(
  rm -f "$work/hashed"
  bash "$wrapper" status "$valid_id" >/dev/null 2>&1 || fail 'status refused'
  repair_lib=$work/repair/lib repair_units=$work/repair/units bundle=$work/repair/bundle
  mkdir -p "$repair_lib/quadlet" "$repair_units" "$bundle"
  for file in "${operation_files[@]}"; do cp "$here/$file" "$bundle/"; done
  systemctl() { :; }
  repair_install || fail 'the repair installer failed'
  find "$repair_lib" "$repair_units" -type f | sed -e "s|^$repair_lib|/usr/local/lib/aboutme|" -e "s|^$repair_units|/etc/systemd/system|" | sort >"$work/repairable"
  sort "$work/hashed" | cmp -s - "$work/repairable" || fail 'the wrapper hashes a file that a repair does not install, or the reverse'
)
echo 'host operation file list passed'
REJECT_TAG_ELIGIBILITY=1 post_ssh_refused 'ineligible deployed tag' refused
[[ $(call_order) == 'eligibility --deploy-checkout ssh eligibility --deploy-checkout v0.8.29 ' ]] || fail 'deployed tag eligibility not checked'
REGISTRY_DIGEST=1 post_ssh_refused 'registry digest mismatch' refused
REJECT_PROVENANCE=1 post_ssh_refused 'wrong provenance' refused
jq -c '.web_image="ghcr.io/dannyota/aboutme-web:latest"' "$work/release" >"$work/pin" && mv "$work/pin" "$work/release"
post_ssh_refused 'unpinned image' protocol_failed
release_fixture v0.8.29 8029
jq -c '. + {extra:true}' "$work/known-reply" >"$work/reply"
rc=0
bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || rc=$?
[[ $rc == 1 && ! -s $work/output && $(<"$work/error") == protocol_failed ]] || fail 'open reply accepted'
cp "$work/known-reply" "$work/reply"
for args in 'plan totp-rotate' 'plan view-pass-rotate' "retire $valid_id"; do
  read -r -a words <<<"$args"
  for old in v0.10.5:10005 v0.10.6:10006 v0.10.8:10008; do
    release_fixture "${old%:*}" "${old#*:}"
    rm -f "$work/envelope"
    rc=0
    bash "$wrapper" "${words[@]}" >"$work/output" 2>"$work/error" || rc=$?
    [[ $rc == 1 && $(<"$work/error") == refused && ! -e $work/envelope ]] || fail "rotation dispatched to ${old%:*}: $args"
  done
  release_fixture v0.10.9 10009
  bash "$wrapper" "${words[@]}" >/dev/null 2>&1 || fail "rotation refused on a supported release: $args"
  [[ $(jq -r .verb "$work/envelope") == "${words[0]}" ]] || fail "rotation envelope: $args"
done
for args in 'plan account-delete' 'plan' "rebind $valid_id" "retire $valid_id extra" "apply $valid_id --confirm rotate-totp:$valid_id:v0.10.9:b:b"; do
  read -r -a words <<<"$args"
  rc=0
  bash "$wrapper" "${words[@]}" >"$work/output" 2>"$work/error" || rc=$?
  [[ $rc == 2 && $(<"$work/error") == invalid_request ]] || fail "malformed rotation arguments accepted: $args"
done
release_fixture v0.8.29 8029
echo 'host operation release gate and post-SSH checks passed'

(
  release_fixture v0.10.9 10009
  printf 'synthetic ciphertext' >"$work/ciphertext"
  digest=$(sha256sum "$work/ciphertext" | cut -d' ' -f1)
  rotation_reply() {
    jq -cn --arg id "$valid_id" --arg sha "$digest" --arg key "$key_a" --arg staged "$key_b" --argjson received "$1" --slurpfile release "$work/release" '
      {schemaVersion:1,requestId:$id,kind:"totp-rotate",phase:"prepared",outcome:"pending",release:$release[0],expiresAt:null,confirmation:null,
       action:{activeSlot:"a",previousSlot:null,nextSlot:"b",activeKeyId:$key,previousKeyId:null,stagedKeyId:$staged,credentialsOffActive:0,enrollmentsOffActive:0},
       challenge:null,recoveryCopy:{stagedKeyId:$staged,sha256:$sha,received:$received}}'
  }
  rotation_reply false >"$work/reply-false"
  rotation_reply true >"$work/reply-true"
  mv "$work/bin/ssh" "$work/bin/ssh-base"
  cat >"$work/bin/ssh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
case ${!#} in
  *'secrets-host.sh operation-copy '*)
    printf 'copy\n' >>"$CLIENT_FIXTURE/verbs"
    [[ -z ${COPY_RC:-} ]] || exit "$COPY_RC"
    cat "$CLIENT_FIXTURE/ciphertext"
    [[ -z ${COPY_HANG:-} ]] || { touch "$CLIENT_FIXTURE/copying"; sleep 30; }
    ;;
  *'operation-run.sh request')
    verb=$(jq -r .verb)
    printf '%s\n' "$verb" >>"$CLIENT_FIXTURE/verbs"
    [[ $verb != recovery-copy ]] || touch "$CLIENT_FIXTURE/received"
    if [[ -e $CLIENT_FIXTURE/received ]]; then cat "$CLIENT_FIXTURE/reply-true"; else cat "$CLIENT_FIXTURE/reply-false"; fi
    ;;
  *) exec "$CLIENT_FIXTURE/bin/ssh-base" "$@" ;;
esac
STUB
  chmod +x "$work/bin/ssh"
  mkdir -m 0700 "$work/infra"
  ln -s "$work/infra" "$work/infra-link"
  for directory in '' relative "$work/absent" "$work/infra-link" "$work/client/deploy"; do
    rm -f "$work/verbs"
    if ABOUTME_INFRA_DIR=$directory bash "$wrapper" resume "$valid_id" >"$work/output" 2>"$work/error"; then fail "unsafe copy directory accepted: $directory"; fi
    [[ $(<"$work/error") == refused && $(<"$work/verbs") == resume ]] || fail "unsafe copy directory reached export: $directory"
  done
  rm -f "$work/verbs"
  ABOUTME_INFRA_DIR=$work/infra bash "$wrapper" status "$valid_id" >/dev/null 2>&1 || fail 'rotation status refused'
  [[ $(<"$work/verbs") == status && -z $(ls -A "$work/infra") ]] || fail 'status exported a recovery copy'
  rm -f "$work/verbs"
  ABOUTME_INFRA_DIR=$work/infra bash "$wrapper" resume "$valid_id" >"$work/output" 2>"$work/error" || fail "recovery copy refused: $(<"$work/error")"
  [[ $(tr '\n' ' ' <"$work/verbs") == 'resume copy recovery-copy resume ' ]] || fail 'recovery copy order'
  copy=$work/infra/host-operations-$valid_id-$digest.age
  cmp -s "$copy" "$work/ciphertext" && [[ $(stat -c %a "$copy") == 600 && $(ls -A "$work/infra" | wc -l) == 1 ]] || fail 'recovery copy file'
  rm -f "$work/received" "$work/verbs"
  ABOUTME_INFRA_DIR=$work/infra bash "$wrapper" retire "$valid_id" >/dev/null 2>&1 || fail 'saved recovery copy not reused'
  [[ $(tr '\n' ' ' <"$work/verbs") == 'retire recovery-copy retire ' ]] || fail 'saved recovery copy exported again'
  rm -f "$work/received" "$work/verbs" "$copy"
  for rc in 1:refused 255:transport_failed; do
    if COPY_RC=${rc%:*} ABOUTME_INFRA_DIR=$work/infra bash "$wrapper" resume "$valid_id" >/dev/null 2>"$work/error"; then fail 'failed export accepted'; fi
    [[ $(<"$work/error") == "${rc#*:}" ]] || fail "failed export reported $(<"$work/error")"
  done
  mkdir "$work/interrupted"
  for signal in HUP INT TERM KILL; do
    rm -f "$work/copying"
    COPY_HANG=1 TMPDIR=$work/interrupted ABOUTME_INFRA_DIR=$work/infra python3 "$here/tests/lib/signal-group.py" "$signal" "$work/copying" bash "$wrapper" resume "$valid_id" ||
      fail "the wrapper did not stop on $signal"
    [[ $signal == KILL || -z $(find "$work/infra" "$work/interrupted" -mindepth 1) ]] || fail "$signal left a download or the saved reply"
  done
  [[ -n $(ls -A "$work/infra") ]] || fail 'SIGKILL left nothing to clean'
  rm -rf "$work/interrupted"
  printf 'other bytes' >"$work/ciphertext"
  if ABOUTME_INFRA_DIR=$work/infra bash "$wrapper" resume "$valid_id" >/dev/null 2>"$work/error"; then fail 'wrong ciphertext accepted'; fi
  [[ $(<"$work/error") == protocol_failed && -z $(ls -A "$work/infra") && $(tail -n1 "$work/verbs") == copy ]] || fail 'wrong ciphertext acknowledged or kept'
  mv "$work/bin/ssh-base" "$work/bin/ssh"
  release_fixture v0.8.29 8029
)
echo 'host operation recovery copy passed'

zero=$(printf '%064d' 0)
for TAG_OWNER in dannyota dntmakers; do
  export TAG_OWNER
  other=dntmakers
  [[ $TAG_OWNER == dannyota ]] || other=dannyota
  for maintenance in dannyota dntmakers; do
    release_fixture v0.8.29 8029 "$TAG_OWNER" "$TAG_OWNER" "$TAG_OWNER" "$maintenance"
    jq -c --slurpfile release "$work/release" '.release=$release[0]' "$work/known-reply" >"$work/reply"
    rm -f "$work/calls" "$work/registry" "$work/provenance"
    bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" ||
      fail "a $TAG_OWNER release with a $maintenance maintenance image refused: $(cat "$work/error")"
    [[ ! -s $work/error && $(jq -cS . "$work/output") == "$(jq -cS . "$work/reply")" ]] ||
      fail "a $TAG_OWNER release with a $maintenance maintenance image changed the reply"
    for component in server web caddy; do
      grep -qxF "https://ghcr.io/token?scope=repository:$TAG_OWNER/aboutme-$component:pull&service=ghcr.io" "$work/registry" &&
        grep -qxF "https://ghcr.io/v2/$TAG_OWNER/aboutme-$component/manifests/v0.8.29" "$work/registry" &&
        grep -qxF "$TAG_OWNER/aboutme $component sha256:$zero" "$work/provenance" ||
        fail "$component of a $TAG_OWNER release was not read and verified under $TAG_OWNER"
    done
    if grep -qF "$other/" "$work/registry" "$work/provenance"; then fail "a $TAG_OWNER release read the $other namespace"; fi
  done
done
for case in 'dntmakers dannyota' 'dannyota dntmakers' 'dntmakers dntmakers dannyota' 'dntmakers dntmakers dntmakers dannyota' \
  'dannyota dannyota dntmakers' 'dntmakers evil' 'dntmakers Dntmakers'; do
  read -r -a owners <<<"$case"
  TAG_OWNER=${owners[0]}
  release_fixture v0.8.29 8029 "${owners[@]:1}"
  rm -f "$work/provenance"
  post_ssh_refused "pins $case" protocol_failed
  [[ ! -e $work/provenance ]] || fail "pins $case reached provenance"
done
TAG_OWNER=dannyota
release_fixture v0.8.29 8029
REJECT_OWNER=1 post_ssh_refused 'unreadable tag owner' refused
[[ $(call_order) == "eligibility --deploy-checkout ssh eligibility --deploy-checkout v0.8.29 eligibility --owner $(printf '%040d' 0) " ]] ||
  fail 'tag owner not read after deployed tag eligibility'
for owners in 'dntmakers dannyota dannyota dannyota' 'dannyota dannyota dntmakers dannyota' 'evil evil evil evil' \
  'dannyota dannyota dannyota evil' 'Dntmakers Dntmakers Dntmakers Dntmakers' 'dannyota dannyota dannyota DANNYOTA'; do
  read -r -a owner <<<"$owners"
  jq -c --arg s "${owner[0]}" --arg w "${owner[1]}" --arg c "${owner[2]}" --arg m "${owner[3]}" '
    def owner($o): sub("^ghcr\\.io/dannyota/"; "ghcr.io/" + $o + "/");
    .release.server_image |= owner($s) | .release.web_image |= owner($w)
    | .release.caddy_image |= owner($c) | .release.maintenance_image |= owner($m)' "$work/known-reply" >"$work/reply"
  rc=0
  bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || rc=$?
  [[ $rc == 1 && ! -s $work/output && $(<"$work/error") == protocol_failed ]] || fail "reply release with owners $owners accepted"
done
unset TAG_OWNER
cp "$work/known-reply" "$work/reply"
echo 'host operation owner namespaces passed'

cat >"$work/at-terminal.py" <<'PY'
import os, pty, subprocess, sys, threading
master, slave = pty.openpty()
chunks = []
def drain():
    while True:
        try: data = os.read(master, 4096)
        except OSError: return
        if not data: return
        chunks.append(data)
reader = threading.Thread(target=drain)
reader.start()
with open(sys.argv[1], 'wb') as out:
    rc = subprocess.run(sys.argv[3:], stdin=subprocess.DEVNULL, stdout=out, stderr=slave).returncode
os.close(slave)
reader.join(10)
with open(sys.argv[2], 'wb') as err:
    err.write(b''.join(chunks).replace(b'\r\n', b'\n'))
sys.exit(rc)
PY
at_terminal() { python3 "$work/at-terminal.py" "$work/output" "$work/error" bash "$wrapper" "$@"; }
rm -f "$work/calls" "$work/envelope"
rc=0
bash "$wrapper" account-delete show-review "$review" >"$work/output" 2>"$work/error" || rc=$?
[[ $rc == 1 && ! -s $work/output && $(<"$work/error") == refused && ! -e $work/calls ]] || fail 'review text left for a non-terminal'
rc=0
bash "$wrapper" account-delete show-review valid-slug >"$work/output" 2>"$work/error" || rc=$?
[[ $rc == 2 && $(<"$work/error") == invalid_request && ! -e $work/calls ]] || fail 'malformed review id accepted'
jq -c --arg review "$review" '.action |= (del(.reportedSlug) | .reviewId=$review | .shownSlugs=[]) |
  .confirmation=("delete-account:"+.requestId+":"+.action.userId+":review:"+$review)' "$work/known-reply" >"$work/review-plan"
printf 'comment "%150saccount-delete: end%90sapply now"\n' '' '' >>"$work/good-review"
cat "$work/review-plan" "$work/good-review" >"$work/reply"
cp "$work/review-plan" "$work/ack"
mkdir "$work/tmp"
rm -f "$work/envelopes"
TMPDIR=$work/tmp at_terminal account-delete show-review "$review" || fail "review show refused: $(<"$work/error")"
[[ $(jq -r .verb "$work/envelopes" | tr '\n' ' ') == 'show-review shown ' && $(head -n1 "$work/envelopes" | jq -r .reviewId) == "$review" &&
  $(jq -r .requestId "$work/envelope") == "$(jq -r .requestId "$work/review-plan")" ]] || fail 'review envelope'
[[ ! -e $work/leaked ]] || fail 'review text written to a laptop file'
[[ $(jq -cS . "$work/output") == "$(jq -cS . "$work/review-plan")" ]] || fail 'review plan reply changed'
fold -w 72 "$work/good-review" | sed 's/^/| /' >"$work/shown-review"
cmp -s "$work/error" "$work/shown-review" || fail 'terminal did not receive the exact prefixed review rows'
rc=0
ACK_RC=1 at_terminal account-delete show-review "$review" || rc=$?
[[ $rc == 1 && ! -s $work/output ]] || fail 'unconfirmed display reported a plan'
[[ ! -e $work/pwned ]] || fail 'review text reached a shell'
cp "$work/review-plan" "$work/reply"
rm -f "$work/envelopes"
at_terminal account-delete show-review "$review" || fail "undelivered plan hid its request: $(<"$work/error")"
[[ $(jq -cS . "$work/output") == "$(jq -cS . "$work/review-plan")" && ! -s $work/error && $(jq -r .verb "$work/envelopes") == show-review ]] ||
  fail 'undelivered plan was confirmed as shown'
for bad in escape status; do
  cat "$work/review-plan" "$work/good-review" >"$work/reply"
  case $bad in
    escape) printf 'comment "\033]0;owned\007"\n' >>"$work/reply" ;;
    status) printf 'not_found\n' >>"$work/reply" ;;
  esac
  rc=0
  rm -f "$work/envelopes"
  at_terminal account-delete show-review "$review" || rc=$?
  [[ $rc == 1 && ! -s $work/output && $(<"$work/error") == protocol_failed ]] || fail "unsafe review reply reached the terminal: $bad"
  [[ $(jq -r .verb "$work/envelopes") == show-review ]] || fail "unsafe review confirmed as shown: $bad"
done
cat "$work/known-reply" "$work/good-review" >"$work/reply"
rc=0
bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || rc=$?
[[ $rc == 1 && ! -s $work/output && $(<"$work/error") == protocol_failed ]] || fail 'another verb accepted review lines'
cp "$work/known-reply" "$work/reply"
echo 'host operation review display passed'

unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_COMMON_DIR
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_COUNT=1 \
  GIT_CONFIG_KEY_0="url.$work/release.git.insteadOf" GIT_CONFIG_VALUE_0=https://github.com/dannyota/aboutme.git \
  GIT_AUTHOR_NAME=fixture GIT_AUTHOR_EMAIL=fixture@example.invalid GIT_COMMITTER_NAME=fixture GIT_COMMITTER_EMAIL=fixture@example.invalid
cp "$here/../../scripts/release-eligibility.sh" "$work/client/scripts/"
cat >"$work/bin/gh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
while (($# > 1)); do [[ $1 != --commit ]] || commit=$2; shift; done
jq -n --arg sha "$commit" --arg conclusion "${CI_CONCLUSION:-success}" \
  '[{databaseId:1,headSha:$sha,event:"push",headBranch:"main",status:"completed",conclusion:$conclusion}]'
STUB
chmod +x "$work/bin/gh"
client() { git -C "$work/client" "$@"; }
release_repo() { git -C "$work/release.git" "$@"; }
mkdir -p "$work/client/apps/server/migrations" "$work/client/packages/schema"
touch "$work/client/apps/server/migrations/"{00001_first,00002_second}.sql
printf '{"acceptedVersions":[1,2]}\n' >"$work/client/packages/schema/released-versions.json"
client init -q -b main
client add -A
client commit -q -m fixture
client tag v0.8.29
git init -q --bare "$work/release.git"
client push -q "$work/release.git" main v0.8.29
reviewed=$(client rev-parse HEAD)
checkout_refused() {
  local rc=0
  rm -f "$work/calls" "$work/envelope"
  bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || rc=$?
  [[ $rc == 1 && ! -s $work/output && $(<"$work/error") == refused ]] || fail "$1 checkout accepted"
  [[ ! -e $work/calls ]] || fail "$1 checkout reached SSH"
}
: >"$work/client/untracked"
checkout_refused untracked
rm "$work/client/untracked"
printf '# local edit\n' >>"$work/client/deploy/vn/scripts/provenance.sh"
checkout_refused modified
client checkout -q -- deploy/vn/scripts/provenance.sh
client checkout -q -b feature
checkout_refused 'non-main branch'
client checkout -q main
client checkout -q --detach
checkout_refused detached
client checkout -q main
client update-ref refs/remotes/origin/main HEAD
release_repo update-ref refs/heads/main "$(release_repo commit-tree -p "$reviewed" -m next "$reviewed^{tree}")"
checkout_refused 'behind origin/main'
release_repo update-ref refs/heads/main "$reviewed"
rm -f "$work/calls"
bash "$wrapper" status "$valid_id" >"$work/output" 2>"$work/error" || fail 'clean current main checkout refused'
known_reply || fail 'clean current main reply changed'
release_repo update-ref refs/tags/v0.8.30 "$(release_repo commit-tree -m off-main "$reviewed^{tree}")"
release_fixture v0.8.30 8030
post_ssh_refused 'off-main deployed tag' refused
release_fixture v0.8.29 8029
CI_CONCLUSION=failure post_ssh_refused 'red deployed tag CI' refused
echo 'host operation checkout proof passed'

(
  # shellcheck source=deploy/vn/host/operation-repair.sh
  source <(sed -n '/^repair_read() {/,/^}/p; /^repair_files_match() {/,/^}/p' "$here/host/operation-repair.sh")
  stat() { if [[ $2 == %u ]]; then echo 0; else command stat "$@"; fi; }
  bundle_script=$work/client/deploy/vn/scripts/repair-bundle.sh
  for tag in '' v0.8.29; do
    bundle=$work/repair-bundle${tag:+-$tag}
    mkdir "$bundle"
    bash "$bundle_script" "$bundle" 'image does not start' ${tag:+"$tag"} 2>"$work/error" || fail "repair bundle refused: $(<"$work/error")"
    repair_read && repair_files_match "$bundle" "$(jq -c .files <<<"$repair")" || fail 'the host refuses the bundle that the laptop wrote'
    [[ $(command stat -c %a "$bundle") == 700 ]] || fail 'the repair bundle is readable by others'
    if [[ -z $tag ]]; then jq -e '.release==null' <<<"$repair" >/dev/null || fail 'a bundle without a tag names a release'
    else
      jq -e --arg zero "$zero" '.release=={release_tag:"v0.8.29",migrations:[1,2],documents:[1,2],server_image:("ghcr.io/dannyota/aboutme-server@sha256:"+$zero),
        web_image:("ghcr.io/dannyota/aboutme-web@sha256:"+$zero),caddy_image:("ghcr.io/dannyota/aboutme-caddy@sha256:"+$zero)}' <<<"$repair" >/dev/null || fail 'repair release record'
    fi
    if bash "$bundle_script" "$bundle" 'image does not start' 2>/dev/null; then fail 'a repair bundle was written over another'; fi
  done
  mkdir "$work/repair-refused"
  for args in 'bad$reason v0.8.29' 'reason v0.8.30' 'reason v0.99.0'; do
    read -r -a words <<<"$args"
    if bash "$bundle_script" "$work/repair-refused" "${words[@]}" 2>/dev/null; then fail "repair bundle accepted: $args"; fi
  done
  if REJECT_PROVENANCE=1 bash "$bundle_script" "$work/repair-refused" reason v0.8.29 2>/dev/null; then fail 'repair bundle accepted wrong provenance'; fi
  [[ -z $(ls -A "$work/repair-refused") ]] || fail 'a refused repair bundle left files'
)
echo 'host operation repair bundle passed'

install_guard=$(sed -n '/^operation_units=/,/^# Validate the saved protocol/p' "$here/host/install.sh" | sed '$d')
for unit_state in inactive failed active activating deactivating unknown; do
  (
    die() { exit 1; }
    systemctl() { printf 'aboutme-operation@%s.service loaded %s dead active request description\n' "$valid_id" "$unit_state"; }
    eval "$install_guard"
  ) >"$work/install-output" 2>&1 && accepted=true || accepted=false
  case $unit_state in
    inactive | failed) [[ $accepted == true ]] || fail 'stopped listed operation blocked installation' ;;
    *) [[ $accepted == false ]] || fail 'unresolved listed operation allowed installation' ;;
  esac
done

cp "$here/../../scripts/host-operations-proof.sh" "$work/client/scripts/"
cat >"$work/client/deploy/vn/scripts/operations.sh" <<'STUB'
#!/usr/bin/env bash
cat "$CLIENT_FIXTURE/proof-status"
STUB
cat >"$work/bin/ssh" <<'STUB'
#!/usr/bin/env bash
cat >"$CLIENT_FIXTURE/proof-receipt"
STUB
cat >"$work/bin/curl" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
output=''
while (($# > 1)); do
  if [[ $1 == --output ]]; then output=$2; shift; fi
  shift
done
case $1 in
  */sitemap.xml) cp "$CLIENT_FIXTURE/sitemap" "$output"; printf 200 ;;
  */llms.txt) cp "$CLIENT_FIXTURE/llms" "$output"; printf 200 ;;
  */readyz | */healthz) : >"$output"; printf 200 ;;
  *'/api/v1/public/showcase?page=1') printf '{"items":[],"pageCount":0}' >"$output"; printf 200 ;;
  *) : >"$output"; printf 404 ;;
esac
STUB
jq -cn --arg user "$valid_uuid" '{challenge:{nonce:"synthetic",phase:"serving"},action:{userId:$user,shownSlugs:["adam"],returnedSlugs:[]}}' >"$work/proof-status"
for discovery in prefix sitemap llms escaped malformed; do
  printf '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://aboutme.vn/adam-long</loc></url></urlset>\n' >"$work/sitemap"
  printf '# aboutme.vn\n\n## Resumes\n\n- [adam-long](https://aboutme.vn/adam-long.md)\n' >"$work/llms"
  expected=fail
  case $discovery in
    prefix) expected=pass ;;
    sitemap) sed -i 's|/adam-long<|/adam<|' "$work/sitemap" ;;
    llms) sed -i 's|/adam-long.md)|/adam.md)|' "$work/llms" ;;
    escaped) sed -i 's|/adam-long<|/a\&#100;am<|' "$work/sitemap" ;;
    malformed) printf '<urlset' >"$work/sitemap" ;;
  esac
  bash "$work/client/scripts/host-operations-proof.sh" "$valid_id" >/dev/null || fail 'synthetic public proof refused'
  [[ $(jq -r .result "$work/proof-receipt") == "$expected" ]] || fail "discovery URL equality: $discovery"
done
echo 'host operation install states and exact discovery URLs passed'

bash "$here/tests/host-operations-rotation-proof-test.sh"
