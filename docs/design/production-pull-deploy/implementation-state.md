# Production pull deployment host state

Part of the [implementation](implementation.md). The [protocol](protocol.md)
owns the durable schemas, [host interfaces](implementation-interfaces.md) the
other shapes, and [execution](execution.md) the required behavior.

## Files and locks

| Path                                           | Owner, mode        | Content                                                                           |
| ---------------------------------------------- | ------------------ | --------------------------------------------------------------------------------- |
| `/var/lib/aboutme/fence.json`                  | root 0644, exists  | Adds `delivery`; existing fields keep their meaning                               |
| `/srv/data/deployments/.lock`                  | root 0600          | Delivery lock                                                                     |
| `/srv/data/deployments/<deployment-id>/`       | root 0600, in 0700 | `journal.json`, `previous-release.json`, `recovery-<attempt>.json`, step logs     |
| `/srv/data/deployment-config/<epoch>/<n>.json` | root 0600, in 0700 | Configuration baseline for revision `n` of that epoch                             |
| `/etc/aboutme/pull/baseline.key`               | root 0400, in 0700 | Key for baseline fingerprints                                                     |
| `/var/lib/aboutme-deploy/`                     | root 0700          | Bare `source.git`, `checkout/`, `.ansible/`, first observation, budget, TUF cache |
| `/run/aboutme-deploy/`                         | root 0700          | Session, challenge, receipt, ban decision ID, `permit.json`                       |
| `/var/lib/aboutme/deploy-status/`              | root 0755, exists  | [Public status](status-and-threats.md), written after each fence or journal write |

A baseline covers `/etc/aboutme/*.env`, `/etc/aboutme/secrets/` without its
`staging` directory, and the names and IDs of the referenced Podman secrets.

**Fence writes.** Admission writes `delivery.owner`, the consumed generation and
the five [operation fields](implementation-interfaces.md#names) in one rename.
Go writes `delivery` under the existing `fence.lock` with file fsync, rename and
directory fsync; `fence.sh raise` is the one exception. Go keeps every other
field as its raw JSON value. `fence.sh` rewrites the file through jq, so Go
canonicalizes the `delivery` value before its strict comparison. Public status
is written under the same lock, right after the write it describes.

The program changes state only while `/srv/data` and `/var/lib/aboutme` are
mounted and `/var/lib/aboutme` is the same directory as `/srv/data/aboutme`. A
lock holder confirms that its path still names the locked file, and a waiter
always tries the file the path names now. The program and `fence.sh` sync a
state file's directory before they use what they read there, including a missing
journal, so no answer reports a write or a removal that a power cut can still
lose.

The delivery lock protects journals, baselines, recovery records and sessions.
It keeps `run`, `cleanup`, `reconcile` and administrative commands from
interleaving a read of the journal with another's write.

## Commands and locks

**Lock order:** bundle, request, delivery, workload, retention, `fence.lock`.

**Idle** means: no delivery owner, no configuration change, none of the five
operation fields, no key-change or cutover marker, and no active deploy,
converge or reconcile unit. **Polling is active** means enrolled, not paused,
and `aboutme-pull.timer` enabled.

| Command                                                        | Locks, in order                                                            | Preconditions                                                                                                                    |
| -------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `enroll`                                                       | bundle, delivery, `fence.lock`                                             | Idle; no `delivery`                                                                                                              |
| `enroll --replace`, idle                                       | bundle, delivery, `fence.lock`                                             | Idle; matching epoch                                                                                                             |
| `enroll --replace`, broken state                               | bundle, delivery, `fence.lock`                                             | Owner with an unusable journal, a contradictory state, or undecodable `delivery`                                                 |
| `unenroll`                                                     | bundle, delivery, `fence.lock`                                             | Idle; paused; matching epoch. Then it disables the reconcile unit and the timer                                                  |
| `hold`                                                         | `fence.lock`                                                               | None; does nothing without `delivery`. The installer already holds the bundle lock                                               |
| `refresh-status`                                               | `fence.lock`                                                               | None                                                                                                                             |
| `status`, `version`, `permit`                                  | none                                                                       | None                                                                                                                             |
| `pause`                                                        | `fence.lock`                                                               | Matching epoch and revision                                                                                                      |
| `resume_polling`                                               | bundle, delivery, `fence.lock`                                             | Idle; paused; [the switch](implementation.md#disabled-state) conditions                                                          |
| `config_begin`                                                 | bundle, delivery, `fence.lock`                                             | Paused; idle, or a live `settle_repaired` invocation of the delivery owner                                                       |
| `config_finish`                                                | bundle, delivery, `fence.lock`                                             | The exact open change; for a repair, the live attempt as for `config_begin`. The bundle lock proves that the installer has ended |
| `attend`                                                       | delivery                                                                   | Enrolled; no other session for the request                                                                                       |
| `submit`, admission by `discover`                              | bundle, delivery, `fence.lock`                                             | Idle; armed session; paused for `submit`, not paused for `discover`                                                              |
| `challenge`, `proof`                                           | delivery                                                                   | Matching session                                                                                                                 |
| `recover`                                                      | delivery, `fence.lock`                                                     | Paused; delivery owner; executor gone; no completion                                                                             |
| `run`, `cleanup`, `reconcile`                                  | delivery, then `fence.lock`, for each write only                           | The [transitions](#transitions) below                                                                                            |
| `converge`                                                     | none                                                                       | Live invocation with pending step `host_apply`                                                                                   |
| `fence.sh lock`                                                | bundle, `fence.lock`                                                       | As today, plus the refusals below                                                                                                |
| `fence.sh raise`, `checkpoint`, `release`, `clear`, `lock-for` | `fence.lock`                                                               | As today, plus the refusals below                                                                                                |
| `fence.sh check`, `read`, `input-check`                        | `fence.lock` shared                                                        | None                                                                                                                             |
| `fence.sh floor`                                               | none                                                                       | None                                                                                                                             |
| Host operation entry and unit                                  | bundle shared, request, `fence.lock`; the unit adds workload and retention | As today                                                                                                                         |
| `install.sh`                                                   | bundle, retention, `fence.lock`                                            | `input-check` succeeds                                                                                                           |
| `install-control.sh`                                           | bundle; its call to `hold` adds `fence.lock`                               | No deploy or converge unit                                                                                                       |

- Host operation entry points take the bundle lock shared, then their request
  lock. An operation unit keeps the shared bundle lock for its whole run, up to
  45 minutes. Admission takes it exclusively and waits at most 30 seconds, as
  `fence.sh lock` does. Then it answers `busy`, or discovery defers.
- Holding the fence as an owner is not holding `fence.lock`. The lock covers
  only one command or one Go write, and its holder never waits for the workload
  lock. So `job-run.sh`, which holds the workload lock and then runs
  `fence.sh check`, cannot deadlock.
- Go never holds the delivery lock or `fence.lock` while a step runs, because
  steps take `fence.lock` themselves.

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
that time, the reconciliation unit runs it again without a limit. A failure also
starts the existing alert unit.

No unit uses `ReadWritePaths=` or `BindPaths=` on `/srv/data/deployments`,
`/srv/data/deployment-config` or `/var/lib/aboutme`. Each makes its path a mount
point inside the unit. The program refuses a mount at the first two, and at the
third it would take the place of the real data mount that the program requires.

## Transitions

`J` is a journal write and `F` a fence write. Each is durable before the next
column starts. "Before" and "after" mean a crash before the action finishes and
after it, but before the last write.

| Transition              | Intent                                                                                | Action                             | Result and commit                                                                 | State after a crash                                                            | Way forward                                                                         |
| ----------------------- | ------------------------------------------------------------------------------------- | ---------------------------------- | --------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| Enroll, replace         | Baseline                                                                              | Measure host                       | F `delivery`, paused                                                              | Old state stays                                                                | Repeat                                                                              |
| Admit                   | Compare hashes and baseline; `previous-release.json`; J `admitted`, no executor       | None                               | F owner, generation, operation fields                                             | Before F: journal without authority. After F: owned, never started             | The next admission deletes the journal; otherwise reconcile, then `abort_unchanged` |
| Claim executor          | None                                                                                  | None                               | J executor, empty proofs, cleanup `pending`                                       | Owned with a dead executor                                                     | Cleanup or reconciliation, then recover                                             |
| Prepare, back up        | J pending step                                                                        | Step                               | J next phase, step cleared                                                        | Serving untouched in both cases                                                | Cleanup leaves serving; `abort_unchanged`                                           |
| Quiesce                 | J `quiesce_intent`, step                                                              | Step                               | J `quiescent`                                                                     | Before: serving partly stopped. After: maintenance up                          | Cleanup finishes maintenance; `restore_previous`                                    |
| Maintenance proof       | Challenge in `/run`                                                                   | Laptop check                       | J proof hash, phase                                                               | Maintenance up                                                                 | `restore_previous`                                                                  |
| Check host files        | J step                                                                                | Converge in check mode             | J `host_applied`, when nothing would change                                       | Nothing written                                                                | `restore_previous`                                                                  |
| Apply host files        | J `host_write_intent`, step; only when the check predicts a change                    | Converge                           | J `host_applied`                                                                  | Files possibly changed                                                         | `settle_repaired`                                                                   |
| Render                  | J `render_intent`, step                                                               | Step                               | J `rendered`                                                                      | Units old, mixed or new                                                        | `settle_repaired`                                                                   |
| Migrate                 | J `migration_intent`, `migration`, step; then F `raise` to the schema floor if higher | Step                               | J `migrated`                                                                      | Before: floor possibly raised, migration unknown. After: applied, not recorded | `settle_repaired`; nothing repeats the migration by itself                          |
| Start, switch edge      | J `startup_intent`, step; permit                                                      | Steps                              | J `started`                                                                       | Target possibly serving                                                        | Cleanup returns to maintenance; `settle_repaired`                                   |
| Smoke                   | J step for timers, ban add, ban remove                                                | Step, receipt                      | J proof hash; then `ready_to_commit`                                              | Test ban possibly left; it expires in three minutes                            | Cleanup removes it by ID or waits for expiry; `settle_repaired`                     |
| Activate                | J `activation_intent`, step; only here                                                | `fence.sh raise`                   | F raised floor; then commit                                                       | Floor possibly raised; serving untouched                                       | `restore_previous`, which keeps the floor                                           |
| Commit                  | J `ready_to_commit`                                                                   | None                               | F completion, installed snapshot and revision in one rename; then J `committed`   | Before F: not deployed. After F: deployed, whatever cleanup does next          | Before F: as for the last intent. After F: J is repaired                            |
| Clean up                | J cleanup `running`; without completion also phase `failed`                           | Per the [table][cleanup]           | J `done`, or `unknown`; `maintenance_failed`                                      | Cleanup partly done                                                            | Reconciliation runs the same cleanup again                                          |
| Release ownership       | None                                                                                  | Prove executor gone; prune         | F clears owner and operation fields; then J `complete`                            | Before F: still owned. After F: journal says `committed`                       | Reconcile again; J is repaired from the completion                                  |
| Recover                 | `recovery-<attempt>.json`; J `recovering`, `recovery`; then F `operation_tag`         | Start the unit                     | Claim executor with attempt plus one                                              | Recovery recorded, nothing running                                             | Repeat `recover`                                                                    |
| Recovery migration      | J `migration` with this attempt, step; then F `raise` if needed                       | Step                               | J step cleared                                                                    | Dispatched, result unknown                                                     | A new `recover`; the same attempt never dispatches twice                            |
| Begin configuration     | None                                                                                  | None                               | F `config_change`, revision                                                       | Before F: nothing. After F: barrier up                                         | Edit, then finish                                                                   |
| Finish configuration    | Baseline `n+1`                                                                        | Validate; applied check            | F both revisions as measured, bundle identity, revision, barrier cleared          | Barrier stays; the unselected baseline is replaced on retry                    | Fix the input and repeat with the same change ID                                    |
| Pause, resume           | Resume enables the timer first                                                        | None                               | F `paused`, revision, on resume also `policy_hash`; pause then disables the timer | An enabled timer with `paused` true exits before any request                   | Repeat                                                                              |
| Replace control program | Timer disabled                                                                        | New version directory, units, link | F `paused`, through the new `hold`                                                | Old or new program, complete either way; nothing polls                         | Repeat                                                                              |

[cleanup]: execution.md#completion-and-cleanup

`run` claims a journal in two cases only: it has no executor yet, or its phase
is `recovering` and the prior cleanup is `done` or `unknown`. A claim sets
cleanup to `pending`, so a second start of the same journal refuses. It also
empties `proofs`: receipts are erased with their session, and recovery needs its
own fresh set of at most six.

## Startup guard

`fence.sh check` keeps its current rules. When they accept and there is a
delivery owner, or `delivery` is present and not an object, it continues **in
shell**:

| Name passed to `check`                                                                                                | Result                                                       |
| --------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| `aboutme-maintenance`, `postgresql@18-main`, `crowdsec.service`, `crowdsec-firewall-bouncer.service`                  | Accept                                                       |
| `aboutme-crowdsec-retention-startup.service`, `aboutme-crowdsec-retention.service`, `aboutme-crowdsec-vacuum.service` | Accept                                                       |
| `deploy-host-step`, `deploy-host-render`                                                                              | Accept; `checkpoint` has proved the owner and no unit starts |
| Every other name                                                                                                      | Call `permit`; refuse if the program is missing or fails     |

Without a delivery owner nothing calls the program. Host operations therefore
keep today's rules, including `reload-live` and a repair that binds a newer
image.

The shell part matters because of the retention units. If their check failed,
`aboutme-crowdsec-retention-failure.service` would run
`crowdsec-retention-fail.sh`. That script writes a failure marker and stops
serving Caddy, maintenance, the bouncer and CrowdSec, and `aboutme_start_edge`
refuses both edges while the marker exists. A missing program would then leave
no 503 page. With the shell rule, only the application units refuse.

`permit` accepts a unit in two cases, and always refuses `aboutme-db-setup`:

1. its image digest equals the installed snapshot, and either the owner's
   completion exists or its readable journal has no quiesce intent;
2. `permit.json` lists the unit and digest for the owner's binding, the current
   boot and the live invocation of `aboutme-deploy.service`.

Case 1 keeps the site up through a reboot during a backup.

## Every held state has an exit

| State                                                   | Exit                                                                                         |
| ------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| No intent set                                           | `abort_unchanged`                                                                            |
| Only quiesce or activation intent                       | `restore_previous`                                                                           |
| Host-write, render, migration or startup intent         | `settle_repaired`                                                                            |
| The same, during a GitHub outage                        | `settle_repaired` proposing `journal.previous`, which needs no network evidence              |
| Preconditions of the first two rows no longer hold      | `settle_repaired`                                                                            |
| Committed, cleanup not done                             | Fix the reported cause, then start the reconciliation unit                                   |
| Not committed, cleanup `unknown`                        | `settle_repaired`, which proves the consumers stopped itself                                 |
| Target or proposed release is defective                 | `settle_repaired` with a newer release and a new evidence hash                               |
| Installed host script is defective                      | `settle_repaired`, recovery `config_begin`, `install.sh`, `config_finish`                    |
| Control program defective, missing or hung              | Stop the deploy unit if it runs; `control.sh install`; recover                               |
| Program cannot run cleanup, site not in maintenance     | `deploy-host.sh <token> <tag> fail-closed`, which needs only shell; then replace the program |
| Journal or `delivery` missing, unreadable or mismatched | `enroll --replace`                                                                           |
| [Contradictory](#contradictory-states)                  | `enroll --replace`                                                                           |
| A key rotation bound a newer image                      | The rotation finishes as today; admission then says `drift`; `enroll --replace` when idle    |

`settle_repaired` with `journal.previous` and without a migration needs only the
host: the previous images are present and the
[acceptance check](recovery.md#acceptance-check) passes. It renders with
`restore-previous`, which skips flag checks for settings newer than that
release.

### Contradictory states

Correct writes in the order above never leave these states. A lost rename after
a reported sync, a restored file or a hand edit can. No rule can tell which half
is true, so each has one exit: `enroll --replace <epoch>`, which measures the
host again.

| State                                                                          | Answer of admission, `resume_polling`, `config_begin` and `unenroll` |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------------- |
| Journal `committed` or `complete`, but no completion for the owner             | `owned`; the recovery verb answers `unsafe_state`                    |
| Completion beside a journal that is not ready to commit, committed or complete | The same                                                             |
| Open configuration change beside the owner's completion                        | `unsafe_state`                                                       |
| Ordinary change beside an owner, or a repair change of another or no owner     | `unsafe_state`                                                       |
| Open change whose previous revision is not the enrolled one                    | `unsafe_state`                                                       |

`status` still answers, with no allowed action, so the operator can read the
epoch. `pause` and `hold` still work. The replacement needs the same proofs as
for a lost journal, and here it does not require idle state: an open change
without an owner would otherwise have no way out.

## Host operations beside a deployment

Both kinds of work need the same `operation_id` in the fence, so the second
`fence.sh lock`, `lock-for` or admission refuses.

| Unresolved                    | Refused until it settles                                                                                 | Still allowed                                    |
| ----------------------------- | -------------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| Account deletion, notice run  | Admission, `config_begin`, installer, key rotation                                                       | Pause, status; polling defers                    |
| Key rotation or its marker    | Same, plus every start the marker blocks                                                                 | Pause, status, the rotation's own recovery       |
| Delivery owner                | Every host operation, ordinary `config_begin`, secret changes, installer, `fence.sh release` and `clear` | Pause, status, `recover`, control install        |
| Ordinary configuration change | Admission, resume, every host operation, `clear`                                                         | The installer and secret helper; `config_finish` |

After enrollment `fence.sh lock` refuses only `deploy`, `rollback` and
`activate`, the kinds of the old laptop coordinator. It does so whenever
`delivery` is present, even when Go cannot decode it. `cutover` stays admitted,
because `crowdsec-privacy-notice.sh` uses it for the first reconciliation. That
script's other runs take a new kind, `notice_run`, instead of `deploy`, before
and after enrollment. Notice activation raises the floor as today, through
`fence.sh raise` with its own token.

The shell reads `delivery` in three states. It is **held** when it is not an
object, has an owner, or lacks the `owner` key; **changing** when
`config_change` is set or its key is missing; and **free** otherwise. Held and
changing refuse every kind, `lock-for` and `clear`; held also refuses `release`.
A `delivery` that is not an object refuses `cutover` too, because the start
guard treats it as owned and the site could not start again. The way out of an
unreadable one is `enroll --replace`, which keeps a host operation's fields. The
start guard treats a missing `owner` key as an owner.

Key rotation code does not change and never writes `delivery`. It replaces flags
and secrets under its own fence, so the enrolled baseline no longer matches and
admission refuses. The operator then runs `config_begin` and `config_finish`.
The [applied check](implementation-interfaces.md#applied-configuration-check)
passes because the rotation restarted the units, so there is no second
maintenance window. Account deletion changes no input and needs nothing.

## Shell differences without enrollment

These changes act even while `delivery` is absent:

1. `app-down` also stops web. The laptop path already restarts it in `app-up`,
   so web is down for the same maintenance window as Go.
2. `ban-test` prints and takes a decision ID, and `deploy.sh` passes it.
3. `checkpoint` reports `deploy-host-step` instead of `aboutme-server` when an
   existing rule refuses it.
4. Notice runs hold the kind `notice_run`.
5. New read-only steps and commands exist: `render-check`, `backup-label`,
   `quiescence`, `fence.sh floor` and `fence.sh input-check`.
6. `install.sh` installs `managed.json`, `git` and `python3-venv`.
7. Every `fence.sh` command that writes, or that reports ownership or an earlier
   result, first syncs `/var/lib/aboutme` and refuses when that fails. `check`
   and `check-current` log the failure and judge what they read, so a sync error
   stops no unit, with or without `delivery`.
8. `fence.sh` refuses a `fence.lock` that is a symlink.
9. After a wait, `fence.sh` checks that it holds the current `fence.lock` and
   the current bundle lock, and takes a replaced file again within the same 30
   seconds.
10. The [database-change marker](../deployment.md#database-change-marker) blocks
    the app and its jobs from `render` until the migration passed. Only
    `fence.sh` writes it, outside `fence.json`.

All other changes read `delivery` and do nothing without it: the lock refusals,
the guard call, the barrier in `install.sh` and `secrets-host.sh`, the extra
fields in `raise`, and the handover in `deploy.sh`.
