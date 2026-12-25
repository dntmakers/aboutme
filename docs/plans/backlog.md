# Backlog

Open items that outlived their shipped plans. One line each, with the evidence
that the item is still open. Delete a line when its work ships.

## Code

- [Local tooling](../design/local-tooling-simplification.md#owner-choices-and-combined-jobs), accepted 2026-11-01, still lacks the attended Mac acceptance of the native runner ([native development](../runbooks/native-development.md#native-macos-https-proofs)) and a first hosted run of the `server-runtime-smoke` job. Preserve exact-commit release CI.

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
