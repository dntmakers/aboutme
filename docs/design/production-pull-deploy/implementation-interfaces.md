# Production pull deployment host interfaces

Part of the [implementation](implementation.md). These shapes let separate
workers build against each other. The [protocol](protocol.md) owns the durable
schemas and its type names, value limits and encoding rules apply here.

## Names

Two values were both called `operation_id`:

| Name            | Where                              | Value                                                 |
| --------------- | ---------------------------------- | ----------------------------------------------------- |
| `deployment_id` | `Binding`, journal directory       | UUIDv4 that admission creates                         |
| Fence token     | Existing `fence.json.operation_id` | Unpadded base64url SHA-256 of the canonical `Binding` |

The token has the 43 characters `deploy-host.sh` expects. The five **operation
fields** of the fence are `operation_id`, `operation_kind`, `operation_tag`,
`operation_started_at` and `operation_checked_at`. In these pages **delivery
owner** means `delivery.owner` in the fence, never a host operation.

## Enrollment

`release.json` and `maintenance.json` hold tags, numbers and image digests only,
so the host cannot measure every `Installed` field. Decided: the laptop builds a
candidate, and the host checks what it can.

```text
Candidate = {
  schema:1, release:Release, server:H, web:H, caddy:H, observer:ObserverState?,
  maintenance:ObserverState, bundle_commit:SHA, bundle_hash:H, policy_hash:H,
  toolchain_hash:H, minimum_tag:Tag
}
```

`aboutme-deploy-check candidate` reads the host's release records over SSH, adds
the public release facts, verifies provenance, and prints the JSON and its hash.
The operator compares them and runs `enroll --confirm <hash>` with the same
bytes on stdin, without a trailing newline.

| Field                                                         | Source of truth                                                                                |
| ------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `release.tag`, `server`, `web`, `caddy`                       | Host: `release.json`, the rendered units and, for running units, the container's image         |
| `maintenance.tag`, `maintenance.digest`                       | Host: `maintenance.json`, which must agree with `release.json`                                 |
| `observer.digest`, null observer                              | Host: rendered observer unit, or its absence                                                   |
| `bundle_hash`, `policy_hash`, `toolchain_hash`, `minimum_tag` | Host: see [measured hashes](#measured-hashes); the fence                                       |
| `release.tag_object`, `source_commit`, `release_id`           | Candidate: bound by the confirmed hash                                                         |
| `maintenance.source_commit`, observer tag and `source_commit` | Candidate: bound by the confirmed hash                                                         |
| `bundle_commit`                                               | Candidate; the host has already matched the bundle hash                                        |
| `config_revision`, `applied_config_revision`                  | Host: 0 and 0 when the [applied check](#applied-configuration-check) passes, otherwise 1 and 0 |

One disagreement on a measured field refuses the write. A wrong value in a bound
field cannot change what runs: it makes a later request fail, and
`enroll --replace` corrects it.

A first `enroll` needs an [idle](implementation-state.md#commands-and-locks)
host without `delivery`. `enroll --replace <epoch>` is accepted in two cases:
the host is idle; or there is a delivery owner whose journal is missing,
unreadable or mismatched, the state is
[contradictory](implementation-state.md#contradictory-states), or `delivery`
itself does not decode. `<epoch>` is the enrolled one. Pass the word
`unreadable` instead when `delivery` does not decode, and only then. Every
enrollment requires a mounted `/srv/data`, no deploy or converge unit, no
migrator session, and serving that is either consistent with `release.json` or
stopped.

It writes a new epoch with `paused` true. Before that write it enables the
reconciliation unit, which runs at boot once enrolled, and a replacement
disables the polling timer. `unenroll` disables both after its write and
succeeds again without an enrollment, so an interrupted run can finish. It
clears the five operation fields only if the fence token derives from the
retained owner, or if `delivery` is unreadable and the kind is `deploy`,
`rollback` or `activate`. Any other owner is a host operation and keeps its
fields.

## Measured hashes

| Value             | Request side, from the coordinator commit                  | Host side                                                                          |
| ----------------- | ---------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `bundle_hash`     | `managed.json` entries with the hash of each source file   | Installed `managed.json` entries with the hash, owner, group and mode of each path |
| `policy_hash`     | `deploy/vn/pull/control/policy.json` and `allowed_signers` | The same two files in the running control package                                  |
| `toolchain_hash`  | `deploy/vn/ansible/requirements.lock`                      | The lock copied into the completed toolchain directory                             |
| `control_version` | Last entry of `deploy/vn/pull/control/versions.json`       | Integer compiled into the running program                                          |

Admission compares all four, the configuration baseline, and every other
[host-measured field](#enrollment) of `Installed` before it writes anything:
release tag, image digests, maintenance and observer. A mismatch refuses with
`drift` and spends no generation. So a host that a key rotation repair moved to
a newer image cannot admit a deployment that would restore the wrong one. The
enrolled `bundle_hash` must match too, because `abort_unchanged` could otherwise
never prove an unchanged host. The enrolled policy and toolchain hashes need not
match: a control upgrade changes them, and the next deployment records them. A
commit that changes only tests or documentation changes no value. `prepare`
repeats the comparison, because files can change after admission.

Admission also copies `release.json` to `previous-release.json`. Its tags and
digests must equal `journal.previous`; admission reads them from the copied
bytes and refuses with `drift` otherwise. `restore-previous` receives those
copied bytes, because `Installed` does not hold the image owner.

A change to `install.sh` that alters no managed file is not detected, as today.
The runbook reruns the installer whenever that script changes.

```text
Managed = { schema:1, files:ManagedFile[] }
ManagedFile = {
  source:string, path:string, owner:string, group:string, mode:string,
  converge:boolean
}
BundleEntry = { group:string, mode:string, owner:string, path:string, sha256:H }
```

`deploy/vn/ansible/managed.json` holds `Managed`, sorted by `path`. `source` is
relative to `deploy/vn/`; `path` is absolute; `mode` is four octal digits. It
lists each file that `install.sh` copies unchanged, including itself, installed
as `/usr/local/lib/aboutme/managed.json`. It omits files the installer only
creates when absent. `converge` is true for the files Ansible checks.
`bundle_hash` hashes the canonical array of `BundleEntry`, sorted by `path`.

## Applied configuration check

A configuration is applied when server, web and serving Caddy all run and none
predates it. For each unit the host requires:

1. it is active; a stopped unit fails the check;
2. `NeedDaemonReload` is `no`. systemd compares the times of the unit it loaded
   and of its `SourcePath`, and Podman's generator sets `SourcePath` to the
   Quadlet file, so a rendered file that was not reloaded fails; and
3. this order of times: the last change of each template, environment file and
   secret the unit names (`ctime` for files, `UpdatedAt` for Podman secrets),
   then the `ctime` of the rendered unit, then the start of the unit.

The start is the current time minus the age that `ActiveEnterTimestampMonotonic`
gives, so a clock step after the start does not move it. The check also refuses
when `NTPSynchronized` is `no` or when any stamp lies in the future. One gap
remains: a file written while the clock was behind. CrowdSec's startup gate,
which both edges need, already waits for time synchronization, so this needs a
clock that went wrong while running.

`config_finish` runs this check, except in recovery. If it passes, it sets
`applied_config_revision` to the new revision in the same write, and no
deployment is needed. That is the normal result after a key rotation, which
renders and restarts the units itself. If it fails, the applied revision stays
behind until an SSH deployment. Recovery sets it only at terminal completion,
after it started the units itself. An enrollment of a stopped host never does.

Podman lists only mounted secrets in a container's inspection, not environment
secrets, so secret IDs alone cannot prove this.

## Floors

Every floor change keeps going through `fence.sh raise`, under the
[release floor](../release-floors.md) rules. When `delivery` exists, `raise`
updates `installed.minimum_tag` and increments the expectation revision in the
same rename. This is the only change to `delivery` that Go does not write. When
`delivery` is not an object, `raise` still raises the top-level floor and leaves
`delivery` alone. After the lock is free it runs `aboutme-deploy refresh-status`
if `delivery` exists, so notice runs also refresh public status. It stops that
program after 30 seconds. A failure there only leaves the old status, whose hash
a later request cannot match. Raising to the floor already set still increments
the revision, and `raise` refuses when the revision cannot grow.

| Limit            | Read from                                                                                                        | Enforced                                                                     |
| ---------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| Tracked floor    | New read-only `fence.sh floor`, which prints `floor_tag` of the installed script                                 | At admission, and again by `raise`                                           |
| Schema floor     | `apps/server/migrations/schema-floor` at `release.source_commit` in `source.git`, with the checks of `deploy.sh` | [Acceptance check](recovery.md#acceptance-check), for every release and mode |
| Activation limit | Tracked floor                                                                                                    | [Acceptance check](recovery.md#acceptance-check) of `activate`               |
| Security floor   | `minimum_release` in the fence                                                                                   | Admission of every mode, `checkpoint`, and each unit start                   |

A deployment raises only the schema floor, before its migration. Activation
raises the target release itself. Commit raises nothing.

## Shell contract

Go runs a step with an argument array, no shell, an empty environment except
`PATH` and `LANG`, closed stdin, and at most 64 KiB of stdout. Exit 0 means the
command returned, not that the effect is proved: Go measures the result before
it writes the next phase. It keeps the last 16 KiB of stderr in a root-only file
beside the journal and logs only step name and outcome.

| Pending step   | `deploy-host.sh` step                       | Proof before the next phase                                                           |
| -------------- | ------------------------------------------- | ------------------------------------------------------------------------------------- |
| `prepare`      | `pull`, `secrets-check`, `render-check`     | Exact image digests present; hashes and baseline unchanged                            |
| `backup`       | `backup-label`, `backup`, `backup-label`    | A new completed label annotated with the target tag                                   |
| `quiesce`      | `timers-stop`, `maintenance-up`, `app-down` | `quiescence`: maintenance active; edge, Go, web and jobs stopped; no migrator session |
| `host_apply`   | none; starts `aboutme-converge.service`     | [Convergence result](implementation.md#ansible)                                       |
| `render`       | `render`, or `restore-previous <json>`      | Rendered digests and `release.json` equal the wanted release                          |
| `migrate`      | `migrate`                                   | Unit result success, no migrator session, database check                              |
| `start`        | `app-up`                                    | Running digests and local readiness                                                   |
| `switch_edge`  | `maintenance-down`                          | Maintenance container absent                                                          |
| `start_timers` | `timers-start`                              | Expected timers active                                                                |
| `ban_add`      | `ban-test add <ip>`                         | One decision ID; external 403 receipt                                                 |
| `ban_remove`   | `ban-test del <id>`                         | That ID absent; external 200 receipt                                                  |
| `activate`     | none; `fence.sh raise`                      | Floor equals the target                                                               |

New or changed steps:

- `render-check` takes the arguments of `render` and runs every check `render`
  makes before its first write: image shapes, `maintenance.json`, the fence
  check, flag values and floors through `flags_preflight`, and secret selection.
  It writes nothing. The URL-client guard needs a stopped server, so only
  `render` repeats that proof.
- `backup-label` prints the newest completed label for the tag, or an empty
  line.
- `quiescence` prints
  `{schema:1,units:[{unit,active_state,job}],containers:[string],migrator_sessions:U}`.
- `database-versions` prints the two sets of the
  [database check](recovery.md#database-check) as
  `Versions = { migrations:ID[], documents:ID[] }`, each in ascending order,
  from one read-only transaction as `aboutme_migrator`. It finds the tables with
  a `schema_version` column in the catalog of the public schema, so a new table
  is never missed and an older schema still answers. It gives up after ten
  seconds. `migration-state` stays for `deploy.sh` only: it prints the highest
  row ID, not the highest version.
- `ban-test add` prints the decision ID that `cscli decisions list -o json`
  returns for the address and the reason `aboutme-deploy-smoke`. `del` takes the
  ID. It never deletes by address. If a crash loses the ID, cleanup waits until
  the three-minute ban is gone.
- `maintenance-up` takes the maintenance image and its tag, from the snapshot
  that the operation installs. Today it records the operation's tag even when a
  rollback keeps an older image.
- `render` and `restore-previous` take the observer argument `none`, which stops
  and removes its unit; today an empty one keeps it. `restore-previous` also
  takes the maintenance image and tag, in place of the saved ones.
- `app-down` also stops web.
- `checkpoint` names its precondition `deploy-host-step`.

`fence.sh` finds the program at `/opt/aboutme/deploy/current/aboutme-deploy`,
and so does the laptop. `install-control.sh` replaces that link last. Systemd
units name the versioned path.

`fence.sh input-check` tells `install.sh` and `secrets-host.sh` whether a write
is allowed. It takes only the shared fence lock, never the bundle lock that the
installer already holds. It succeeds without `delivery`, with an open ordinary
configuration change, or with a recovery change bound to the delivery owner. In
that last case it also stands in for the installer's check that nothing owns the
fence.

## Policy and baseline

```text
Policy = {
  schema:1, repository_id:ID, ci_workflow_id:ID?, release_workflow_id:ID?,
  approval_workflow_id:ID?, environment_id:ID?, maintainer_ids:ID[], floor:Floor?,
  denied_commits:SHA[]
}
Floor = { tag:Tag, source_commit:SHA, server:H, web:H, caddy:H }
Baseline = { schema:1, files:BaselineFile[], secrets:BaselineSecret[] }
BaselineFile = { path:string, uid:U, gid:U, mode:string, fingerprint:H }
BaselineSecret = { name:string, id:string }
```

`floor` is `F`; null blocks `resume_polling`, and so does any other null. Arrays
are sorted by their first field. A fingerprint is an HMAC-SHA-256 under
`baseline.key`. The key and the baselines never leave the host.

## Start permit

```text
Permit = {
  schema:1, binding:Binding, boot_id:UUID, invocation_id:string,
  units:PermitUnit[]
}
PermitUnit = { unit:string, digest:H }
```

The coordinator writes `/run/aboutme-deploy/permit.json` before the first start
that needs it and removes it in cleanup. `unit` is the exact name passed to
`fence.sh check`, such as `aboutme-server`, `aboutme-migrate` or
`aboutme-job@media-orphan-sweep`. A job's digest is the server digest.

## Administrative replies

`admin` reads one canonical `AdminCommand` from stdin, without a trailing
newline, and prints one canonical line of at most 16 KiB. Stderr stays empty.

```text
Reply = { schema:1, ok:true, result:Result } | { schema:1, ok:false, error:ErrorCode }
ErrorCode = "invalid_request"|"not_enrolled"|"stale"|"not_paused"|"owned"
  |"not_owned"|"config_open"|"drift"|"busy"|"evidence_unavailable"
  |"evidence_refused"|"precondition"|"egress"|"unsafe_state"|"internal"
```

| Exit | Meaning                                                    | Codes                          |
| ---: | ---------------------------------------------------------- | ------------------------------ |
|    0 | Done, or already done by the same command                  |                                |
|    1 | Refused or failed; nothing changed unless `status` says so | All codes not listed below     |
|    2 | Malformed input                                            | `invalid_request`              |
|    3 | Nothing changed; the same command can be sent again        | `busy`, `evidence_unavailable` |

| Verb or command                                            | Result                                                   |
| ---------------------------------------------------------- | -------------------------------------------------------- |
| `status`                                                   | `AdminStatus`, or `not_enrolled`                         |
| `pause`, `resume_polling`, `config_begin`, `config_finish` | `{expectation:Expectation, config_change:ConfigChange?}` |
| `attend`                                                   | `Attendance`                                             |
| `submit`, `recover`                                        | `Binding`                                                |
| `challenge`                                                | `ChallengeReply`                                         |
| `proof`                                                    | `{accepted:boolean}`                                     |
| `enroll`                                                   | `{expectation:Expectation, config_change:null}`          |
| `unenroll`, `hold`, `refresh-status`                       | `{enrolled:boolean}`                                     |

```text
AdminStatus = { status:Status, operation:OperationView? }
OperationView = {
  next_recovery_attempt:ID, pending_step:Step?, quiesce_intent:boolean,
  host_write_intent:boolean, render_intent:boolean, migration_intent:boolean,
  startup_intent:boolean, activation_intent:boolean, migration:MigrationRun?,
  database:Versions?, last_proposal:Tag?,
  allowed_actions:RecoveryAction[]
}
```

The codes for cases that no other rule names:

| Case                                                                                                                         | Code                   |
| ---------------------------------------------------------------------------------------------------------------------------- | ---------------------- |
| Confirmed hash is not the candidate's                                                                                        | `invalid_request`      |
| Request created in the future, unsynchronized clock, no armed session, release order, floor, database check, marker, no host | `precondition`         |
| Expired request                                                                                                              | `stale`                |
| Evidence older than 120 seconds, or the database does not answer                                                             | `evidence_unavailable` |
| `publication` does not fit the release, unknown workflow or environment, denied commit                                       | `evidence_refused`     |
| Active deploy, converge or reconcile unit, migrator session                                                                  | `busy`                 |
| A host operation holds the fence                                                                                             | `owned`                |
| Serving differs from `release.json`                                                                                          | `drift`                |
| `delivery` unreadable or contradictory, enrolled baseline missing, data not mounted                                          | `unsafe_state`         |

Sending an admitted request again returns its binding while it owns the fence. A
repeated `pause` answers `stale`, because the first one advanced the revision.

While the policy names no floor `F`, every release is legacy: `publication` must
be null and GitHub requests refuse. Activation also needs the
[applied check](#applied-configuration-check) to pass, because no other
measurement proves that the units run.

`operation` is non-null while there is a delivery owner with a readable journal.
The laptop builds the `RecoveryRecord` from it. `last_proposal` is the release
of the current recovery. `database` shows what a proposal must know; it is null
when the database does not answer. `recover` refuses with `stale` unless the
record's `recovery_attempt` is the next one, and it measures the database again.

After a lost reply, read `status` before sending anything else.

**When the disk cannot sync.** Every command syncs what it read before it
answers. If that fails, it answers `internal` and shows nothing of what it read,
because a power cut could still undo it. For the two directories this means:

| Cannot sync                   | `status`, `refresh-status` | `hold`, `pause`                                                       | Public status |
| ----------------------------- | -------------------------- | --------------------------------------------------------------------- | ------------- |
| The fence's directory         | `internal`                 | `internal`; nothing changes, unless only the new write failed to sync | Stays old     |
| The owner's journal directory | `internal`                 | `internal`, but the pause is written, and `pause` stops the timer     | Stays old     |

Then stop polling with `systemctl disable --now aboutme-pull.timer`, and look at
the fence with `fence.sh read`, which prints the file without a sync. Admission
and every step fail the same way, so nothing new starts.
