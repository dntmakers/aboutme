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

A crash or validation failure retains the configuration barrier and operation
ownership. A fresh `settle_repaired` invocation may resume only the exact
binding and existing change ID after proving the prior invocation and cleanup
terminated; it reuses the reserved revision. No starts or settlement may bypass
an unfinished transaction. If configuration finished before failure, recovery
uses its enrolled baseline and outstanding applied/current mismatch without
silently reserving another revision.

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

Attended rollback uses current controls and maintenance image, skips backup and
migration, and requires verified evidence that the failed release applied no
migration and the target reads every stored document version. It never rewrites
document versions or restores the database automatically. A database restore
explicitly names its recovery target and loss of later writes. Restoring
delivery state or a host snapshot, or losing a journal, requires fresh paused
enrollment with a new epoch.

Recovery requires pause, exact binding/revision, terminated prior executor and
cleanup, and proof that matching migrators, containers, queued starts, and
database sessions cannot execute. It uses a fresh service invocation under
retained ownership, increments `recovery_attempt`, and persists recovery intent
before changes. An existing recovery configuration transaction admits only its
matching `settle_repaired` continuation.

| Recovery action    | Preconditions and terminal outcome                                                                                                                                                               |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `abort_unchanged`  | No quiesce, host-write, render, migration, startup, or activation intent; live state equals previous; settle `aborted`                                                                           |
| `restore_previous` | No host-write, render, migration, or target-startup intent; floors and compatibility permit previous snapshot; attended restoration and fresh proofs settle `restored`                           |
| `settle_repaired`  | Reviewed repair reconciles configuration, migrations, documents, and runtime; non-null `proposed_installed` independently measured and verified before fresh proofs and settlement as `repaired` |

For `settle_repaired`, the supplied snapshot states the requested result,
including any reserved configuration revision; it never proves that result.
Refuse terminal completion unless independent measurements match it, the
baseline remains unchanged, both configuration revisions agree, and no
configuration transaction remains. Other recovery actions require null
`proposed_installed`.

`settle_repaired` accepts any operation with a readable journal, including one
whose cleanup is `unknown`; it proves the stopped state itself. Its proposal is
one of these:

| Proposal                                        | Accepted when                                                                                             | Evidence                                                           |
| ----------------------------------------------- | --------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| Equals `previous`, with the enrolled host files | Its images are on the host, the floor permits it, and the two checks below pass                           | Host measurement only; no network                                  |
| Any other release                               | It is at or above the security floor, never older than the last proposal, and passes the two checks below | As an SSH `deploy`, or `rollback` when it is older than `previous` |

**Host files.** A repair can replace host scripts through its own configuration
change. `config_finish` then enrolls the measured `bundle_hash` with the commit
that the operator names. The previous release with these enrolled host files
still equals `previous`, so it needs no network evidence, even during an outage.
The journal keeps the original snapshot; it needs no second one, because the
fence already holds the enrolled host files and terminal completion measures
them again. Host files that no change enrolled make it another release.

**Older releases.** The journal's `high_water` names the highest release that
dispatched a migration or may have started: the target, or an earlier proposal.
Returning to `previous` does not lower it. A proposal at or above it needs
neither check. Every older proposal needs both, because a release between
`previous` and the target can lack what the target wrote.

**Schema check.** No migration was dispatched, or the migration state equals
`schema_before`. The state is the highest ID and the row count of
`goose_db_version`. It proves that nothing changed only because goose applies
each migration and its version row in one transaction. No migration uses
`NO TRANSACTION` today. A test refuses that annotation and Go migrations; a
change that needs one must first replace this check.

**Document check.** A newer server can store a document version that an older
one cannot read, without any SQL. So either no release other than `previous`
ever started (no startup intent), or `packages/schema/released-versions.json` is
the same blob in `source.git` at the commit of the proposal and of `high_water`.
A missing file counts as a difference, as in `deploy.sh`.

The `recover` transition itself refuses an older release unless the host proved
both; a check without a result counts as failed. If a check fails, propose
`high_water` or a newer release.

A new attempt may propose a newer release than the last one, with a new record
and evidence hash, because the first fix can be defective too. Returning to
`previous` under its own row stays possible.

A cleanup that ended as `unknown` accepts only `settle_repaired`; the other two
actions need `done`. A proposal names equal configuration revisions: the
enrolled one, or the next one when this repair will change the configuration.
Completion refuses a snapshot that differs from the proposal, and a completion
as `repaired` records the current revision as applied. `aborted` keeps the
applied revision, and `restored` keeps it or advances it to the current one, as
measured.

`migrate` is true only when the operator asks for the proposed release's
migration. The host then proves that no earlier migrator remains and writes the
dispatch before it starts the unit. If that attempt ends without a recorded
result, only a new `recover` can dispatch again. Starting the previous release,
by either action, does not set the target-startup intent.

Each attempt proves again that the consumers stopped, by running `quiesce`,
before it changes host files, renders, migrates or starts. A repair that
replaces the release, or follows any render, must then render, run the migration
if asked, and start, in this order, before it opens the edge.

`recover` carries the `RecoveryRecord`. The laptop fills it from the
[operation view](implementation-interfaces.md#administrative-replies), and a
wrong attempt number or migration state refuses. The host checks its hash and
stores it privately beside the journal before the recovery intent. A hash alone
is insufficient. Preserve original intents. `failed` means known failure,
`unknown` means uncertain effects or termination, and `manual_required` means an
unsupported transition. None releases ownership or triggers retry. Terminal
recovery uses the same completion/cleanup protocol. Generic `fence.sh clear`
refuses delivery and configuration transactions.
