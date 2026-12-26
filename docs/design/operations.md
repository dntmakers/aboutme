# 9. Privacy, quality, and operations

Operational evidence is part of the product boundary. A configured backup,
alarm, cache rule, or resource limit is not accepted until its failure path is
exercised at the environment that owns the risk.

## Privacy lifecycle

| Concern          | Intended behavior                                                                                                                                                                                                                                                                                                                           |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Account deletion | Recent reauthentication, except the operator's out-of-band `account-delete` command ([showcase](showcase-contract.md#derived-values-and-reports), [review reports](shared-review.md#reports-and-removal), ADR 0003); transactionally revoke sessions, identities, resumes, public generations, and media references; retain slug tombstones |
| Media deletion   | Enqueue exact keys with reference revocation; deny access immediately; target physical removal within 24 hours; audit, alert, and retry overdue work                                                                                                                                                                                        |
| Export           | A JSON bundle of the account's resume documents and related portable data                                                                                                                                                                                                                                                                   |
| Session metadata | IP and user agent are redacted two days before the session's absolute expiry, so no later than 90 days after sign-in; rotation never extends it. The session row is deleted 7 days after absolute expiry                                                                                                                                    |
| Slug tombstones  | Hold no account link; deleted by the privacy sweep 180 days after release                                                                                                                                                                                                                                                                   |
| Feedback         | A [review](shared-review.md#time-and-copies) is kept up to 180 days after its writer's last save: the privacy sweep deletes it from 178 days and reads stop at 180. A deleted review leaves a marker without text for 7 days. Reviews, markers and blocks go with the resume or either account                                              |
| Audit records    | Security and lifecycle audit records retained for 180 days, including delayed and completed physical deletion                                                                                                                                                                                                                               |
| Orphan media     | Weekly idempotent reconciliation of private objects, live references, and deletion jobs, including crash candidates                                                                                                                                                                                                                         |
| Idempotency data | Expire after 24 hours; hourly bounded global sweep is authoritative, with request-path cleanup only opportunistic                                                                                                                                                                                                                           |
| Backups          | pgBackRest backups expire after 30 days; disclosures distinguish this delay from live access and private-object deletion                                                                                                                                                                                                                    |

Account and resume delete APIs may succeed once reference revocation and every
applicable deletion job commit together. Object-storage latency does not extend
the API transaction and cannot restore access. The 24-hour physical-removal
target is measured from reference revocation. A breach creates a lifecycle audit
event and alert and remains queued until a terminal outcome is recorded.
[ADR 0009](../adr/0009-private-media-delivery.md) owns this boundary.

Public delivery and discovery disclosures are product requirements. The owner
approves the agent-reviewed legal wording, and any jurisdiction-specific
data-residency obligations are settled, before the public announcement. Design
documents do not claim that a named law has been satisfied merely because
infrastructure is in one region.

### Account export and deletion

The export is a versioned JSON attachment named `aboutme-export.json` with a
`data` envelope. Version 1 contains `exportedAt`, the account's ID, email, name,
creation/update times and linked provider names, and all of its resumes in
creation-time/ID order. Each resume carries its current-version document and
owner metadata, including hidden/private content and incomplete drafts. A
separate nullable `photo` contains normalized JPEG/PNG media type, standard
base64 bytes and nullable crop; the document's server-owned photo reference is
removed. A missing referenced photo fails the export before any success bytes.
Password, session, CSRF, provider-subject, OAuth, idempotency, storage-key and
cleanup state are excluded. Account avatar storage has no v1 portable-media
contract and is not resolved through the resume-photo backend. Version 3 adds
each resume's checkpoints
([history contract](resume-history-contract.md#export)). Version 4 adds each
resume's assistant review setting and its pending assistant proposals, and each
project's ([proposal contract](proposal-contract.md#export)). Version 5 adds the
[sources](proposal-sources.md#export-and-retention) of those proposals, and
version 6 the account's [tracks](tracks-contract.md#export). Version 7 adds each
resume's feedback setting, the reviews and markers it received, the reviews and
markers the account wrote, and its blocks
([review contract](shared-review-contract.md#export)). The whole attachment is
at most 40,894,464 bytes ([budgets](budgets.md)).

Export accepts only the cookie session; deletion also accepts an
[app session](mobile-auth.md#what-a-native-session-may-do). Both accept no body,
query, resume-schema, conditional, or idempotency input. Export emits the
current schema response header and exact `no-store, no-transform`. Deletion
rechecks a live recently reauthenticated session under the account lock, drains
all affected public generations under ADR 0010, and removes account state in one
transaction. A concurrent resume creation invalidates the planned set; three
fresh attempts are allowed before a closed `account_changed` conflict.

A canonical-email advisory lock serializes registration, verification, provider
account creation and deletion. Registration rows precede user rows in the SQL
lock order. Deletion removes same-email pending registration and its mail jobs,
so an old verification token cannot recreate the deleted account. Deletion also
removes every review, marker and block the account is part of, on either side,
after locking them in the [database lock order](data.md#relational-model). Mail
already accepted before deletion may still arrive, but its token no longer
grants access. No new mail send can pass a deleted scope after success.

Successful deletion returns 204, clears session/OAuth transaction cookies, and
sends `Clear-Site-Data` for cookies and storage. The settings dialog requires
explicit confirmation, including after reauthentication; a callback never
automatically submits deletion.

### Scheduled cleanup and audit

The server's one-shot cleanup commands run on the schedule in the
[Vietnam production design](vietnam-production.md#scheduled-jobs). Database
commands take PostgreSQL advisory overlap locks, every command has a bounded run
and fixed numeric result fields, and none starts the HTTP listeners or Chromium.
A failed scheduled run raises an alarm.

The privacy sweep works through its categories one by one. A category that fails
does not stop the others: the sweep logs its name and SQLSTATE, continues, and
then reports the run as failed with the number of failed categories. Only the
end of the run's time or a lost connection stops it early.

Session IP and user agent are redacted two days before the session's absolute
expiry, so no later than 90 days after the original sign-in; rotation and
reissue never extend that expiry, so a redaction cannot be outrun by staying
signed in. The two-day lead covers the daily sweep schedule plus one missed run.
The privacy sweep deletes the session row, revoked or not, 7 days after its
absolute expiry, when every token in its rotation chain is already dead. The
delete never waits for a lock: it locks every row it reaches with `SKIP LOCKED`,
the rows that cascade from a session included, and leaves a session it cannot
fully lock for a later page, so it takes no user lock and cannot deadlock with
sign-in, rotation, revocation or account deletion. That holds because every path
that creates a pending authentication, passkey ceremony, TOTP enrollment or app
sign-in code first locks its session and requires it live.

Short-lived rows do not wait for their session. The sweep deletes expired
pending authentications, passkey ceremonies and TOTP enrollments, and app
sign-in codes a day after they expire: until then a replay can still end the
session a code issued. The requests that create these rows also delete a few old
ones, but only the sweep still runs when nobody signs in or a feature is off.

A native app session can hold 10,000 token pairs, so before it deletes sessions
the sweep deletes the pairs of every ended one, up to 5,000 in a statement, and
a session that still holds a pair waits for the next run. No single delete then
depends on how often an app refreshed. The sessions that expire soonest come
first, so turning app access off, which ends every app session at once, does not
delay a session that is already due. An ended session stays for up to 97 days
after its pairs are gone, so each statement takes the next 1,000 sessions after
the last one, and a run passes each of them once.

Lifecycle events contain only a generated event ID, fixed kind, occurrence time
and an optional media-job ID. Account deletion and media overdue/completion
events are durable; audit insertion and the state they describe commit together.
Completed media jobs remain for 180 days from completion to preserve outcome and
ambiguous-commit proof. Audit events expire after 180 days from occurrence.
Pending and overdue jobs never expire. A released slug's tombstone holds no
account link and is deleted 180 days after release. Host diagnostic logs stay in
journald for 30 days, capped at 2 GB. Cleared mail delivery bookkeeping remains
on its existing seven-day cleanup schedule.

Orphan dry runs do not mutate objects, jobs, audit or the stored cursor. Failed
orphan removal creates exact durable retry work before advancing the cursor.
Cleanup always rechecks live references and never derives deletion authority
from object existence or a stored cursor alone.

## Resource and performance budgets

[`budgets.md`](budgets.md) owns numeric limits and benchmark protocol. Hard
limits include request and document sizes, the PostgreSQL pool, render
concurrency, queue depth, timeout, and whole-task memory. Service-level
objectives include API, SSR, and render latency.

A benchmark records the candidate commit, production-shaped hardware and limits,
fixture size, concurrency, warm-up, duration, sample count, percentile method,
and raw results. Queue time remains part of latency. A best-of retry is not
evidence.

## Monitoring

Production uses host Telegram alert units and a GitHub uptime workflow. The
[production runbook](../runbooks/production.md#alarms) owns exact triggers,
notification recipients, and schedule limits. Host checks cover disk use, failed
units, PostgreSQL availability, WAL archiving, backup age, CrowdSec retention
and alerts, Coraza diagnostics, and TOTP key failures. Unit failures also raise
alerts. The external workflow checks `/readyz` every five minutes. Production
has no CloudWatch or Route 53 health-check alarm.

Resource and latency budgets still require measurements on the host. A service
limit or readiness probe does not prove a separate alert exists for each budget.

Every critical alert has a documented trigger and its delivery is proven in
production before the public announcement. Dashboards without a tested
notification path do not satisfy the gate.

## Verification layers

- Unit and integration tests prove local behavior and live database paths.
- Schema, OpenAPI, generator, sqlc, migration, and route checks prevent contract
  drift.
- Hostile-corpus and browser tests cover rich-text and content security policy.
- Golden and visual tests cover renderer determinism.
- GitHub CI is the full delivery gate
  ([ADR 0024](../adr/0024-delivery-gates.md)); native HTTPS browser checks prove
  features CI cannot cover.
- Production at `https://aboutme.vn` is where the owner tests the complete
  product, restore, migration, alarms, real email, and edge behavior. A separate
  UAT environment returns at about 500 users
  ([ADR 0026](../adr/0026-vietnam-hosted-production.md)).
