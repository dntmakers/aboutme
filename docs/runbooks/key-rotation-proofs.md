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
- For TOTP the account owns the published resume below. The browser checks this
  before it enrolls a factor.
- A published resume. For view-pass it has sign-in-to-view, a photo and PDF
  download enabled.
- `.dev/host-operations/production-input/`, mode 0700, holding only
  `account.env`, mode 0600. For TOTP it sets `ABOUTME_TEST_EMAIL` and
  `ABOUTME_TEST_PASSWORD`. For view-pass it sets `PROVIDER` (`google` or
  `linkedin`), `PROVIDER_USERNAME` and `PROVIDER_PASSWORD`. Both also set
  `ABOUTME_TEST_IDENTITY=disposable-proof-account`, which states that losing the
  account is acceptable. The script refuses to start without that exact line.
- A clean, current `main`, `DEPLOY_HOST`, `ABOUTME_INFRA_DIR`, no local
  development stack, and Cloudflare WARP off.

## Step list to approve

Approve the account, the slug, the rotation kind and these steps before the
first run. Users see 503 in each maintenance window.

1. `operations.sh plan totp-rotate` or `plan view-pass-rotate`.
2. `operations.sh apply <id> --confirm <text from the plan>`. Read `status`
   until it shows `prepared`.
3. In a second terminal, run `bash scripts/host-operations-proof.sh <id> <slug>`
   and leave it running. Finish the steps within 45 minutes, including the
   ten-minute wait. Cleanup has a further 30 minutes. The script requests each
   challenge itself.
4. The script reports `prepared pass`. TOTP enrolls a temporary factor and signs
   in with it. View-pass keeps one pass in memory. Run `resume`: it saves the
   recovery copy and opens maintenance.
5. The script reports `maintenance pass`. Run `resume`: it switches the key and
   ends maintenance.
6. View-pass: the script reports `serving pass`. Run `resume`, and go to step 9.
7. TOTP: run `resume` until `status` shows `waiting`. The script reports
   `serving pass`. Ten minutes after the switch, run `resume`, then `retire`.
   Read `status` until it shows `retiring` with `recoveryCopy.received` `false`.
8. TOTP: run `resume`: it saves the second recovery copy and opens the second
   window. The script reports `maintenance pass`; run `resume`. The script
   reports `retired pass`; run `resume`.
9. The script sees `closed`, removes its temporary factor, logs out and reports
   `cleanup pass`. Confirm it exits 0.

## When a proof does not pass

- A `fail` or an expired challenge changes nothing. Read the cause before you
  run `resume` for a new challenge.
- Do not interrupt the script during maintenance. Cleanup needs the site.
- `cleanup fail`, or a message that the temporary factor remains, means the
  browser could not remove it. Follow
  [Recover a proof account](#recover-a-proof-account).
- After a [repair](production.md#repair-a-rotation-that-cannot-serve) with a new
  image, stop the script and start it again: it still proves the old image.
- If the browser is gone, start the script again. TOTP after the switch needs
  `--replacement-witness` and another factorless fictional account or a removed
  factor; that proves sign-in under the new ring, not an old factor. View-pass
  cannot recover its old pass: `abort` closes the request `unverified`.

## Recover a proof account

The browser keeps the authenticator seed only in memory and discards the
recovery codes. While it still runs, bring the site back to serving with
`resume`: cleanup retries for 30 minutes.

After the browser is gone, nobody can remove the factor or sign in to the
account.

1. Do not use the account again. Finish or abort the open rotation.
2. Delete it with [host account deletion](account-delete.md#when-to-use-it),
   which allows this use, with `account-delete show <slug>`. Check that the
   shown account is the proof account and that the slug list holds only its
   resumes. The deleted slugs stay reserved for 180 days.
3. Create a new fictional account with a new published resume for the next
   proof.
