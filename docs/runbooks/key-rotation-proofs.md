# Key rotation proofs

The browser proofs for TOTP and view-pass rotation run against
`https://aboutme.vn` from the operator's laptop. The
[proof design](../design/vietnam-host-operations-proofs.md) owns what each phase
proves. The [TOTP](totp-keys.md#key-rotation) and
[view-pass](production.md#key-rotations) sections own the host commands. A
person runs them; no agent or CI job does.

## Before the first production rotation

All of these are open:

- An independent reviewer approves the change and it is merged to `main`.
- A release at or above v0.10.9 has green CI, is deployed, and its host bundle
  is installed.
- On the pinned host runtime, outside production, a real Podman secret
  replacement reaches the recreated container, and a reboot in each rotation
  stage leaves the fence and marker behaving as the design states. The static
  tests stub Podman and systemd.
- The provider sign-in steps in the view-pass proof have passed once against the
  real provider pages. They have not run.

## Inputs

- A named fictional account. Never use the owner's account: a lost browser can
  lose every factor and recovery code, and no operator reset exists. For TOTP it
  has a password and no second factor. For view-pass it is a Google or LinkedIn
  account.
- A published resume. For view-pass it has sign-in-to-view, a photo and PDF
  download enabled.
- `.dev/host-operations/production-input/`, mode 0700, holding only
  `account.env`, mode 0600. For TOTP it sets `ABOUTME_TEST_EMAIL` and
  `ABOUTME_TEST_PASSWORD`. For view-pass it sets `PROVIDER` (`google` or
  `linkedin`), `PROVIDER_USERNAME` and `PROVIDER_PASSWORD`.
- A clean, current `main`, `DEPLOY_HOST`, `ABOUTME_INFRA_DIR`, no local
  development stack, and Cloudflare WARP off.

## Step list to approve

Approve the account, the slug, the rotation kind and these steps before the
first run. Users see 503 in each maintenance window.

1. `operations.sh plan totp-rotate` or `plan view-pass-rotate`.
2. `operations.sh apply <id> --confirm <text from the plan>`.
3. In a second terminal, run `bash scripts/host-operations-proof.sh <id> <slug>`
   and leave it running. The browser lasts 45 minutes, including the ten-minute
   wait.
4. `resume`. The script reports `prepared pass`. TOTP enrolls a temporary factor
   and signs in with it. View-pass keeps one pass in memory.
5. `resume` until `status` shows `maintenance`, then `resume` once more for the
   challenge. The script reports `maintenance pass`.
6. `resume` to switch. View-pass: the script reports `serving pass`; run
   `resume`, and go to step 9.
7. TOTP: `resume` until `status` shows `waiting`. The script reports
   `serving pass`. After ten minutes, `resume`, then `retire`.
8. TOTP: `resume` through the second window. The script reports
   `maintenance pass`, then `retired pass`. Run `resume`.
9. The script sees `closed`, removes its temporary factor, logs out and reports
   `cleanup pass`. Confirm it exits 0.

## When a proof does not pass

- A `fail` or an expired challenge changes nothing. Read the cause before you
  run `resume` for a new challenge.
- Do not interrupt the script during maintenance. Cleanup needs the site.
- `cleanup fail` leaves the temporary factor on the fictional account. Remove it
  with a passkey or recovery code if one exists; an operator cannot.
- If the browser is gone, start the script again. TOTP after the switch needs
  `--replacement-witness` and another factorless fictional account or a removed
  factor; that proves sign-in under the new ring, not an old factor. View-pass
  cannot recover its old pass: `abort` closes the request `unverified`.
