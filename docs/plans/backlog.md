# Backlog

Open items that outlived their shipped plans. One line each, with the evidence
that the item is still open. Delete a line when its work ships.

## Code

- [Local tooling](../design/local-tooling-simplification.md#owner-choices-and-combined-jobs), accepted 2026-11-01, still lacks the attended Mac acceptance of the native runner ([native development](../runbooks/native-development.md#native-macos-https-proofs)) and a first hosted run of the `server-runtime-smoke` job. Preserve exact-commit release CI.
- The mobile app must not ship before branch `fix/mobile-round2` is finished; the owner postponed the app on 2026-12-26. A review found account data left on the phone when the app is killed during sign-out or account deletion, an automatic resend that can overwrite a newer version, a queued diary entry that stops sending once it is opened, fields hidden by the keyboard, an empty PDF after Android ends the app in the save dialog, and a publish button that keeps a resume private. The fixes are written there and untested.
- The Privacy Policy describes browsers only. Before app sign-in is switched on (`NATIVE_APP_ENABLED`), it must describe app sign-in and the app's local copy; the [text is ready](../design/mobile-delivery.md#privacy-text-before-the-switch). Blocked by the same postponement of the app.

## Vietnam production

- No run has shown that a real Podman secret replacement reaches the recreated server container during a [key rotation](../runbooks/key-rotation-proofs.md#before-the-first-production-rotation); the static tests stub Podman. Blocked by a non-production host with the pinned Podman and systemd.
- No run has rebooted a host in each key-rotation stage and checked the fence, the key-change marker and the served units afterwards; the static tests simulate the [reboot](../runbooks/key-rotation-proofs.md#before-the-first-production-rotation). Blocked by the same non-production host.
- The provider sign-in steps of the view-pass [browser proof](../runbooks/key-rotation-proofs.md#before-the-first-production-rotation) have never run against the real Google or LinkedIn pages. Blocked by a named fictional account at one of those providers.
- [Pull deployment](../design/production-pull-deploy/README.md#release-order-and-owner-decisions) is built up to durable state and stays off. The Ansible step (`feat/pull-ansible`) and the host verifier (`feat/pull-verifier`) wait on their branches for review; execution and the approval workflow are not started. Enrollment must refuse while `/var/lib/aboutme/database-change.json` exists, because an enrolled host refuses the laptop deploy that would clear it. The verifier refuses every rollback until a page names the reviewed compatibility record's place and shape. Blocked by the owner's decision to go on.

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
