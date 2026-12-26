# Production pull deployment recovery

See the [design overview](README.md), [protocol](protocol.md), and
[execution](execution.md).

## Configuration revisions and repair

`config_revision` identifies enrolled local deployment inputs;
`applied_config_revision` identifies inputs used by the settled running
deployment. Enrollment starts them at 0 and 0, or at 1 and 0 when the
[applied check](implementation-interfaces.md#applied-configuration-check) fails.
Inputs include flags, preserved example-derived settings,
secret-file/Podman-secret versions, and other local values consumed by rendering
or startup. They exclude generated deployment outputs and mutable application
data.

Ordinary changes require pause and `config_begin` with null `recovery_binding`.
Under bundle then fence lock, require no operation, executor, cleanup, or
existing configuration transaction. Persist `ConfigChange` with null recovery
binding, previous revision, and next revision exactly one greater; increment
expectation revision before allowing writes. Every supported writer and
installer honors this barrier, which blocks delivery admission and polling
resumption.

Stage and validate changes through reviewed administrative helpers. Keep secret
values within existing custody, never commands or reports. Coordinated key
rotations keep their own fence and safety protocol, and this barrier cannot open
meanwhile. The operator enrolls the new inputs with `config_begin` and
`config_finish` afterwards; until then drift refuses admission and polling
resumption. Ordinary changes must leave running service safe until
reapplication; other changes use attended maintenance.

`config_finish` requires the exact transaction, epoch, current expectation
revision, and recovery binding. Verify schemas, permissions, secret references,
feature floors, release compatibility, and safe runtime state; `Host.Inputs`
returns an error unless they hold. Write and fsync an immutable private baseline
indexed by the reserved next revision, then atomically select it by advancing
`config_revision`, increment expectation revision, and clear the transaction.
When the
[applied check](implementation-interfaces.md#applied-configuration-check)
passes, the same write also sets `applied_config_revision`. A stopped unit fails
that check, and recovery never runs it. Otherwise leave the applied revision
unchanged. Leave polling paused. If managed host files changed, the command
names the new `bundle_commit`, and the same write records it with the measured
`bundle_hash`. Reverting all edits still consumes the reserved next revision.

Private baselines cover content, ownership, modes, and secret versions; secret
fingerprints use a host-held keyed hash and never enter public status. Until the
atomic revision update, a staged baseline is not enrolled. Admission and
execution compare inputs with the selected baseline before consuming them.
Unrecorded drift refuses admission; drift after admission fails the operation
and retains ownership.

The sole exception to the owned-deployment write prohibition is an explicit
configuration transaction inside a live `settle_repaired` recovery invocation.
`config_begin` supplies the exact non-null retained binding and current
revision. Require pause, matching owner/journal/executor, no completion for that
binding, no configuration transaction, and the recovery termination proofs
below. The recovery invocation must stop affected consumers, prove them stopped,
and persist the applicable sticky intents before permitting input writes. It
also establishes maintenance. If maintenance cannot start, it sets
`maintenance_failed` in the journal, which public status and `status` show, and
still permits the writes, because the repair may be what maintenance needs. A
later successful start clears the field.

Persist that binding in `ConfigChange`, reserve the next configuration revision,
and increment expectation revision before repair helpers write. Keep deployment
ID, request hash, epoch, consumed generation, and ownership unchanged. Only
reviewed helpers acting for this recovery invocation and transaction may write;
ordinary installers and concurrent recovery remain refused. Here `install.sh` is
such a helper, because the change names the delivery owner.

Recovery `config_finish` uses the same baseline and revision transition as
ordinary completion. It enrolls repaired inputs without claiming they were
applied. The recovery invocation then explicitly converges and renders from that
baseline, reconciles migrations and documents without automatic migration
replay, starts guarded units, and obtains fresh proofs. It independently
measures the final snapshot and commits
`applied_config_revision=config_revision` only through terminal recovery
completion.

While a repair change is open, the only step that may begin is `quiesce`. Both
`config_begin` and `config_finish` need the live attempt that finished it and
has not rendered yet.

A crash or validation failure retains the configuration barrier and operation
ownership. A fresh `settle_repaired` invocation may resume only the exact
binding and existing change ID after proving the prior invocation and cleanup
terminated; it reuses the reserved revision and runs `quiesce` again before the
change can finish. No starts or settlement may bypass an unfinished transaction.
If configuration finished before failure, recovery uses its enrolled baseline
and outstanding applied/current mismatch without silently reserving another
revision.

When the applied revision stays behind, prepare a fresh SSH deployment, normally
of the installed tag; its expected-state hash binds the new revision. Successful
completion makes applied/current revisions equal. Activation requires equal
revisions. Neither configuration path has a timeout, generic clear, or
stale-approval bypass.

## Activation, rollback, and recovery

Activation requires healthy settled state and exact requested
release/application digests already running. Its path is
`admitted → ready_to_commit → committed → complete`. It raises the floor without
backup, convergence, rendering, migration, restart, or flag changes. The journal
sets `activation_intent` only with the write directly before that raise. The
floor never decreases.

Attended rollback uses current controls, keeps the maintenance image unless it
is denied, skips backup and migration, and passes the
[acceptance check](#acceptance-check). It never rewrites document versions or
restores the database automatically. A database restore explicitly names its
recovery target and loss of later writes. Restoring delivery state or a host
snapshot, or losing a journal, requires fresh paused enrollment with a new
epoch.

Recovery requires pause, exact binding/revision, terminated prior executor and
cleanup, and proof that matching migrators, containers, queued starts, and
database sessions cannot execute. It uses a fresh service invocation under
retained ownership, increments `recovery_attempt`, and persists recovery intent
before changes. An existing recovery configuration transaction admits only its
matching `settle_repaired` continuation.

| Recovery action    | Preconditions and terminal outcome                                                                                                                                                               |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `abort_unchanged`  | No quiesce, host-write, render, migration, startup, or activation intent; live state equals previous; settle `aborted`                                                                           |
| `restore_previous` | No host-write, render, migration, or target-startup intent; the [acceptance check](#acceptance-check) permits the previous snapshot; attended restoration and fresh proofs settle `restored`     |
| `settle_repaired`  | Reviewed repair reconciles configuration, migrations, documents, and runtime; non-null `proposed_installed` independently measured and verified before fresh proofs and settlement as `repaired` |

For `settle_repaired`, the supplied snapshot states the requested result,
including any reserved configuration revision; it never proves that result.
Refuse terminal completion unless independent measurements match it, the
baseline remains unchanged, both configuration revisions agree, and no
configuration transaction remains. Other recovery actions require null
`proposed_installed`.

`settle_repaired` accepts any operation with a readable journal, including one
whose cleanup is `unknown`; it proves the stopped state itself. It may propose
any release that passes the [acceptance check](#acceptance-check). A release
older than `previous` needs the evidence of an SSH `rollback`, any other that of
an SSH `deploy`.

**Host files.** A repair can replace host scripts through its own configuration
change. `config_finish` then enrolls the measured `bundle_hash` with the commit
that the operator names. The previous release with these enrolled host files
needs no network evidence, even during an outage. The journal keeps the original
snapshot; it needs no second one, because the fence already holds the enrolled
host files and terminal completion measures them again. Host files that no
change enrolled make it another release.

A new attempt may propose any release again, newer or older than the last one,
with a new record and evidence hash, because the first fix can be defective too.

A cleanup that ended as `unknown` accepts only `settle_repaired`; the other two
actions need `done`. A proposal names equal configuration revisions: the
enrolled one, or the next one when this repair will change the configuration.
Completion refuses a snapshot that differs from the proposal, and a completion
as `repaired` records the current revision as applied. `aborted` keeps the
applied revision, and `restored` keeps it or advances it to the current one, as
measured.

`migrate` is true only when the operator asks for the proposed release's
migration, for whichever release. The host then proves that no earlier migrator
remains and writes the dispatch before it starts the unit. If that attempt ends
without a recorded result, only a new `recover` can dispatch again.
`restore_previous` does not set the target-startup intent.

Every `settle_repaired` attempt, for whichever release, runs the same steps:
`quiesce`; then, as needed, `prepare`, `backup` and `host_apply`; `render`; the
migration if asked; `start`; `switch_edge`. `restore_previous` starts the units
that are still rendered, after a `quiesce` of its own if serving was stopped.

`recover` carries the `RecoveryRecord`. The laptop fills it from the
[operation view](implementation-interfaces.md#administrative-replies), and a
wrong attempt number refuses. The host checks its hash and stores it privately
beside the journal before the recovery intent. A hash alone is insufficient.
Preserve original intents. `failed` means known failure, `unknown` means
uncertain effects or termination, and `manual_required` means an unsupported
transition. None releases ownership or triggers retry. Terminal recovery uses
the same completion/cleanup protocol. Generic `fence.sh clear` refuses delivery
and configuration transactions.

## Acceptance check

One rule decides whether a release may become the installed one. Admission,
`restore_previous` and `settle_repaired` all apply it; `abort_unchanged` changes
nothing. It refuses unless all of these hold:

1. **Denials.** The policy denies no source commit of what the result runs: the
   release, the maintenance image and the observer. It also denies no commit of
   new host files.
2. **Evidence.** It is at most 120 seconds old, its publication fits the
   release, and it holds a rollback record exactly for a release older than the
   installed one.
3. **Snapshot.** The result equals what the evidence installs, as below.
4. **Floors.** The release's schema floor, if it has one, is at most the release
   and at most the tracked floor. For activation the release itself is at most
   the tracked floor.
5. **Database.** The [database check](#database-check) passes, except for
   activation.

| Field of the result | Deploy                                                                                     | Rollback                                        | Activate  |
| ------------------- | ------------------------------------------------------------------------------------------ | ----------------------------------------------- | --------- |
| Release, images     | From the evidence                                                                          | The same                                        | The same  |
| Observer            | From the evidence; when the request keeps the installed one, that, or none if it is denied | The same                                        | Unchanged |
| Host files          | Commit and hash together, from the evidence                                                | The same                                        | Unchanged |
| Maintenance         | The release's tag, source commit and Caddy image                                           | Unchanged, or the release's own if it is denied | Unchanged |

A repair may also keep the enrolled host files. Admission records the result as
the journal's `target`, a proposal states it, and commit compares the measured
host with it.

Evidence is absent in one case: the enrolled release with the enrolled host
files, without a migration. A denied maintenance image or observer changes there
as for a rollback. `restore_previous` renders nothing, so it cannot change them
and refuses; `settle_repaired` with the same release does it, without network.

**Leaving a denied release.** A denial names a source commit and nothing else.
Evidence ties every image and publication run to one commit, so this covers all
of them, and no list can be forgotten. A denial never blocks leaving that
release: an image of it that an operation would keep is replaced, by the
target's own Caddy image for maintenance and by nothing for an observer.
Enrolled host files stay usable, because they come from the coordinator's
commit, which is often the same as a release's, and the next deployment replaces
them. A release that shares a denied commit needs a new commit.

## Database check

A release may run only if it knows everything that the database holds now. The
host compares two sets of versions for the release that it is about to start:

| Set                      | What the release knows                                                            | What the database holds                                               |
| ------------------------ | --------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| Migrations               | The number of every SQL file in `apps/server/migrations/` at its source commit    | Every applied `version_id` above 0 in `goose_db_version`              |
| Resume document versions | `acceptedVersions` in `packages/schema/released-versions.json` at the same commit | Every distinct `schema_version` in every table that has such a column |

- Every migration and every document version that the database holds must be
  known to the release.
- Every migration that the release knows must be applied, unless this attempt
  will still run its migration.

The rule names no other release and no earlier operation. So it also covers a
migration or a document that came from an operation that ended long ago. Each
set is complete: a highest number and a count can hide an unknown version below
the head.

**When.** It applies to every start, in every mode, and to every recovery except
`abort_unchanged`, which starts nothing and changes nothing. Activation starts
nothing either. The host measures the database itself, each time:

1. at admission of a deployment or rollback, and when `recover` accepts
   `restore_previous` or `settle_repaired`, to refuse before downtime; and
2. again directly before each `host_apply`, `render`, `migrate` and `start`,
   which only follow a finished `quiesce` of the same attempt. This one decides,
   because a server can write a newer document version until it stops, and a
   migrator can still run until its end is proved.

A measurement is used in the call that read it and never stored or repeated from
a request. An unreadable, empty or malformed answer refuses with
`evidence_unavailable`, and an uncovered database with `precondition`. If the
database does not answer, repair it first. If the check refuses a release,
propose one that knows more, or let the attempt migrate.

**What it relies on.** goose applies each migration and its version row in one
transaction, so a row exists exactly when its migration applied. A test refuses
`NO TRANSACTION` and Go migrations; a change that needs one must first replace
this check. goose stores no content, so a number must keep its meaning once a
released migration used it, and a document version likewise. A release that
reuses a number needs an attended procedure outside this program. Stored data
without a `schema_version` column, such as `projects.document`, is outside the
second set. A change to it that an older server cannot read needs a migration,
which the first set then shows.
