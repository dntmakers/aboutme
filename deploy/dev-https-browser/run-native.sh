#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

NATIVE_CONTEXT=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
REPO=$(cd "$NATIVE_CONTEXT/../.." && pwd -P)
# shellcheck source=scripts/lib/platform.sh
source "$REPO/scripts/lib/platform.sh"
require_modern_bash || exit 1
# shellcheck source=deploy/dev-https-browser/run.sh
source "$NATIVE_CONTEXT/run.sh"
# shellcheck source=scripts/lib/dev-https-browser-stage.sh
source "$REPO/scripts/lib/dev-https-browser-stage.sh"

PROOF_ROOT=$REPO/.dev/native-proof
ORIGIN=https://localhost:20443/
RUN=
EVIDENCE_OUT=

usage='usage: run-native.sh <CA-input-directory> <spec-input-directory> <evidence-directory> [mode] [workflow-mode] [MCP-browser-directory] [MCP-credential-file]'

keep_evidence() {
  local file target
  [ -n "$EVIDENCE_OUT" ] && [ -d "$RUN/evidence" ] || return 0
  while IFS= read -r -d '' file; do
    target=$EVIDENCE_OUT/${file#"$RUN/evidence/"}
    [[ ${file##*/} =~ ^[a-z0-9-]+\.json$ ]] || continue
    [ "$(browser_stat s "$file")" -le 16384 ] || continue
    install -d -m 0700 "${target%/*}" && install -m 0600 "$file" "$target" || return 1
  done < <(find "$RUN/evidence" -maxdepth 2 -type f -print0)
}

remove_run() {
  local directory=$RUN
  RUN=
  [ -z "$directory" ] || rm -rf -- "$directory"
}

cleanup() {
  local result=$?
  if [ -n "$RUN" ]; then
    keep_evidence || result=1
    remove_run || { printf 'dev-https-browser: cannot remove the run directory\n' >&2; result=1; }
  fi
  exit "$result"
}

require_admitted_commit() {
  local dirty path
  dirty=$(git -C "$REPO" status --porcelain --untracked-files=normal) ||
    fail 'cannot inspect the candidate'
  [ -z "$dirty" ] || fail 'native proofs require a clean commit'
  git -C "$REPO" rev-parse --verify 'HEAD^{commit}'
}

# admitted_source_sha256 hashes the spec sources as HEAD holds them.
admitted_source_sha256() {
  local path
  install -d -m 0700 "$RUN/admitted"
  for path in "${SPEC_SOURCES[@]}"; do
    git -C "$REPO" show "HEAD:deploy/dev-https-browser/$path" >"$RUN/admitted/$path" || return 1
  done
  dev_https_browser_archive_sha256 "$RUN/admitted" "${SPEC_SOURCES[@]}"
}

require_health() {
  bash "$REPO/scripts/dev-https.sh" status >/dev/null || fail 'the HTTPS stack is not healthy'
}

native_run() {
  [ "$#" -ge 3 ] && [ "$#" -le 7 ] || fail "$usage"
  local input=$1 spec_input=$2 evidence=$3 mode=${4:-auth}
  local workflow_mode=${5:-} browser_dir=${6:-} credential=${7:-}
  require_valid_mode "$mode"
  ! mode_is_totp_production "$mode" || fail 'production proofs run only in the container runner'
  if [ "$mode" = mcp-sdk ]; then
    [ "$workflow_mode" = local ] || fail 'the native runner refuses production mcp-sdk proofs'
    [ -n "$browser_dir" ] && [ -n "$credential" ] ||
      fail 'mcp-sdk mode requires an MCP browser directory and credential file'
  else
    [ -z "$workflow_mode$browser_dir$credential" ] ||
      fail 'MCP arguments are only accepted for mcp-sdk mode'
  fi
  [ "$(uname -s)" = Darwin ] || fail 'the native runner is for macOS; Linux uses run.sh'
  [ "$(uname -m)" = arm64 ] || fail 'the native runner requires Apple silicon'
  [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || true)" != 1 ] ||
    fail 'Rosetta is not supported'

  local uid path input_entries
  uid=$(id -u)
  [ "$uid" -ne 0 ] || fail 'host runner must be non-root'
  for path in "$input" "$spec_input" "$evidence"; do
    [[ $path = /* ]] && [ -d "$path" ] && [ ! -L "$path" ] ||
      fail 'run directories must be absolute real directories'
    [ "$(browser_stat u "$path")" = "$uid" ] && [ "$(browser_stat a "$path")" = 700 ] ||
      fail 'run directories must be private and owned'
  done
  [ -z "$(browser_has_entry "$evidence")" ] || fail 'evidence output must start empty'
  input_entries=$(browser_entries "$input")
  [ "$input_entries" = "$(mode_input_entries "$mode")" ] || fail "$(mode_input_diagnostic "$mode")"
  for path in "$input"/*; do
    [ -f "$path" ] && [ ! -L "$path" ] && [ "$(browser_stat u "$path")" = "$uid" ] &&
      [ "$(browser_stat a "$path")" = 600 ] && [ "$(browser_stat h "$path")" = 1 ] ||
      fail 'run inputs must be private single-link files'
  done
  validate_mode_input_files "$mode" "$input" "$uid"
  validate_spec_dir "$spec_input" "$uid"
  if [ "$mode" = mcp-sdk ]; then
    validate_mcp_browser_dir "$browser_dir" "$uid"
    validate_mcp_credential_file "$credential" "$uid"
  fi
  local -a shard_env=()
  add_shard_env shard_env '' "$mode"

  local head source_sha admitted_sha node_bin
  head=$(require_admitted_commit)
  node_bin=$(command -v node) || fail 'node is required'
  node_bin=$(platform_realpath "$node_bin")
  local -a revisions=()
  local found
  found=$(PLAYWRIGHT_BROWSERS_PATH=$PROOF_ROOT/browsers \
    "$node_bin" "$NATIVE_CONTEXT/native-browsers.mjs" check "$REPO/.tool-versions") ||
    fail 'the browser installation was refused'
  mapfile -t revisions <<<"$found"
  require_health

  trap cleanup EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  EVIDENCE_OUT=$evidence
  # A short path keeps Chromium's profile socket under the macOS limit (unix(4)).
  RUN=$(mktemp -d /private/tmp/aboutme-proof.XXXXXX)
  install -d -m 0700 "$RUN/home" "$RUN/tmp" "$RUN/input" "$RUN/spec" "$RUN/evidence" \
    "$RUN/probes" "$RUN/profile" "$RUN/empty-profile"
  source_sha=$(dev_https_browser_archive_sha256 "$spec_input" "${SPEC_SOURCES[@]}") ||
    fail 'cannot hash the staged spec sources'
  admitted_sha=$(admitted_source_sha256) || fail 'cannot read the admitted spec sources'
  [ "$source_sha" = "$admitted_sha" ] || fail 'staged spec sources differ from the commit'
  for path in "$input"/*; do
    install -m 0600 "$path" "$RUN/input/${path##*/}"
  done
  for path in "${SPEC_SOURCES[@]}"; do
    install -m 0400 "$spec_input/$path" "$RUN/spec/$path"
  done
  install -m 0400 "$NATIVE_CONTEXT/package.json" "$RUN/spec/package.json"
  ln -s "$NATIVE_CONTEXT/node_modules" "$RUN/spec/node_modules"

  local -a clean_env=(env -i
    "PATH=${node_bin%/*}:/usr/bin:/bin"
    "HOME=$RUN/home" "TMPDIR=$RUN/tmp" LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8 TZ=UTC
    "PLAYWRIGHT_BROWSERS_PATH=$PROOF_ROOT/browsers")

  local plan spec test_count invert
  local -a planned=()
  plan=$("$node_bin" "$NATIVE_CONTEXT/native-catalogue.mjs" --plan "$mode" \
    "$([ "$mode" != totp ] || printf '%s' "${ABOUTME_TOTP_SHARD-}")") ||
    fail 'the mode has no native proof'
  mapfile -t planned <<<"$plan"
  spec=${planned[0]} test_count=${planned[1]} invert=${planned[2]-}
  local message
  for message in "${planned[@]:3}"; do printf '%s\n' "$message"; done

  local report=- status=0
  if [ "$test_count" -gt 0 ]; then
    bash "$NATIVE_CONTEXT/native-certs.sh" "$RUN/probes" || fail 'cannot create probe certificates'
    install -m 0600 "$RUN/probes/probe-root.crt" "$RUN/input-probe-root.crt"
    printf 'dev-https-browser: attended: %s\n' \
      'in the Chrome window open Local certificates, Custom, Installed by you, Trusted Certificates' \
      'choose Import for each file below, press Cmd+Shift+G to type a path, then quit the window' \
      "$RUN/input/caddy-root.crt" "$RUN/input-probe-root.crt"
    bash "$REPO/scripts/run-owned.sh" --timeout 600 -- "${clean_env[@]}" \
      "$node_bin" "$NATIVE_CONTEXT/native-trust.mjs" bootstrap "$RUN/profile" ||
      fail 'Native browser CA trust unavailable'
    bash "$REPO/scripts/run-owned.sh" --timeout 180 -- "${clean_env[@]}" \
      "$node_bin" "$NATIVE_CONTEXT/native-trust.mjs" admit "$RUN/profile" \
      "$RUN/empty-profile" "$RUN/probes" "$ORIGIN" ||
      fail 'Native browser CA trust unavailable'

    report=$RUN/report.json
    local -a proof_env=(
      "ABOUTME_BROWSER_MODE=$mode" ABOUTME_PROOF_NATIVE=1
      "ABOUTME_PROOF_INPUT_DIR=$RUN/input"
      "ABOUTME_PROOF_EVIDENCE_DIR=$RUN/evidence"
      "ABOUTME_PROOF_TEMP_DIR=$RUN/tmp"
      "ABOUTME_PROOF_PROFILE_DIR=$RUN/profile"
      "NODE_EXTRA_CA_CERTS=$RUN/input/caddy-root.crt"
      "PLAYWRIGHT_JSON_OUTPUT_NAME=$report")
    if [ "$mode" = mcp-sdk ]; then
      proof_env+=("ABOUTME_MCP_BROWSER_DIR=$browser_dir" ABOUTME_MCP_WORKFLOW_MODE=local
        "ABOUTME_PROOF_MCP_BROWSER_DIR=$browser_dir"
        "ABOUTME_PROOF_MCP_CREDENTIAL_FILE=$credential")
    fi
    local -a selection=("$spec.spec.ts")
    [ -z "$invert" ] || selection+=(--grep-invert "$invert")
    local limit=1200
    case $mode in
    totp) limit=2400 ;;
    second-factor) limit=1800 ;;
    esac
    bash "$REPO/scripts/dev-https.sh" guard -- \
      bash "$REPO/scripts/run-owned.sh" --timeout "$limit" -- \
      "${clean_env[@]}" "${proof_env[@]}" "${shard_env[@]}" \
      "$node_bin" "$RUN/spec/node_modules/@playwright/test/cli.js" test \
      --config "$RUN/spec/playwright.config.ts" "${selection[@]}" --reporter=line,json \
      >"$RUN/playwright.log" 2>&1 || status=$?
  fi

  local evidence_name= evidence_limit= proof_name= evidence_extra_name= evidence_extra_limit=
  mode_proof "$mode"
  if [ "$status" -ne 0 ]; then
    grep -E '^proof guard: reason=[a-z-]+ samples=[0-9]+$' "$RUN/playwright.log" >&2 || true
    report_failed_stages "$mode" "$RUN/playwright.log"
    fail "$proof_name proof failed; volatile browser output was withheld"
  fi

  # Guides alone run natively in public mode, so its hydration evidence has no writer.
  if [ "$test_count" -gt 0 ] && [ "$mode" != public ] && [ "$mode" != mcp-sdk ]; then
    local shard dir
    local -a shards=('')
    if [ "$mode" = totp ] && [ -n "${ABOUTME_TOTP_SHARD-}" ]; then
      IFS=, read -ra shards <<<"$ABOUTME_TOTP_SHARD"
    fi
    for shard in "${shards[@]}"; do
      dir=$RUN/evidence${shard:+/$shard}
      validate_evidence_file "$dir/$evidence_name" "$uid" "$evidence_limit" 'browser evidence'
      "${clean_env[@]}" "${shard_env[@]}" "$node_bin" "$NATIVE_CONTEXT/verify-evidence.mjs" \
        "$mode" "$dir/$evidence_name" || fail 'browser evidence has invalid schema'
      [ -z "$evidence_extra_name" ] ||
        validate_evidence_file "$dir/$evidence_extra_name" "$uid" "$evidence_extra_limit" \
          'browser timing evidence'
    done
  fi

  require_health
  [ "$(require_admitted_commit)" = "$head" ] &&
    [ "$(dev_https_browser_archive_sha256 "$RUN/spec" "${SPEC_SOURCES[@]}")" = "$source_sha" ] ||
    fail 'sources changed during the proof'

  env "PROOF_SOURCE_SHA256=$source_sha" \
    "PROOF_MANIFEST_SHA256=$(platform_sha256sum "$NATIVE_CONTEXT/spec-sources.txt" | awk '{print $1}')" \
    "PROOF_DEPENDENCIES_SHA256=$(platform_sha256sum "$NATIVE_CONTEXT/pnpm-lock.yaml" | awk '{print $1}')" \
    "PROOF_CHROMIUM_REVISION=${revisions[0]}" "PROOF_WEBKIT_REVISION=${revisions[1]}" \
    "${shard_env[@]}" \
    "$node_bin" "$NATIVE_CONTEXT/native-evidence.mjs" "$mode" "$report" \
    "$RUN/native-evidence.json" || fail 'native evidence is incomplete'

  keep_evidence || fail 'cannot retain the evidence'
  install -m 0600 "$RUN/native-evidence.json" "$evidence/native-evidence.json"
  remove_run || {
    rm -f -- "$evidence/native-evidence.json"
    fail 'cannot remove the run directory'
  }
  printf 'PARTIAL: dev-https-browser %s proof: PASS on native macOS\n' "$proof_name"
}

native_run "$@"
