# 6. Deployment and trust boundaries

The environments share application code and route policy but use different
process and infrastructure shapes. Current runnable behavior remains documented
in [`../architecture.md`](../architecture.md) and operator guides.

## Environment model

| Environment         | Shape                                                                                       | User origin                       |
| ------------------- | ------------------------------------------------------------------------------------------- | --------------------------------- |
| Tests               | One capped PostgreSQL container; native test processes; optional isolated service harnesses | Kernel-assigned or `20090+` ports |
| Native development  | Shared test DB container plus native Go, Nuxt, and Caddy processes                          | `http://localhost:20080`          |
| Native HTTPS checks | Shared DB, native processes, and disposable browser                                         | `https://localhost:20443`         |
| Self-hosted         | Podman Compose with operator-supplied credentials and TLS configuration                     | Operator-defined HTTPS origin     |
| Production          | One GreenNode host (Caddy, Go, Nuxt, PostgreSQL), private vStorage                          | `https://aboutme.vn`              |

Native development uses ports `20432` (PostgreSQL), `20081` (Go), `20030`
(Nuxt), and `20080` (Caddy). The test and development databases are separate
logical databases in the one container. Production never receives a copy of the
native development account or database. The native script idempotently seeds
`aboutme_dev` with one development account and one private sample resume. The
command refuses any other database and is never run by Compose or cloud
environments.

The native HTTPS harness sets `PROVIDER_LOGIN_ENABLED=google,linkedin` for
provider proofs. Native HTTP, Compose, and self-hosted configurations leave it
unset for a password-only surface. The owner sets production provider and
`PASSWORD_REGISTRATION_ENABLED` flags in `/etc/aboutme/flags.env`;
[security](security.md#provider-identity) defines both flags.

Browser authentication requires HTTPS because session and OAuth transaction
cookies are always `Secure`. Native HTTP remains useful for unauthenticated UI
and API work. Auth feature checks run at the native HTTPS origin. Complete
product acceptance runs in production, per
[ADR 0026](../adr/0026-vietnam-hosted-production.md).

The accepted [local tooling change](local-tooling-simplification.md) adds native
macOS functional proofs under the owner-account trusted-commit boundary after
runner integration and acceptance. Linux keeps full container proof coverage;
native HTTPS exclusions produce partial evidence. Production rendering remains
Linux-only.

## Production topology

A version tag builds ARM64 and AMD64 server, web, and Caddy images on
GitHub-hosted runners, smoke-tests them, and publishes them with build
provenance to public GitHub Container Registry packages. The Vietnam host
requires AMD64. Display gates follow the accepted
[assertion migration](display-assertions.md); existing AMD64 comparisons remain
until cutover. OpenTofu lives in `deploy/vn/prod`; state and environment values
stay out of Git. GitHub holds no cloud credentials. The owner applies
infrastructure and deploys from the laptop by image digest.

Production runs on one GreenNode host in Vietnam with Caddy, Go, Nuxt,
PostgreSQL 18, private vStorage media, and pgBackRest backups in vStorage
([ADR 0026](../adr/0026-vietnam-hosted-production.md)). Cloudflare provides
DNS-only records. The [Vietnam production design](vietnam-production.md) owns
the topology.

One serving replica runs under [ADR 0025](../adr/0025-replica-scaling.md). Grow
the host first. Raising the replica count alone is unsafe: publication fences,
render jobs and capabilities, and SSE state are process-local until the
[scaling contract](scaling/README.md) is implemented.

After smoke integration, `server-runtime-smoke` adds capped startup/idle checks
of same-run production build artifacts to full CI. It does not replace release
image checks or [host memory observation](vietnam-host-memory.md#memory-gate).
The
[runtime contract](local-tooling-simplification.md#production-runtime-coverage)
owns its limits and evidence; exact-commit release CI remains required.

## Client-IP boundary

Caddy's direct listener takes the socket address and strips every forwarding
header before emitting one `X-Real-IP`. Go accepts that canonical header only
from colocated Caddy on loopback, normalizes it with `netip`, and fails closed
in production when its trusted-proxy set is empty. Go never parses
`X-Forwarded-For`. Tests cover forged forwarding headers on the direct listener.

## Edge behavior

Clients connect directly to the floating IP. Caddy terminates TLS with Let's
Encrypt and runs Coraza and the CrowdSec bouncer. Apex is the sole application
origin; `www` redirects before any authentication route. Cloudflare provides DNS
with proxying off. There is no edge cache. Caddy serves hashed `/_nuxt/*` assets
with Nuxt's immutable cache headers. Every public resume request reaches Go's
slug, live-state, route-flag, and public-generation gate before a strong ETag
can validate retained bytes
([ADR 0010](../adr/0010-public-artifact-revocation.md)).

Go reaches Nuxt on the host's private network, and at the native Nuxt address in
development. Caddy denies `/internal-render` and `/internal-render/*` before its
default web proxy, and denies `/print/**` to viewers. The render browser reaches
Nuxt only on the private network and has no account cookie or general outbound
access. The [system design](system.md#renderer-boundary) and
[security design](security.md#internal-print-authority) own both internal
routes. Route-parity tests pin the Caddy denials. The render queue, redeemed
capabilities, and controller handle are process-local, which is correct only
while one replica serves.

## Media

Object storage is private, and Go authorizes every owner and public media read,
including the live-gated public photo. There is no direct object-store origin,
because a leaked key must not keep an unpublished photo public
([ADR 0009](../adr/0009-private-media-delivery.md)).

The bucket is unversioned, so a delete removes the bytes instead of leaving a
noncurrent version outside the orphan sweep. Object keys are random and
immutable, and writes are create-only: a collision loser never overwrites or
deletes a winner's bytes.

An upload writes a new candidate object, then updates the resume in one
transaction. Only a proved-created object reaches that mutation. A candidate
that a definite database result does not reference (a replay, loser, conflict,
stale precondition, or rollback) is deleted best-effort. An ambiguous commit
keeps the candidate, and an object write with an unknown outcome stops before
the database and is never deleted, since its key may name a collision winner.
Weekly orphan reconciliation owns what crashes and failed cleanup leave behind.

Replacement, photo deletion, resume deletion, and account deletion revoke the
reference and enqueue an exact-key deletion job in one transaction. The API
succeeds after that commit because every read is reference-gated. A worker
retries idempotent deletion toward a 24-hour target, and overdue work is audited
and alerted until it finishes.

Photo normalization and Chromium rendering share one task-wide heavy-work
permit, so their memory peaks never overlap.

## Authentication email

Verification, reset, and security-notification email is committed through a
bounded encrypted outbox and delivered by a worker. Production sends through
Bizfly Email Transaction over SMTP as
`Danny from aboutme.vn <danny@aboutme.vn>`. Replies reach the Google Workspace
mailbox. The [email runbook](../runbooks/email.md) owns SMTP and delivery
checks.

Native development starts a loopback-only mail capture that retains a bounded
number of messages. No production credentials enter that capture.

## Database and releases

PostgreSQL 18 runs on the host's encrypted data volume and listens only on its
Unix socket. pgBackRest archives WAL to GreenNode vStorage and retains backups
for 30 days. Quarterly [restore drills](restore-drill.md) check the latest
backup and a point-in-time target on the owner's laptop. See the
[Vietnam database design](vietnam-production.md#postgresql).

Migrations run as a separate deploy step, never at server startup
([ADR 0025](../adr/0025-replica-scaling.md)); the
[Vietnam production design](vietnam-production.md#deploy) lists the order. A
nonzero migration exit blocks the update. The runner uses goose's Provider with
a PostgreSQL session advisory locker, which takes the lock before reading the
pending set, so a second concurrent runner is safe. Every migration runs as the
fixed `aboutme_migrator` role that `db-setup` creates. Before application
`v1.0.0`, migration history may be edited, deleted, or collapsed without
backwards compatibility. Repository SQL edits do not change applied database
history or stored state; deployment reconciles that state explicitly. The first
v1 candidate adds root `.v1-baseline`; trusted comparison bases containing it
freeze existing migrations ([ADR 0005](../adr/0005-database-migrations.md)).

The [release fence](passkey-release-fence.md) keeps every supported deploy,
rollback, and restoration at or above the second-factor floor. Every supported
path runs the current deployer, not a script from the target release. OpenTofu
and host administration remain privileged bypasses that need a compatibility
proof.

After the application v1 baseline, a breaking schema change uses expand,
backfill, and contract across releases, so the previous server keeps working
against the migrated schema. The deploy script does not test that, so
redeploying an earlier image is a supported rollback only when that release
passes the [database check](#database-check). Otherwise recovery is a forward
fix or a point-in-time restore.

### Database check

A release may start only if it knows every migration and every resume document
version that the database holds now. The deployer compares the target's own
tagged commit with the database, and names no other release or earlier deploy:

| Set               | What the release knows                                                  | What the database holds                                                   |
| ----------------- | ----------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| Migrations        | Every numbered SQL file in `apps/server/migrations/`                    | Every `version_id` above 0 whose latest `goose_db_version` row is applied |
| Document versions | All `acceptedVersions` of `released-versions.json`, not only the newest | Every distinct `schema_version` in every table with that column           |

- Both database sets must be covered. Each is complete: a highest number or a
  row count can hide an unknown version below it.
- A rollback runs no migration, so every migration of its target must also be
  applied.
- The check applies to every deploy and rollback, so a newer tag cut from an
  older commit is refused too. Activation starts nothing and skips it.
- The host measures the database for each check, as `aboutme_migrator`, which
  owns every table. The deployer reads it after taking the operation lock,
  before any downtime, and again once the app is down and before it renders,
  because the serving release can store a newer document version until it stops.
  A refusal at the second read restarts the running release, unless the
  [database-change marker](#database-change-marker) was already set.
- Every read turns row-level security off, so a policy that would hide rows
  becomes an error and refuses
  ([PostgreSQL `row_security`](https://www.postgresql.org/docs/18/runtime-config-client.html#GUC-ROW-SECURITY)).
- A first deploy has no database to read, so it checks once, after `db-setup`
  and before migrations.
- An unreadable, malformed, or uncovered answer refuses. No flag overrides it.

The check relies on goose writing each version row in the migration's own
transaction, so SQL migrations with `NO TRANSACTION` and Go migrations are not
allowed; `apps/server/migrations/transaction_test.go` refuses both. A migration
number and a document version keep their meaning once a release used them.

### Database-change marker

The database check judges a deploy. The marker
`/var/lib/aboutme/database-change.json` carries that judgement to every other
start: while it exists, no release serves. Rendering names the new release in
the units and in `release.json` before its migration runs, so without the marker
a reboot, a manual start, a job timer or a later restore could start a release
that does not fit the database.

`fence.sh check` is the one judge. Every app unit, migration and job calls it
before Podman runs, and `deploy-host.sh` calls it before `app-up`. An existing
marker refuses whatever it holds, even malformed or a symlink.

| While the marker exists | Units                                                                                 |
| ----------------------- | ------------------------------------------------------------------------------------- |
| Refused                 | `aboutme-server`, `aboutme-web`, `aboutme-caddy`, every job, new key or deletion work |
| Allowed                 | `aboutme-maintenance`, `aboutme-db-setup`, `aboutme-migrate`, PostgreSQL, CrowdSec    |

| Event                                                                                | Marker                                 |
| ------------------------------------------------------------------------------------ | -------------------------------------- |
| `render` in a deploy or rollback                                                     | Set, before any unit or record changes |
| A deploy ends in enforced maintenance                                                | Set, if it was not                     |
| `migrate` exits 0                                                                    | Removed, before anything starts        |
| A rollback has rendered; it passed the database check with the app stopped           | Removed, before anything starts        |
| `restore-previous`, which only runs when the database still fits the old release     | Removed, only if this operation set it |
| The laptop or host stops at any other point, `fence.sh clear`, or `fence.sh release` | Stays                                  |

Only the owner of the operation lock can write or remove the marker, and
`fence.sh` does both. It syncs the file, renames it, and syncs the directory; a
removal syncs the directory too. If the write fails, `render` stops before it
changes a unit, and the previous release returns. If the removal fails,
`migrate` fails and the deploy ends in enforced maintenance.

A deploy that finds the marker never restores the previous release: whatever
`release.json` names may be the release that failed. Any failure then leaves the
app stopped and the marker set. The way out is a deploy that passes `migrate`,
or a rollback to a release that passes the database check.

After a boot with the marker the edge is stopped: neither Caddy nor the
maintenance page listens until a deploy, a rollback or the operator starts
maintenance. Caddy skips its start through unit conditions on the marker, as it
does for the key-change marker. A refused `ExecStartPre` would make systemd
retry it every five seconds, and the CrowdSec retention pass fails closed on an
edge between states. Go and Nuxt need no condition, because they are not edges:
systemd retries them and `fence.sh` refuses each time. A unit that carries the
conditions of one marker must carry those of the other.

The alternative was to write the new units and `release.json` only after the
migration. It leaves the old release named after a migration that applied only
in part, which the old release does not know, so it would still need the marker.

Application secrets are root-owned 0400 host files on the encrypted data volume,
supplied as named Podman secrets only to the units that need them. An
age-encrypted copy stays in `aboutme-infra`. Values never enter images, source,
command lines, logs, or OpenTofu state.

The web unit does not load `flags.env`. It loads `web.env` and `web-flags.env`,
which the deployer writes from the checked flags file at each render and which
holds only `CHANGE_REVIEW_ENABLED`. The web server reads it at start and shows
the change review notice on the guide, Privacy and Terms pages only when the
value is `true`, so a change needs a deploy.

The deployer's `secrets-check` step validates the whole of `flags.env` against
the candidate release before anything stops: line grammar, key slots, secret
references, release floors, `true`, `false` or empty for every `*_ENABLED`
switch except `PROVIDER_LOGIN_ENABLED`, and the `NATIVE_APP_*` forms. Restoring
the previous release after a failed deploy must not depend on a setting that
release does not read, so `restore-previous` skips the value checks and the
floor of any setting introduced after that release. It keeps the floors of
settings the release reads, the release fence, the line grammar, the key slots
and the secret references.

That rule assumes each release floor is the first release that reads its
setting, and a new floor must keep it so: `CHANGE_REVIEW_ENABLED` has the floor
v0.10.7, the first release that reads it.

Each render records the hash of `flags.env` in `flags.rendered.sha256`. `app-up`
records it as served only when the file still has that hash. Otherwise it
removes `flags.served.sha256`, and a key rotation cannot be planned until a
deploy applies the edit.

The TOTP key ring uses two host secret slots, selected in
`/etc/aboutme/flags.env`; the [key-management design](totp-key-management.md)
owns the application key-ring contract.

`/etc/aboutme/flags.env` holds one unquoted `NAME=value` per line, so Podman's
env-file reader and the deployer read the same values; any other line or a
repeated name stops the deploy. The deployer reads `MCP_ENABLED` only from env
files and inline `Environment=` lines, and refuses a server unit that sets the
environment another way. pgBackRest's key file sits in a root-owned directory,
group `postgres`, mode 0750, so `postgres` can read it but cannot write there.
The Telegram token is replaced in place under the sender's lock, with no
temporary plaintext file or Podman copy. An imported vStorage key file must have
the one-section shape `create-s3-key` writes; any other shape is refused.

A later second replica uses the pinned admission and password-email key versions
from [key identity](scaling/admission.md#key-identity). A key change then
requires closed admission, joined or fenced work, and proved zero claim, rate,
and pending debt.
