# Production deploy

This runbook holds the deploy, failed-deploy, rollback, and release-fence steps
of the [production runbook](production.md), which owns access, host operations,
backups, alarms, and healthy state.

## Deploy

Use the [CrowdSec PostgreSQL runbook](crowdsec-postgresql.md) for host
installation, migration, verification, failure recovery, and cluster restore.

Use the current reviewed checkout's deployer. Publication and deployment share
`scripts/release-eligibility.sh`: the tag must be strict `vMAJOR.MINOR.PATCH`,
resolve to a commit on `main` fetched from the repository that
`scripts/lib/repository.sh` names (`dntmakers/aboutme`), and have a completed,
successful latest matching `ci.yml` push run on `main` for that exact commit.
When given an expected owner, the check also refuses a tag whose commit names
another owner in `scripts/lib/repository.sh`; a commit without that file names
`dannyota` ([repository transfer](../design/repository-transfer.md)). A branch
or manual run never counts. A newer pending, cancelled, or failed matching run
blocks an older success. Missing evidence or a fetch/API error also blocks.

The accepted
[tooling and display changes](../design/local-tooling-simplification.md) leave
this exact-commit release rule unchanged. After integration, full CI also
requires `server-runtime-smoke` startup/idle evidence. It does not replace
release image checks, production smoke checks, or host memory observation.
Native macOS partial proofs cannot authorize tagging or deployment.

The image workflow runs the helper from a separate checkout of the workflow's
own repository at `refs/heads/main`, passes the workflow's repository owner as
the expected owner, and binds the tag to the workflow's event commit. A
read-only job checks eligibility before publishing jobs start. Every
write-capable job repeats the check before other work, so a partial rerun must
pass fresh eligibility. Candidate checkouts supply build inputs only. The
workflow publishes arm64 and amd64 images; the Vietnam deploy requires amd64 and
pins image digests. GitHub holds no cloud credential other than the vMonitor
quota-renewal service account
([quota renewal design](../design/vmonitor-quota-renewal.md)).

Before SSH or registry access, the deployer also requires its checkout to be on
`main`, clean (including untracked files), and equal to freshly fetched
`origin/main`. Use that checkout for rollbacks and activation too; the target
tag may be older. Ignored local configuration does not make the checkout dirty.

```sh
DEPLOY_HOST=<host> bash deploy/vn/scripts/deploy.sh <tag>
```

The deployer checks tag-bound build provenance and requires the installed
`fence.sh`, `deploy-host.sh`, `deploy-safety.sh`, and `image-prune.sh` to match
the checkout. If they differ, install the reviewed host bundle before retrying.
This applies to rollbacks too.

The deployer then:

1. Refuses unless the host sees one held HTTPS request from the SSH client
   address, which the CrowdSec smoke bans; when the site does not answer or on a
   first deploy, it checks once maintenance serves (step 5). Takes the host
   operation lock and rejects a tag below the release floor. Then runs the
   [database check](../design/deployment.md#database-check), except on a first
   deploy.
2. Pulls images while the old release serves and checks every referenced secret
   by name.
3. Takes a pgBackRest incremental backup annotated with the tag.
4. Stops job timers and active jobs. Starts maintenance beside Caddy with shared
   ports and certificate storage, then stops serving Caddy and Go.
5. Requires the marked 503 maintenance page from outside the host.
6. Repeats the database check now that the app is down (on a first deploy, runs
   it after `db-setup`). Sets the
   [database-change marker](../design/deployment.md#database-change-marker),
   then renders the new units. When the candidate's
   `apps/server/migrations/schema-floor` names a release above the fence, raises
   the fence to it; from then on a failure fails closed. Runs migrations and
   requires exit 0. Reads the highest id and row count of `goose_db_version` as
   `aboutme_migrator`, never as a superuser, before and after; any applied
   migration changes that pair. `--first-deploy` runs `db-setup` after any raise
   and before migrations. Removes the marker.
7. Restarts Nuxt, starts Go, and waits for `/readyz` at `127.0.0.1:8080` on the
   host. Starts Caddy, then stops maintenance and proves it stopped.
8. Starts the four job timers. Checks public health, readiness, TLS, HSTS,
   `nosniff`, and a CrowdSec 403 for the operator's test ban (polls 5 s apart
   for up to 150 s after adding it, up to 10 s a request). Deletes the ban,
   polls `/` until HTTP 200 (sleeps of two ticks plus 5 s, rounded up to 5 s
   steps, and up to 10 s a request: about 85 s).
9. Removes each `aboutme-*` image that no release record, retained operation,
   installed unit, or container uses, by digest and never with force, then
   releases the lock. A removal failure is a warning; the deploy still succeeds.
   A redeploy of the live tag keeps `release.previous.json`, so the previous
   release and its images stay the local rollback target.

The 403 wait gives the new Caddy's first decision pull 150 s, inside the
3-minute test ban. If the local API fails that pull, the bouncer retries after a
random wait whose bound doubles from 10 s to two minutes, and the first snapshot
request may take 60 s, so the smoke can still fail before bans are enforced
([pinned bouncer behavior](../design/crowdsec-retention-reload.md#pinned-bouncer-behavior)).

vMonitor and the uptime backstop keep running during maintenance. Host alarms
and backup timers also remain active. A deploy can therefore send a site-down
notification.

Public-page stylesheets and hydration scripts use a build-time content hash.
Rename a changed fixed-name font under `/_nuxt/fonts/` so browsers fetch it.

## Failed deploy

Before migrations and any schema-floor raise, failure restores the previous
release and job timers through maintenance; first deploy failures keep
maintenance up. A later failure also restores the previous release when both
version reads succeed and match, no schema-floor raise ran, the deploy is not a
first deploy, `packages/schema/released-versions.json` is identical at the new
tag and the previous release's tag, and no earlier deploy left the marker
([ADR 0004](../adr/0004-resume-document-contract.md): a release that stores a
new document version cannot roll back). The deployer prints
`migrate applied no migration` and `document versions unchanged`. After an
applied migration, changed document versions, or an unknown state, the deploy
ends in enforced maintenance. Failed recovery retains the operation lock;
inspect units and the host journal before retrying.

The last two lines of a failed deploy name the state and the next step:

```text
deploy: state: a migration or schema-floor raise may have run: maintenance is up and the app stays stopped, also after a reboot; the operation lock is released
deploy: next: deploy a fixed release, or --rollback to one that fits the database (docs/runbooks/deploy.md, "Failed deploy")
```

In enforced maintenance `/var/lib/aboutme/database-change.json` blocks the app
and its jobs, whatever starts them. Take one way out:

- **Fix forward:** deploy a release with a corrected migration.
- **Roll back:** `deploy.sh --rollback <tag>`. The database check accepts it
  only when the failed deploy applied no migration that the tag lacks.
- **Restore:** when neither fits, restore the database to a point before the
  deploy with the app stopped, then roll back. A raised schema floor still
  refuses older tags; fix forward then.

Until one succeeds, every failed deploy leaves the app stopped. Never delete the
marker: `fence.sh clear` frees a stale lock and keeps it.

After a reboot in this state the site refuses connections: the 503 page does not
start by itself, and hourly job alerts arrive. The deploy or rollback above
works from there. To show the page sooner, run on the host:

```sh
sudo systemctl start aboutme-maintenance
```

A deploy refuses while a key rotation owns the fence. Finish or
[abort the rotation](totp-keys.md#key-rotation) first; never clear its lock.

A CrowdSec retention failure stops both edge modes. Follow
[CrowdSec incident recovery](crowdsec-postgresql.md#interrupted-deploy).

## Rollback

```sh
DEPLOY_HOST=<host> bash deploy/vn/scripts/deploy.sh --rollback <previous-tag>
```

Rollback uses the same lock and maintenance path, with no backup or migration.
It keeps the current maintenance image. The tag must meet the release floor and
pass the [database check](../design/deployment.md#database-check). No tool
lowers migrations or newer document rows for an older server.

A refused check prints each uncovered number, for example:

```text
deploy: refused: the database holds migrations that v0.1.1 does not have: 4 5
deploy: refused: the database holds document versions that v0.1.1 does not read: 3
deploy: refused: the database lacks migrations that v0.1.1 needs and a rollback runs none: 3
```

Fix forward, or restore the database. `could not read the database versions` or
`malformed or empty database state` means the check itself failed: repair the
database or its access first. A refusal before downtime changes nothing on the
host; one after the app stops restores the running release, unless an earlier
deploy left the marker.

A rollback keeps the current keys and key slots. Never restore an old TOTP ring
or view-pass key with it. A suspended rotation needs a release that supports
rotation; [bind the new release](totp-keys.md#key-rotation) before `resume`.

## Passkey release fence

`/var/lib/aboutme/fence.json` holds the monotonic minimum release and a
nonexpiring operation lock outside PostgreSQL. `fence.sh` writes it under
`flock`, with an atomic rename. A crash leaves the lock closed. Every supported
deploy, rollback, and activation takes the lock; host image starts check the
floor before Podman runs.

Before taking fence ownership, take `/srv/data/host-operations/.bundle.lock`,
then the fence lock, and release the bundle lock after recording ownership.

Activation requires the exact candidate server to be running:

```sh
DEPLOY_HOST=<host> bash deploy/vn/scripts/deploy.sh --activate <tag>
```

Deploy a capable release with its feature flag off, prove it healthy, activate
the floor, then enable the flag in `/etc/aboutme/flags.env` and redeploy the
same tag. The floors are v0.4.2 for passkeys, v0.4.7 for TOTP, v0.6.26 for sign
in to view, and v0.10.7 for change review. A raised floor stays raised if a
later step fails. The deploy checks `flags.env` before any downtime and stops on
a value the server would refuse.

`fence.sh raise` refuses a tag above the tracked floor in the installed
`fence.sh` ([release floors](../design/release-floors.md)); the deployer refuses
such an activation before SSH. Raising production's floor therefore first lands
a reviewed change that raises `floor_tag` and `floor_release` in
`deploy/vn/scripts/fence.sh`, then installs the host bundle, then activates.

Before clearing a stale lock, prove that no laptop deploy, host deploy process,
database command, or media writer from that operation can still run. Inspect
release state, unit state, the fence, and any mutation marker. On the host:

```sh
sudo /usr/local/lib/aboutme/fence.sh clear '<reason>'
```

Never delete a `.lock` file under `/var/lib/aboutme`, `/srv/data` or
`/run/aboutme` to free a held lock. The kernel frees it when its process ends,
and a deleted file lets two processes each hold a different one and lose a
write.

The clear records its reason and never lowers the floor. For an account deletion
or a key rotation, release and clear also refuse an unresolved request, active
unit/container, or matching database backend. A missing data mount blocks every
start. A key-change marker blocks the app, migrations, and jobs; it admits only
maintenance, PostgreSQL, and
[the CrowdSec units they need](../design/vietnam-host-operations-keys.md#maintenance-and-restart).
Recover through the owning request; neither manual clear nor an EXIT trap
bypasses these checks. A retained operation or mutation marker can block serving
and job starts across reboot. Inspect and recover the exact mutation before
clearing its lock. Do not delete fence files to restart the app.
