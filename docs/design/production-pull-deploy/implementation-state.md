# Production pull deployment host state

Part of the [implementation](implementation.md), which holds the decisions,
layout, tests and disabled state. The [protocol](protocol.md) owns the schemas
and [execution](execution.md) the required behavior.

## Files and locks

| Path                                      | Owner, mode        | Content                                                              |
| ----------------------------------------- | ------------------ | -------------------------------------------------------------------- |
| `/var/lib/aboutme/fence.json`             | root 0644, exists  | Adds `delivery`; existing fields keep their meaning                  |
| `/srv/data/deployments/.lock`             | root 0600          | Delivery lock                                                        |
| `/srv/data/deployments/<id>/journal.json` | root 0600, in 0700 | `Journal`, including the request; evidence and step logs beside it   |
| `/srv/data/deployment-config/<n>.json`    | root 0600, in 0700 | Configuration baseline for revision `n`                              |
| `/etc/aboutme/pull/baseline.key`          | root 0400, in 0700 | Key for baseline fingerprints                                        |
| `/var/lib/aboutme-deploy/`                | root 0700          | Bare `source.git`, `checkout/`, first observation, budget, TUF cache |
| `/run/aboutme-deploy/`                    | root 0700          | Session, challenge, receipt, ban identifier, `permit.json`           |
| `/var/lib/aboutme/deploy-status/`         | root 0755, exists  | [Public status](status-and-threats.md), written from the state above |

A baseline covers `/etc/aboutme/*.env`, `/etc/aboutme/secrets/` without its
`staging` directory, and the names and IDs of the referenced Podman secrets.

**Fence fields.** Admission sets `operation_id` to the unpadded base64url
SHA-256 of the canonical `Binding`, which has the 43 characters `deploy-host.sh`
expects, plus `operation_kind` and `operation_tag`. The same rename sets
`delivery.owner` and the consumed generation. Go is the only writer of
`delivery`. It keeps all other fields, writes under the existing `fence.lock`,
and uses file fsync, rename and directory fsync.

**Lock order:** bundle, delivery, retention, fence, workload. This extends the
existing order. Admission takes the bundle lock exclusively, so it waits for
every host operation entry point and the installer. Go holds the delivery and
fence locks only around a read, a check and a write, never while a step runs,
because steps take the fence lock themselves. The fence check in a unit's
`ExecStartPre=` calls `permit` under a shared fence lock; `permit` takes no
lock.

## Units

| Unit                               | Settings that matter                                                                                                      |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `aboutme-deploy.service`           | `Type=exec`, `RuntimeMaxSec=8h`, `Restart=no`, `KillMode=control-group`, `TimeoutStopSec=20min`, `ExecStopPost=… cleanup` |
| `aboutme-deploy-reconcile.service` | `Type=oneshot`; started by `OnSuccess=` and `OnFailure=` of the deploy unit, and at boot once enrolled                    |
| `aboutme-converge.service`         | `Type=oneshot`, `PrivateNetwork=yes`, `MemoryMax=256M`, `TimeoutStartSec=30min`                                           |
| `aboutme-pull.service`, `.timer`   | `Type=oneshot`, `TimeoutStartSec=120`; [timer values](execution.md#discovery-admission-and-execution)                     |

The deploy unit is `exec`, not `oneshot`: systemd ignores `RuntimeMaxSec=` for
oneshot units. The converge unit has no ordering or binding to the deploy unit;
cleanup stops it and proves it inactive. `TimeoutStopSec=` also bounds
`ExecStopPost=` in systemd 255, the Ubuntu 24.04 version. If cleanup runs out of
that time, for example while a job refuses to stop, the reconciliation unit runs
it again without a limit. A failure also starts the existing alert unit.

## Transitions

`J` is a journal write and `F` a fence write. Each is durable before the next
column starts. "Before" and "after" mean a crash before the action finishes and
after it, but before the last write.

| Transition           | Intent                                                                                     | Action                     | Result and commit                                                                      | State after a crash                                                            | Way forward                                                                               |
| -------------------- | ------------------------------------------------------------------------------------------ | -------------------------- | -------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------- |
| Enroll               | Baseline 0                                                                                 | Measure host               | F `delivery`, paused                                                                   | Not enrolled                                                                   | Repeat                                                                                    |
| Admit                | J `admitted`, no executor                                                                  | None                       | F owner, generation and operation fields                                               | Before F: journal without authority. After F: owned, never started             | The next admission deletes the journal; otherwise reconcile, then `abort_unchanged`       |
| Claim executor       | None                                                                                       | None                       | J executor; cleanup `pending`                                                          | Owned with a dead executor                                                     | Cleanup or reconciliation, then recover                                                   |
| Prepare, back up     | J pending step                                                                             | Step                       | J next phase, step cleared                                                             | Serving untouched in both cases                                                | Cleanup leaves serving; `abort_unchanged`                                                 |
| Quiesce              | J `quiesce_intent`, step                                                                   | Step                       | J `quiescent`                                                                          | Before: serving partly stopped. After: maintenance up                          | Cleanup finishes maintenance; `restore_previous`                                          |
| Maintenance proof    | Challenge in `/run`                                                                        | Laptop check               | J proof hash, phase                                                                    | Maintenance up                                                                 | `restore_previous`                                                                        |
| Apply host files     | J `host_write_intent`, step                                                                | Converge                   | J `host_applied`                                                                       | Files possibly changed                                                         | `settle_repaired`                                                                         |
| Render               | J `render_intent`, step                                                                    | Step                       | J `rendered`                                                                           | Units old, mixed or new                                                        | `settle_repaired`                                                                         |
| Migrate              | J `migration_intent`, step; then F raises the floor to the target's schema floor if higher | Step                       | J `migrated`                                                                           | Before: floor possibly raised, migration unknown. After: applied, not recorded | `settle_repaired`; nothing repeats the migration by itself                                |
| Start, switch edge   | J `startup_intent`, step                                                                   | Steps                      | J `started`                                                                            | Target possibly serving                                                        | Cleanup returns to maintenance; `settle_repaired`                                         |
| Smoke                | J step for timers, ban add, ban remove                                                     | Step, receipt              | J proof hash; then `ready_to_commit`                                                   | Test ban possibly left; it expires in three minutes                            | Cleanup removes it; `settle_repaired`                                                     |
| Commit               | J `ready_to_commit`; activation also sets `activation_intent`                              | None                       | F completion, installed snapshot, floor and revision in one rename; then J `committed` | Before F: not deployed. After F: deployed                                      | Before F: `settle_repaired`, or `restore_previous` for activation. After F: J is repaired |
| Clean up             | J cleanup `running`; without completion also phase `failed`                                | Per the [table][cleanup]   | J `done`, or `unknown`                                                                 | Cleanup partly done                                                            | Reconciliation runs the same cleanup again                                                |
| Release ownership    | None                                                                                       | Prove executor gone; prune | F clears owner and operation fields; then J `complete`                                 | Before F: still owned. After F: journal says `committed`                       | Reconcile again; J is repaired from the completion                                        |
| Recover              | J `recovering`, recovery record; then F `operation_tag`                                    | Start the unit             | Claim executor with attempt plus one                                                   | Recovery recorded, nothing running                                             | Repeat `recover`; the same or a stronger action is accepted                               |
| Begin configuration  | None                                                                                       | None                       | F `config_change`, revision                                                            | Before F: nothing. After F: barrier up                                         | Edit, then finish                                                                         |
| Finish configuration | Baseline `n+1`                                                                             | Validate inputs            | F `config_revision`, revision, barrier cleared                                         | Barrier stays; the unselected baseline is replaced on retry                    | Fix the input and repeat with the same change ID                                          |
| Pause, resume        | Resume enables the timer first                                                             | None                       | F `paused`, revision; pause then disables the timer                                    | An enabled timer with `paused` true exits before any request                   | Repeat                                                                                    |

[cleanup]: execution.md#completion-and-cleanup

`run` claims a journal in two cases only: it has no executor yet, or its phase
is `recovering` and the prior cleanup is `done` or `unknown`. A claim sets
cleanup to `pending`, so a second start of the same journal refuses.

The closed schemas express every row without a new field. A failed cleanup, a
repair and a raised floor use the existing `cleanup`, `recovery` and
`installed.minimum_tag` values.

## Startup guard

`fence.sh check` keeps its current rules, then calls `permit` when `delivery`
exists. `permit` accepts:

1. maintenance, PostgreSQL and CrowdSec units, as the fence does today;
2. a unit whose rendered digest equals the installed snapshot, when there is no
   owner, when the owner's completion exists, or when its readable journal has
   no quiesce intent;
3. otherwise only a unit and digest listed in `permit.json` for the current boot
   and the live invocation of `aboutme-deploy.service`.

Rule 2 keeps the site up through a reboot during a backup.

## Every held state has an exit

| State                                                   | Exit                                                                      |
| ------------------------------------------------------- | ------------------------------------------------------------------------- |
| No intent set                                           | `abort_unchanged`                                                         |
| Only quiesce or activation intent                       | `restore_previous`                                                        |
| Host-write, render, migration or startup intent         | `settle_repaired`                                                         |
| Preconditions of the first two rows no longer hold      | `settle_repaired`                                                         |
| Committed, cleanup not done                             | Fix the reported cause, then start the reconciliation unit                |
| Not committed, cleanup `unknown`                        | `settle_repaired`, which proves the consumers stopped itself              |
| Target release is defective                             | `settle_repaired` with a newer release, verified like an SSH deployment   |
| Installed host script is defective                      | `settle_repaired`, recovery `config_begin`, `install.sh`, `config_finish` |
| Control program is defective                            | `control.sh install`, then recover                                        |
| Journal or `delivery` missing, unreadable or mismatched | `enroll --replace <epoch>`                                                |

`enroll --replace` requires that `/srv/data` is mounted, the old journal is not
valid, no deploy or converge unit is active, no migrator session exists, no
key-change marker exists, and serving either matches one consistent
`release.json` or is stopped. It measures the host, writes a new paused epoch
and clears the derived operation fields in one rename. Every older request then
fails on its epoch.

## Host operations beside a deployment

Both kinds of work need the same `operation_id`, so the second `fence.sh lock`,
`lock-for` or admission refuses.

| Unresolved                    | Refused until it settles                                                                                                               | Still allowed                                    |
| ----------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| Account deletion              | Admission, `config_begin`, installer, key rotation                                                                                     | Pause, status; polling defers                    |
| Key rotation or its marker    | Same, plus every start the marker blocks                                                                                               | Pause, status, the rotation's own recovery       |
| Deployment owner              | Account deletion, key rotation, ordinary `config_begin`, secret changes, installer, `fence.sh release`, `clear`, `raise`, `rebind-for` | Pause, status, `recover`, control install        |
| Ordinary configuration change | Admission, resume, account deletion, key rotation, `clear`                                                                             | The installer and secret helper; `config_finish` |

Changes to shared scripts, each active only when `delivery` exists:

- `fence.sh`: refuse `lock` for `deploy`, `rollback`, `activate` and `cutover`,
  and refuse `raise`. During a configuration change, refuse every `lock` and
  `lock-for`. For a delivery owner or a configuration change, refuse `release`
  and `clear`.
- `install.sh` and `secrets-host.sh`: require an open configuration change.
  While a deployment owns the fence, its recovery binding must equal that owner.
- `deploy.sh`: hand over to `aboutme-deploy-check submit`, and refuse
  `--first-deploy`. The host verifier release adds this with the command.

Key rotation code does not change and never writes `delivery`. It replaces flags
and secrets under its own fence. Afterwards the enrolled baseline no longer
matches, so admission refuses. The operator runs `config_begin`,
`config_finish`, and an SSH deployment of the installed tag. Account deletion
changes no deployment input and needs nothing.
