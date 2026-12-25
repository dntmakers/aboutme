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
bytes on stdin.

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

`enroll --replace <epoch>` is accepted in two cases: there is no delivery owner
and no configuration change; or there is an owner, and its journal is missing,
unreadable or mismatched. `<epoch>` is the enrolled one. Pass the word
`unreadable` instead when `delivery` does not decode, and only then. Every
replacement requires a mounted `/srv/data`, no deploy or converge unit, no
migrator session, and serving that is either consistent with `release.json` or
stopped.

It writes a new epoch with `paused` true. It clears the five operation fields
only if the fence token derives from the retained owner, or if `delivery` is
unreadable and the kind is `deploy`, `rollback` or `activate`. Any other owner
is a host operation and keeps its fields.

## Measured hashes

| Value             | Request side, from the coordinator commit                  | Host side                                                                          |
| ----------------- | ---------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `bundle_hash`     | `managed.json` entries with the hash of each source file   | Installed `managed.json` entries with the hash, owner, group and mode of each path |
| `policy_hash`     | `deploy/vn/pull/control/policy.json` and `allowed_signers` | The same two files in the running control package                                  |
| `toolchain_hash`  | `deploy/vn/ansible/requirements.lock`                      | The lock copied into the completed toolchain directory                             |
| `control_version` | Last entry of `deploy/vn/pull/control/versions.json`       | Integer compiled into the running program                                          |

Admission compares all four, and the configuration baseline, before it writes
anything. A mismatch refuses with `drift` and spends no generation. A commit
that changes only tests or documentation changes no value. `prepare` repeats the
comparison, because files can change after admission.

A change to `install.sh` that alters no managed file is not detected, as today.
The runbook reruns the installer whenever that script changes.

```text
Managed = { schema:1, files:ManagedFile[] }
ManagedFile = {
  source:string, path:string, owner:string, group:string, mode:string,
  converge:boolean, handler:string?
}
BundleEntry = { group:string, mode:string, owner:string, path:string, sha256:H }
```

`deploy/vn/ansible/managed.json` holds `Managed`, sorted by `path`. `source` is
relative to `deploy/vn/`; `path` is absolute; `mode` is four octal digits. It
lists each file that `install.sh` copies unchanged, including itself, installed
as `/usr/local/lib/aboutme/managed.json`. It omits files the installer only
creates when absent. `converge` is true for the files Ansible checks. `handler`
is null for every file in the first version. `bundle_hash` hashes the canonical
array of `BundleEntry`, sorted by `path`.

## Applied configuration check

A configuration is applied when no running unit predates it. For server, web and
serving Caddy, the host requires this order of times:

1. the last change of each template, environment file and secret the unit names
   (`ctime` for files, `UpdatedAt` for Podman secrets); then
2. the `ctime` of the rendered unit; then
3. the start of its container.

`config_finish` runs this check. If it passes, it sets `applied_config_revision`
to the new revision in the same write, and no deployment is needed. That is the
normal result after a key rotation, which renders and restarts the units itself.
If it fails, the applied revision stays behind until an SSH deployment.

Podman lists only mounted secrets in a container's inspection, not environment
secrets, so secret IDs alone cannot prove this.

## Floors

Every floor change keeps going through `fence.sh raise`, under the
[release floor](../release-floors.md) rules. When `delivery` exists, `raise`
updates `installed.minimum_tag` and increments the expectation revision in the
same rename. This is the only change to `delivery` that Go does not write.

| Limit            | Read from                                                                                                        | Enforced                                                                |
| ---------------- | ---------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| Tracked floor    | New read-only `fence.sh floor`, which prints `floor_tag` of the installed script                                 | At admission, and again by `raise`                                      |
| Schema floor     | `apps/server/migrations/schema-floor` at `release.source_commit` in `source.git`, with the checks of `deploy.sh` | Admission of `deploy`: at most the target and at most the tracked floor |
| Activation limit | Tracked floor                                                                                                    | Admission of `activate`: the target is at most the tracked floor        |
| Security floor   | `minimum_release` in the fence                                                                                   | Admission of every mode, `checkpoint`, and each unit start              |

A deployment raises only the schema floor, before its migration. Activation
raises the target release itself. Commit raises nothing.

## Shell contract

Go runs a step with an argument array, no shell, an empty environment except
`PATH` and `LANG`, closed stdin, and at most 64 KiB of stdout. Exit 0 means the
command returned, not that the effect is proved: Go measures the result before
it writes the next phase. It keeps the last 16 KiB of stderr in a root-only file
beside the journal and logs only step name and outcome.

| Pending step   | `deploy-host.sh` step                       | Proof before the next phase                                        |
| -------------- | ------------------------------------------- | ------------------------------------------------------------------ |
| `prepare`      | `pull`, `secrets-check`, `render-check`     | Exact image digests present; hashes and baseline unchanged         |
| `backup`       | `backup-label`, `backup`, `backup-label`    | A new completed label annotated with the target tag                |
| `quiesce`      | `timers-stop`, `maintenance-up`, `app-down` | `quiescence`: maintenance active; edge, Go, web and jobs stopped   |
| `host_apply`   | none; starts `aboutme-converge.service`     | [Convergence result](implementation.md#ansible)                    |
| `render`       | `render`, or `restore-previous <json>`      | Rendered digests and `release.json` equal the wanted release       |
| `migrate`      | `migration-state`, `migrate`                | Unit result success, no migrator session, expected final migration |
| `start`        | `app-up`                                    | Running digests and local readiness                                |
| `switch_edge`  | `maintenance-down`                          | Maintenance container absent                                       |
| `start_timers` | `timers-start`                              | Expected timers active                                             |
| `ban_add`      | `ban-test add <ip>`                         | One decision ID; external 403 receipt                              |
| `ban_remove`   | `ban-test del <id>`                         | That ID absent; external 200 receipt                               |
| `activate`     | none; `fence.sh raise`                      | Floor equals the target                                            |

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
- `ban-test add` prints the decision ID that `cscli decisions list -o json`
  returns for the address and the reason `aboutme-deploy-smoke`. `del` takes the
  ID. `clear <ip>` deletes by ID each decision with that address and reason, for
  cleanup after a lost ID. It never deletes by address alone.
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

`admin` reads one canonical `AdminCommand` from stdin and prints one canonical
line of at most 16 KiB. Stderr stays empty.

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

| Verb                                                       | Result                                                   |
| ---------------------------------------------------------- | -------------------------------------------------------- |
| `status`                                                   | `Status`, or `not_enrolled`                              |
| `pause`, `resume_polling`, `config_begin`, `config_finish` | `{expectation:Expectation, config_change:ConfigChange?}` |
| `attend`                                                   | `Attendance`                                             |
| `submit`, `recover`                                        | `Binding`                                                |
| `challenge`                                                | `ChallengeReply`                                         |
| `proof`                                                    | `{accepted:boolean}`                                     |

After a lost reply, read `status` before sending anything else.

## Go interfaces

`internal/run` declares what it needs; other packages implement it.

```go
type EvidenceSource interface {
  ForRequest(context.Context, protocol.Request) (Evidence, error)
  ForRelease(context.Context, protocol.Tag, protocol.Mode) (Evidence, error)
}

type Evidence struct {
  Release           protocol.Release
  Images            protocol.Images
  Observer          protocol.Observer
  BundleHash        protocol.Hash
  SchemaFloor       *protocol.Tag
  MigrationManifest protocol.Hash
  MigrationHead     int64
  DocumentVersions  []uint64
  OldestRead        time.Time
}

type Host interface {
  Step(ctx context.Context, token string, tag protocol.Tag, step string, args ...string) ([]byte, error)
  Quiescence(context.Context) (Quiescence, error)
  Installed(context.Context) (Measured, error)
  Raise(ctx context.Context, token string, tag protocol.Tag) error
  Permit(context.Context, *protocol.Permit) error
  Converge(ctx context.Context, apply bool) (changed int, err error)
  SeesClient(context.Context, netip.Addr) (bool, error)
}

type Prover interface {
  Prove(context.Context, protocol.Binding, protocol.Check, time.Time) (protocol.Hash, error)
}
```

- `ErrUnavailable` from an evidence source maps to `evidence_unavailable`, and
  `ErrRefused` to `evidence_refused`. Any other error is `internal`.
- `ForRelease` serves recovery proposals. The coordinator does not call it when
  the proposal equals `journal.previous`.
- `Measured` holds the host-measured fields of `Installed` plus the applied
  check. `Permit(nil)` removes the permit.
- `internal/state` offers `Load`, `Update(func(*DeliveryState) error)`,
  `Journal`, `PutJournal` and `WriteStatus`. `Update` runs under the fence lock,
  and each write of the fence or journal is followed by `WriteStatus`.
