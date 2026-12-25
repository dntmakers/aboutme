# Backlog

Open items that outlived their shipped plans. One line each, with the evidence
that the item is still open. Delete a line when its work ships.

## Code

- The render harness's photo fixture
  (`apps/web/app/pages/_harness/photo-fixture.ts`) is a truncated 192 × 192 PNG:
  only rows 0 to 74 decode, because row 75 carries an invalid filter byte, so
  every harness photo paints only the top 40.9 px of its 96 px box and leaves an
  empty area below it (found 2026-11-18 in the web layout review). Repair it in
  its own change and regenerate every golden and the public corpus html that
  carry it.

- [Local tooling](../design/local-tooling-simplification.md#owner-choices-and-combined-jobs),
  accepted 2026-11-01, still lacks: a native path in
  `scripts/mcp-owner-workflow.sh`, the attended Mac acceptance of the runner
  ([native development](../runbooks/native-development.md#native-macos-https-proofs)),
  and the `server-runtime-smoke` CI job (absent from
  `.github/workflows/ci.yml`). Preserve exact-commit release CI.

## Acceptance evidence gaps

- qa: retained production proof of fence state and TOTP with
  `scripts/totp-production-proof.sh totp-prod-enabled` (AC-SEC-007, AC-SEC-009);
  retain a Vietnam direct-edge probe that reaches Caddy at the host IP with the
  apex hostname and confirms Caddy uses the socket client address and strips
  spoofed forwarding headers. Evidence:
  `deploy/caddy/production/edges/direct.sites`. The probe closes AC-INF-001.
- AC-INF-012 to 014 (Vietnam edge, secret custody, alarms) are `LANDED` and each
  names its missing proof: the issued certificate chain and DNS-only records, a
  production listing of secret file modes and unit secret sets, and one
  delivered alert per channel. Collect them read-only with qa.
