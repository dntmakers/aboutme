# Production

Production serves `https://aboutme.vn` on one GreenNode host in Vietnam under
[ADR 0026](../adr/0026-vietnam-hosted-production.md). The
[Vietnam production design](../design/vietnam-production.md) owns the topology.
Cutover completed on 2026-10-11 with v0.7.3.

## Access and state

SSH uses `aboutme-admin` on TCP 22922, with the owner's `ssh-ed25519` key and
`sudo`. Root and password login are disabled. CrowdSec bans SSH attacks. The
GreenNode web console provides break-glass access.

Set `DEPLOY_HOST` to the host's floating IP for laptop scripts. `SSH_PORT`
defaults to 22922. OpenTofu lives in `deploy/vn/prod`; ignored `backend.hcl` and
`prod.tfvars` hold backend and environment settings. State is encrypted on
GreenNode vStorage. Follow the [host guide](../../deploy/vn/README.md) for
credentials, quotes, and host installation.

Read the installed release and unit state on the host:

```sh
sudo /usr/local/lib/aboutme/deploy-host.sh - - release-json
sudo systemctl status aboutme-caddy aboutme-server aboutme-web
```

`/var/lib/aboutme/release.json` records the installed tag and image digests.
Unit state and `/readyz` establish whether that release serves. Root-only host
operation state and audit live on the mounted data volume under
`/srv/data/host-operations/`; never copy personal audit into CI or the journal.

## Cloudflare DNS

Cloudflare provides DNS-only records on the Free plan. Apex and `www` A records
point to the floating IP with TTL 300. The separate OpenTofu root
`deploy/vn/dns/` owns the records. Follow the [DNS runbook](dns.md) for the
record inventory and Cloudflare DNSSEC. The owner adds Cloudflare's DS record at
the `.vn` registrar.

Caddy terminates TLS on 443 with Let's Encrypt, using ACME HTTP-01 on port 80 or
TLS-ALPN-01 on 443, Caddy's default challenges. DNS must point at the host
before the edge starts so validation can reach it. Production uses
`EDGES=direct`: Caddy takes the socket address, strips forwarding headers, and
emits one `X-Real-IP` to Go on loopback. Coraza and CrowdSec run on the host.

## Secrets

The [secrets and flags runbook](secrets.md) owns secret files, imports and
rotations, feature flags in `/etc/aboutme/flags.env`, and the mail sender.

## Deploy

The [production deploy runbook](deploy.md) owns release eligibility, the
deployer's steps, failed deploys, rollback, and the passkey release fence.

## Host operations

Follow the [CrowdSec privacy notice runbook](crowdsec-privacy-notice.md) for
first adoption, initial reconciliation, notification, and activation. The
existing production campaign is complete; do not resend it or recapture its
cohort for the storage transition.

Account deletion works on any eligible release from v0.7.9 on, once the current
reviewed host bundle is installed. Follow the
[account-deletion runbook](account-delete.md) for confirmation, closed output,
unknown-outcome recovery, public proof, and physical cleanup. Operations use
pinned SSH as `aboutme-admin`; their target and confirmation arrive only through
stdin to a fixed root entry point. Saved status never starts work.

The request service survives SSH loss and never restarts automatically. Resume
proves its old unit, containers, and matching database backends stopped before
reconciliation. An unresolved write retains the operation fence and capacity.
Known, quiescent deletion releases them before public proof and the media sweep.
The daily `aboutme-operation-retention.timer` erases expired personal evidence
at 180 days; abort can close an evidence-expired request only after quiescence.
Ordinary installation refuses unresolved requests and preserves saved state.

### Key rotations

Rotations need a live release of v0.10.9 or later and the matching host bundle.
Before the first one, complete every item and approve the step list in
[key rotation proofs](key-rotation-proofs.md).

- **Units:** install the bundle before you deploy that release. `plan` refuses
  until a deploy renders the current Caddy unit; redeploy the live tag to do so.
- **Flags:** `plan` and `apply` refuse if `flags.env` differs from what the app
  last started with, or the deployer's checks fail. Redeploy the live tag first.
- **TOTP:** follow [TOTP key rotation](totp-keys.md#key-rotation).
- **View pass:** ends every viewer's pass at once. Account sessions stay. It
  uses the same preparation, recovery copy, and `status` and `resume` loop, with
  one maintenance window and no `retire`:

```sh
bash deploy/vn/scripts/operations.sh plan view-pass-rotate
bash deploy/vn/scripts/operations.sh apply <id> --confirm 'end-all-view-passes:<id>:<tag>'
```

The view-pass proofs keep one old pass and compare it with a fresh one after the
change. If that old pass is lost or expires, run `abort`: the new key stays live
and the request closes `unverified`. Plan another rotation to get the proof. The
old key never returns.

After every completed or `unverified` rotation, replace the encrypted secrets
copy in `aboutme-infra`, using a fresh output path:

```sh
bash deploy/vn/scripts/secrets.sh age-copy "$AGE_RECIPIENT" "$ENCRYPTED_BACKUP"
```

An older copy lacks the current TOTP key. The copy never contains
`view-pass-key`, but one taken before v0.10.9 can: never restore that file. On a
rebuilt host, `secrets.sh generate` makes a fresh key.

### Repair a rotation that cannot serve

Use this only when `resume` cannot start the saved release or the installed
runner is broken. The fence and maintenance page stay up throughout.

1. From clean, current reviewed `main` with green CI, write the bundle on the
   laptop. Name a new tag only when the image must change; the script then
   checks its eligibility, digests and provenance:

   ```sh
   bundle=$(mktemp -d)
   bash deploy/vn/scripts/repair-bundle.sh "$bundle" '<reason>' [<new-tag>]
   ```

2. Copy it to a new root-only directory on the host:

   ```sh
   tar -C "$bundle" -cf - . | ssh -p "${SSH_PORT:-22922}" "aboutme-admin@$DEPLOY_HOST" \
     'sudo sh -c "umask 077 && mkdir /root/rotation-repair && tar -C /root/rotation-repair --no-same-owner -xf -"'
   ```

3. On the host, pull the new images, if any, then apply:

   ```sh
   sudo jq -r '.release | select(.) | .server_image, .web_image, .caddy_image' /root/rotation-repair/repair.json |
     sudo xargs -rn1 podman pull --quiet --arch amd64
   sudo bash /root/rotation-repair/operation-repair.sh apply <id> /root/rotation-repair
   ```

4. Restart the proof script if the image changed, then continue with `resume`
   from `maintenance`, which needs a new `maintenance pass`.
5. After `serving pass`, run `resume` once more, wait for it to stop, and record
   the result before `retire`. In the second TOTP window, or for a view pass,
   record it after the request closes:

   ```sh
   sudo /usr/local/lib/aboutme/operation-repair.sh verify <id>
   ```

A refusal names its reason; before the first key change it also leaves `abort`
available. A failed repair keeps the fence: run the same command with the same
bundle. Repair never changes a key or the release floor. When the request
closes, remove `/root/rotation-repair` and `$bundle`.

## Failed deploy

See [failed deploy](deploy.md#failed-deploy).

## Rollback

See [rollback](deploy.md#rollback).

## Passkey release fence

See [passkey release fence](deploy.md#passkey-release-fence).

## Backups and restore

PostgreSQL 18 runs on the encrypted data volume and listens only on
`/run/postgresql`. pgBackRest archives WAL to an encrypted private GreenNode
vStorage repository in HCM04. It keeps 30 days by time, runs a full backup
weekly, a differential daily, and backup verification weekly. Deploys add
incremental backups. `archive_timeout=60s` bounds normal WAL shipping delay.

RDS was deleted without a final snapshot on 2026-10-11. Production data lives
only on the Vietnam host and its pgBackRest backups in GreenNode vStorage. There
is no AWS recovery copy.

The quarterly [restore drill](../../deploy/vn/README.md#restore-drill) restores
the latest backup and a point-in-time target in a throwaway container on the
owner's laptop, as the [design](../design/restore-drill.md) describes. Do not
claim a completed drill from backup configuration alone. It reads the repository
and touches nothing in production. Nothing prints row data, a key, or the
decrypted archive, and the temporary directory and container go away on failure
too.

### Restore rotation keys

A database restore can need a TOTP key that a rotation retired. Under
maintenance, on the restored host, decrypt a retained recovery copy with the
separately held age identity. Pipe the plaintext into a new root-only directory
on the encrypted secrets mount; never write it to a terminal or another path:

```sh
sudo install -d -m 0700 /etc/aboutme/secrets/restore
<decrypt-command> | sudo /usr/local/lib/aboutme/operation-archive.sh unpack /etc/aboutme/secrets/restore
<key-id-query> | sudo /usr/local/lib/aboutme/operation-archive.sh ring /etc/aboutme/secrets/restore
```

`<key-id-query>` prints the distinct key IDs of every credential and enrollment
row, including expired enrollments, and nothing else. `ring` prints the active
and previous slots to install, or refuses when the copy does not cover those
rows. Then try another retained copy; never combine two. The archive restores no
view-pass key: generate a new one. Follow the
[restore contract](../design/vietnam-host-operations-recovery.md#recovery-archive)
before the host serves. Delete the directory before you run `age-copy`.

The
[CrowdSec reset procedure](crowdsec-postgresql.md#reset-after-a-cluster-restore)
requires the operator to discard restored attack data, statistics, and
registrations before consumer restart. Whole-cluster backups include CrowdSec
under its accepted recovery and expiration policy.

## Alarms

GreenNode vMonitor check `aboutme-readyz` is the site-down alarm. It sends GET
`https://aboutme.vn/readyz` every minute from public locations `SYNTT-VN-HCM01`
and `SYNTT-VN-HAN01`, with a 10-second timeout. The default assertion fails on
4xx or 5xx responses. Three consecutive failures at either location trigger an
alarm. In-alarm, Up, and Undetermined notifications go to Telegram channel
`aboutme-alerts`, which targets the owner's private alert group.

To confirm delivery safely, create a temporary check against a URL that returns
404, using the same locations, failure threshold, and Telegram channel. Wait for
its In-alarm notification to reach the owner, record the receipt time, then
delete the temporary check. Do not interrupt production to test delivery.

The Basic Synthetic Test quota is free. The server refuses provider auto-renew
for free packages. Pro and Enterprise packages are disabled. Telegram needs no
notification quota; each send increments the synthetic usage counter's Telegram
count.

| Quota                | Allowance | Expiry recorded 2026-11-24 (UTC) |
| -------------------- | --------- | -------------------------------- |
| Synthetic Test Basic | 10 checks | 2026-12-31T06:54:54Z             |

The [renewal workflow](../design/vmonitor-quota-renewal.md) runs twice daily and
supports manual dispatch. The next seven-day renewal window opens at
2026-12-24T06:54:54Z. The [2026-11-24 run][first-renewal] extended the previous
expiry by 30 days at 0 VND without changing the start time.

Follow the design's hold procedure before renewing outside the workflow:

1. Open the vMonitor console, then **Quota & Usage**.
2. Select **Synthetic test** and renew the free Basic quota. The pinned
   `vngcloud` CLI in the renewal design is also available.
3. Confirm the quota is active and record its new expiry date.

A lapsed synthetic quota stops checks. If it lapses, recover Basic from trash at
0 VND, confirm it is active, and record the new expiry. Deleting the synthetic
quota deletes all checks, so recreate them from a saved configuration.

[first-renewal]: https://github.com/dntmakers/aboutme/actions/runs/45344021804

[`.github/workflows/uptime.yml`](../../.github/workflows/uptime.yml) is a slower
backstop. It requests a five-minute schedule, tries `/readyz` three times, 20
seconds apart, and passes only on HTTP 200. A failed run makes GitHub email the
account that last changed the cron line. Scheduled runs have arrived 3 to 10
hours apart. GitHub can delay or drop scheduled runs and disables scheduled
workflows in public repositories after 60 days without repository activity.
Check its enabled state and run history after an idle period. See
[GitHub's schedule documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule).

### Host watcher

Host alarms use `aboutme-watch.timer`, `aboutme-watch.service`, and
`aboutme-alert@.service`. The watcher runs every five minutes and checks:

- Root and data volume use above 70%, failed units, and PostgreSQL on its
  socket.
- WAL archive failure, unreadable backups, and newest backup age at 26 hours.
- CrowdSec retention/vacuum timers and lease, CrowdSec alert counts, and
  malformed Coraza logs or unknown record kinds in the last hour.
- `totp_unavailable` in the server journal.

### Unit failures

Operation request and retention units also trigger `OnFailure=` alerts. Their
journal output contains no target or raw command diagnostics; inspect closed
status and the root-only audit for an operation outcome. Media sweep failures
leave physical cleanup pending.

Unit failures also trigger alerts through `OnFailure=`. `alert.sh` sends through
Telegram, at most once per condition per UTC day. A send failure removes the
stamp so a later call can retry. Alerts carry names and counts, never raw
journal lines or personal data. Read details on the host:

```sh
sudo journalctl -u aboutme-watch -u aboutme-server --since -30min
sudo systemctl list-timers 'aboutme-*'
```

### Coraza logs

Each watcher run journals hourly totals without sending an alert:

```sh
sudo journalctl -u aboutme-watch --since -1h -o cat
```

`coraza counts in the last hour: matches=N unparsed=N diagnostics=N` is the only
output, including zeros. Malformed logs or unknown record kinds still send a
`coraza-log-invalid` alert; inspect the WAF log format and reader on the host.

Coraza counts rule-match records, not distinct requests. Inspect current and
rotated serving and maintenance metadata logs on tmpfs at
`/run/aboutme/caddy-log/waf/` for timestamps, levels, message types, diagnostic
kinds, and rule IDs. Summarize only that metadata; never copy raw request data,
full URLs, messages, or credentials into alerts, issues, or notes. These records
do not prove response status or successful access. Check the configured Coraza
mode before treating a match as blocked.

### Host Telegram setup and rotation

Keep application SMTP and VNG's bot. The
[operator reference](../design/telegram-host-alerts.md#operator-reference)
covers the existing bot/group, reviewed installation, custody, and cleanup. On
the host:

```sh
sudo /usr/local/lib/aboutme/alert-transport.sh stage
```

On the trusted laptop, with `DEPLOY_HOST` exported:

```sh
bash deploy/vn/scripts/telegram-setup.sh
bash deploy/vn/scripts/secrets.sh age-copy "$AGE_RECIPIENT" "$ENCRYPTED_BACKUP"
```

On the host, require exit 0 and owner receipt in the intended group of the "🟢
aboutme · alert delivery test" message before confirmation:

```sh
sudo /usr/local/lib/aboutme/alert-telegram.sh --test </dev/null
sudo /usr/local/lib/aboutme/alert-transport.sh confirm-receipt --received
```

For rotation, coordinate token revocation with other senders and update only
local `TELEGRAM_BOT`; destination changes need owner approval. On the laptop:

```sh
bash deploy/vn/scripts/telegram-setup.sh --replace
```

Refresh encrypted custody as above, using a fresh output path. Keep Telegram
selected; do not run `stage`. On the host, require fresh owner receipt:

```sh
sudo /usr/local/lib/aboutme/alert-telegram.sh --test </dev/null
sudo /usr/local/lib/aboutme/alert-transport.sh confirm-receipt --received
```

For rollback, restore reviewed `/etc/aboutme/smtp.env` including `ALERT_TO`,
SMTP secrets, and `msmtp` first. On the host, switch and prove mail receipt:

```sh
sudo /usr/local/lib/aboutme/alert-transport.sh stage
sudo /usr/local/lib/aboutme/alert.sh "rollback-$(date -u +%s)" \
  'host alert rollback test' </dev/null
```

## Vulnerability scans

The [vulnerability scan runbook](vulnerability-scans.md) covers the weekly
security scan and explicit release dispatch.

## Reboot

Use the GreenNode API to reboot the server. Chromium's two-second version probe
timed out at boot; startup allows one timeout retry in a four-second probe
budget, plus joined teardown. Inspect the journal and fence before restarting
`aboutme-server`, then check public readiness.

If `/srv/data/host-operations/key-change.json` exists after a reboot, a key
change was interrupted. The app and the 503 page both stay down, while
PostgreSQL and CrowdSec run. Do not start units or remove the marker. Read the
request ID from `sudo /usr/local/lib/aboutme/fence.sh read`, then run
`operations.sh resume <id>`; it starts maintenance, finishes the change, and
starts the app. If that fails, use
[repair](#repair-a-rotation-that-cannot-serve).

If `/var/lib/aboutme/database-change.json` exists after a reboot, a deploy did
not finish its migration and the edge stays stopped. Do not remove the file;
follow [Failed deploy](deploy.md#failed-deploy).

## Healthy state

Healthy state has these properties:

- `aboutme-caddy`, `aboutme-server`, and `aboutme-web` are active;
  `aboutme-maintenance` is inactive.
- Public `/healthz` and `/readyz` return 200, and `www` redirects to the apex.
- The four job timers, backup timers, host watcher, and both CrowdSec
  maintenance timers are enabled and active, with normal scheduled passes
  observed.
- The fence has no operation lock or mutation marker between operations.
- vMonitor `aboutme-readyz` is healthy, the synthetic quota is active, and the
  uptime backstop is enabled with recent successful runs.
