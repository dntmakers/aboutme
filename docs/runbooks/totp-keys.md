# Authenticator-app (TOTP) keys

Production TOTP uses release floor **v0.4.7, numeric 4007**. The
[production runbook](production.md) owns host deploys, flags, and the release
fence. [Key management](../design/totp-key-management.md) owns the key-ring
contract. [ADR 0017](../adr/0017-second-factor-authentication.md) owns the
choice.

## Bootstrap and enrollment

`DEPLOY_HOST=<host> bash deploy/vn/scripts/secrets.sh generate` creates the
missing active key in slot `a`. The host deployer reads `TOTP_ACTIVE_KEY_SLOT`
and `TOTP_PREVIOUS_KEY_SLOT` from `/etc/aboutme/flags.env` when rendering units.
Do not provision an unused previous slot ahead of need.

For first enablement, follow the
[release-fence order](production.md#passkey-release-fence): deploy a capable tag
with `TOTP_ENROLLMENT_ENABLED=false`, run the flag-off proof, activate the
floor, then set `TOTP_ENROLLMENT_ENABLED=true` and redeploy the same tag. Run
the enabled proof after that deploy. A failed redeploy leaves the floor raised;
fix forward with a capable tag.

## Key rotation

Status: the host commands need a live release of v0.10.9 or later and the
matching host bundle. Before the first rotation, complete every item and approve
the step list in [key rotation proofs](key-rotation-proofs.md).

A rotation has two short maintenance windows. Existing authenticator codes work
before and after each window. Read the
[rules](../design/vietnam-host-operations-keys.md) before you start.

Prepare:

- Install the reviewed bundle, then write the age recipient to
  `/etc/aboutme/operations.json` (root, mode 0600). Never put the age identity
  on the host.
- Set `ABOUTME_INFRA_DIR` to the owner's private `aboutme-infra` directory,
  outside the checkout.
- Confirm that no previous slot is configured. The plan refuses if one is, or if
  any credential or enrollment row uses another key.

```sh
export DEPLOY_HOST=<host> ABOUTME_INFRA_DIR=<private-directory>
bash deploy/vn/scripts/operations.sh plan totp-rotate
bash deploy/vn/scripts/operations.sh apply <id> --confirm 'rotate-totp:<id>:<tag>:<active-slot>:<next-slot>'
bash deploy/vn/scripts/operations.sh status <id>
```

Copy the confirmation from the plan. It expires after 15 minutes. Each command
prints one JSON object; an exit code of 0 means the command was accepted, not
that the rotation finished. When `status` shows `prepared`, start the proof
script in a second terminal and leave it running:

```sh
bash scripts/host-operations-proof.sh <id> <slug>
```

It asks the host for each challenge by itself and prints `<phase> pass`. Then
work through the rows in order. `resume` and `retire` print `refused` while the
last step still runs, without changing anything: wait a few seconds and repeat.

| `status` shows                                  | Wait for the script to print | Then run                                                                                                                                                                 |
| ----------------------------------------------- | ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `prepared`                                      | `prepared pass`              | `resume`. It saves the encrypted recovery copy, then opens the first maintenance window. Users see 503.                                                                  |
| `maintenance`                                   | `maintenance pass`           | `resume`. It switches the key and ends maintenance.                                                                                                                      |
| `serving`                                       | nothing                      | `resume`. It re-encrypts the rows.                                                                                                                                       |
| `reencrypting`                                  | nothing                      | `resume` again when the pass ended with an off-active count above 0 or null.                                                                                             |
| `waiting`                                       | `serving pass`               | `resume` at least ten minutes after the switch, for the second count. The JSON does not change. Then `retire`; if it still prints `refused`, wait and repeat both.       |
| `retiring` with `recoveryCopy.received` `false` | nothing                      | `resume`. It saves the second recovery copy, then opens the second maintenance window. Before this state appears, `recoveryCopy` still shows the first copy as received. |
| `maintenance` again                             | `maintenance pass`           | `resume`. It removes the old key from the app and ends maintenance.                                                                                                      |
| `retired`                                       | `retired pass`               | `resume`. The request closes and the script exits 0.                                                                                                                     |
| `closed` with outcome `complete`                | `cleanup pass`               | Finished. Keep the encrypted copies and `/etc/aboutme/secrets/archive` for at least the 30-day backup window.                                                            |

If the host finds a row on the old key when the second window opens, it keeps
serving and returns to `reencrypting`; continue from that row.

If a command loses its connection, read `status` and continue from its row.
Never edit the flags, the secrets, or `/srv/data/host-operations`, and never
clear the fence by hand. If a challenge expired, the script asks for a new one
with `verify`; if it does not, run `verify` yourself.

`abort` before the first key change returns to the old key. After the new ring
serves, `abort` closes the request `suspended` and keeps both keys. It refuses
between those points; run `resume`.

A decrypt failure stops at `reencrypting` with both keys configured. `abort` to
suspend, and let the account owner prove a passkey or recovery code and replace
or remove TOTP. An operator never deletes or rewrites a credential
([ADR 0003](../adr/0003-public-namespace-and-no-operator-surface.md)). Then
`resume` the same request.

While a request is suspended you may deploy a new release, change `flags.env`
and deploy it, or replace the database password secret. The key ring mappings
and key secrets must stay as they are. After any of these, `resume` refuses
until you bind the current state; `<new-tag>` is the live tag, also when it did
not change:

```sh
bash deploy/vn/scripts/operations.sh rebind <id> --confirm 'resume-totp:<id>:<new-tag>:<active-key-id>:<previous-key-id>'
```

A rotation that cannot start its release uses
[quiescent repair](production.md#repair-a-rotation-that-cannot-serve). A restore
that needs a retired key follows
[key recovery](production.md#restore-rotation-keys).

## TOTP unavailable

The host watcher checks `totp_unavailable` in the server journal. A key ID
outside `TOTP_ACTIVE_KEY`/`TOTP_PREVIOUS_KEY`, or an AES-GCM authentication
failure, returns `503 authentication_unavailable` for that TOTP row. Passkeys,
recovery codes, accounts without TOTP, and `/readyz` remain available.

On alert:

1. Read the closed `reason`: `unknown_key_id`, `key_id_overflow`, or
   `decrypt_failed`. Read the server journal on the host; never copy raw row
   data or secrets into reports.
2. For an unknown or overflowing key ID, compare the installed active and
   previous slots with the key-ring configuration. Confirm which key sealed the
   affected row before changing a slot.
3. A decrypt failure names the record kind and internal row ID. Do not retry
   automatically. Use the account-owner recovery path above.
4. Never widen the key ring, restore plaintext, or accept an unchecked code.
   Confirm the signal clears after the affected rows are fixed or removed.

## Production proofs

GitHub CI cannot observe the deployed fence, the enrollment flag, or the
production origin. The top manager runs each proof as the scripted Playwright
proof QA authors, using the pinned browser image from
`deploy/dev-https-browser/Dockerfile`, not a host install. No one drives the
browser by hand. The proof runner keeps Playwright's failure-page ARIA snapshots
(`error-context.md`) off, because a page snapshot could hold a secret; check
that switch again whenever the pinned Playwright version changes.

- After the flag-off deploy and before activation, run mode
  `totp-prod-flag-off`: health, existing sign-in without a second factor, and
  disabled enrollment.
- After activation and the flag-on redeploy, run mode `totp-prod-enabled`, using
  only the release's named fictional account: first enrollment, pending login,
  replacement (without the old-secret rejection), shared recovery, one pending
  row proving passkey coexistence across both locales and completed with TOTP,
  and removal. The hosted proof (`totp.spec.ts`) covers replay, concurrency,
  step skew, and old-secret rejection; production has only one account, so
  `totp-prod-enabled` stays within its per-account pending budget
  (`secondFactorAttemptAccountLimit`,
  apps/server/internal/auth/second_factor_handlers.go) by spending at most 8
  admitted attempts.

Each proof reads the fictional account from the owner-only ignored file
`.dev/v0.4.7/production-input/account.env`, mounted read-only, computes TOTP
codes and reads the setup secret and recovery codes into process memory only,
and prints only fixed step names and outcomes; no assertion prints a secret,
URI, code, or password.

Run each mode with the wrapper, directly and without another lock around it:

```sh
scripts/totp-production-proof.sh totp-prod-enabled
```

Until wrapper integration, the command retains the existing RSS/nice watchdog.
The accepted [tooling change](../design/local-tooling-simplification.md) removes
that laptop enforcement while preserving the production-proof lock, timeout,
custody, and container limits. The wrapper refuses while another local check
holds the shared lock or a development stack is active. It takes the lock
without blocking and holds it until it exits; no child inherits the lock. It
requires the account file with mode 0600 and never reads it. It builds the
pinned image once, stages the exact production spec files into an owner-only
temporary directory, runs `deploy/dev-https-browser/run.sh` under a 60-minute
timeout, and removes the staging directory on every exit. Evidence goes to
`.dev/v0.4.7/production-evidence`, which must start empty.

The container runs with a 2 GiB hard memory limit, no swap, and two CPUs
(`--memory=2g --memory-swap=2g --cpus=2`), an isolated browser profile on the
container tmpfs, and no local product stack. On success, failure, a blocker, or
browser exit, the `finally` path removes only that account's proof factors,
recovery plaintext, and proof sessions, deletes the tmpfs output directory, then
logs out. If cleanup cannot finish, the next action is the same command with
mode `totp-prod-cleanup`. A missing wrapper, lock, container limit, image, or
account file blocks the proof. Never install a host production runner, use a
browser without container limits, or use the owner's own account. The pending
native local runner refuses production modes and does not change this procedure.

## Forward fix

A rollback runs through the same fence-aware `deploy.sh` and is rejected below
the fence minimum, the same as a forward deploy. Once TOTP enrollment has ever
been possible in production, rolling back below 4007 is a forward fix or
privileged administration, not a supported rollback; see
[the release fence](production.md#passkey-release-fence). A migration applied by
a v0.4.7 release makes rollback unsafe regardless of the TOTP floor; fix forward
with a new release, or restore the database from the host's pgBackRest backups.
