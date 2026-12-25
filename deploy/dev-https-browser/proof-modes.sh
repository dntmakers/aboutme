#!/usr/bin/env bash

# mode_proof sets the caller's evidence_name, evidence_limit, proof_name, spec,
# evidence_extra_name and evidence_extra_limit.
# shellcheck disable=SC2034
mode_proof() {
  case $mode in
  auth) evidence_name=auth-proof.json evidence_limit=4096 proof_name=authentication spec=auth.spec.ts ;;
  transport) evidence_name=transport-proof.json evidence_limit=4096 proof_name=transport spec=transport.spec.ts ;;
  editor) evidence_name=editor-proof.json evidence_limit=8192 proof_name=editor spec=editor.spec.ts ;;
  public) evidence_name=public-proof.json evidence_limit=4096 proof_name=public spec=public.spec.ts ;;
  password-auth) evidence_name=password-proof.json evidence_limit=4096 proof_name=password-authentication spec=password-auth.spec.ts ;;
  mcp) evidence_name=mcp-proof.json evidence_limit=4096 proof_name='MCP agent access' spec=mcp.spec.ts ;;
  mcp-ts-sdk) evidence_name=mcp-ts-sdk-proof.json evidence_limit=4096 proof_name='MCP TypeScript SDK compatibility' spec=mcp-ts-sdk.spec.ts ;;
  entry) evidence_name=entry-proof.json evidence_limit=4096 proof_name='entry flow' spec=entry.spec.ts ;;
  publish) evidence_name=publish-proof.json evidence_limit=8192 proof_name='native HTTPS publish, discovery, and revocation' spec=publish.spec.ts ;;
  shared-review) evidence_name=shared-review-proof.json evidence_limit=4096 proof_name='feedback on a published resume' spec=shared-review.spec.ts ;;
  exports) evidence_name=exports-proof.json evidence_limit=8192 proof_name=exports spec=exports.spec.ts ;;
  privacy) evidence_name=privacy-proof.json evidence_limit=8192 proof_name='account privacy' spec=privacy.spec.ts ;;
  sample-start) evidence_name=sample-start-proof.json evidence_limit=4096 proof_name='register and start a resume from a sample' spec=sample-start.spec.ts ;;
  linkedin) evidence_name=linkedin-proof.json evidence_limit=8192 proof_name='LinkedIn sign-in' spec=linkedin.spec.ts ;;
  linkedin-import) evidence_name=linkedin-import-proof.json evidence_limit=8192 proof_name='LinkedIn import' spec=linkedin-import.spec.ts ;;
  second-factor) evidence_name=passkey-second-factor-proof.json evidence_limit=8192 proof_name='passkey second factor' spec=second-factor.spec.ts ;;
  second-factor-disabled) evidence_name=passkey-enrollment-disabled-proof.json evidence_limit=8192 proof_name='disabled passkey enrollment' spec=second-factor.spec.ts ;;
  totp) evidence_name=totp-second-factor-proof.json evidence_limit=8192 evidence_extra_name=totp-timing.json evidence_extra_limit=4096 proof_name='authenticator-app second factor' spec=totp.spec.ts ;;
  totp-disabled) evidence_name=totp-enrollment-disabled-proof.json evidence_limit=8192 proof_name='disabled authenticator-app enrollment' spec=totp.spec.ts ;;
  totp-prod-flag-off)
    proof_name='production TOTP flag-off proof'
    spec=totp-production.spec.ts
    ;;
  totp-prod-enabled) proof_name='production TOTP enabled proof' spec=totp-production.spec.ts ;;
  totp-prod-cleanup) proof_name='production TOTP cleanup' spec=totp-production.spec.ts ;;
  hostops-prod-totp) proof_name='production TOTP rotation' spec=host-operations-production.spec.ts ;;
  hostops-prod-view-pass) proof_name='production view-pass rotation' spec=host-operations-production.spec.ts ;;
  mcp-sdk)
    proof_name='MCP SDK owner workflow browser handoff'
    spec=mcp-sdk.spec.ts
    ;;
  esac
}

report_failed_stages() {
  local mode=$1 log_file=$2
  case $mode in
  auth | transport | password-auth) return 0 ;;
  esac
  local -a bounded_stages=() failed_stages=()
  mapfile -t bounded_stages < <(
    grep -E "^${mode}-stage:[a-z0-9-]+$" "$log_file" || true
  )
  mapfile -t failed_stages < <(
    grep -E "^${mode}-stage:fail-[a-z0-9-]+$" "$log_file" | head -n 6 || true
  )
  if [ "${#failed_stages[@]}" -gt 0 ]; then
    printf 'dev-https-browser: %s\n' "${failed_stages[@]}" >&2
  elif [ "${#bounded_stages[@]}" -gt 0 ]; then
    printf 'dev-https-browser: %s\n' \
      "${bounded_stages[${#bounded_stages[@]} - 1]}" >&2
  fi
}
