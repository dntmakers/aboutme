# Production pull deployment implementation

Status: Decided (2026-12-25) under the accepted [design](README.md). Nothing
here is built. This page says how the host side is built; the other pages own
the contract. [Host state](implementation-state.md) holds files, locks, units,
crash results and recovery exits. Release names below are those of the
[release order](README.md#release-order-and-owner-decisions).

## Decisions

| Topic           | Decision                                                                                                                                                                             | Reason                                                                                                                                                        | Rejected                                                                                                                   |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| Language        | One Go program, `aboutme-deploy`, decides and records. Existing Bash steps keep the host effects.                                                                                    | A test can fail every write. The existing verifier is Go. Reviews of the Bash and jq state machine kept finding wrong save orders and shell scoping mistakes. | All Bash, for that history. All Go, because it would fork the tested render, migrate and start steps from the laptop path. |
| Shared steps    | Both paths call `deploy-host.sh <operation> <tag> <step> [args]`.                                                                                                                    | It is already the laptop's interface, with a closed argument list.                                                                                            | A second implementation in Ansible or Go.                                                                                  |
| JSON            | `encoding/json/v2` and `jsontext` from Go 1.27. Decode, encode again, canonicalize, and require the same bytes.                                                                      | One comparison refuses missing, extra, duplicate, reordered and noncanonical fields.                                                                          | A schema library plus a separate canonicalizer.                                                                            |
| Ownership       | One fence field names the owner of a host operation or a deployment. A deployment stores a value derived from its binding there.                                                     | Every existing lock check refuses a deployment without a change, and two owners cannot exist.                                                                 | A second lock file, which adds an order between two locks to every crash case.                                             |
| Host files      | The first version deploys images only. Installed scripts and units must already equal the requested commit.                                                                          | It is the check `deploy.sh` makes today, applied to more files.                                                                                               | Ansible installing scripts from the first release.                                                                         |
| Program install | The laptop builds the control package from signed `main` and installs it over SSH.                                                                                                   | It is the trust path of `install.sh` today.                                                                                                                   | A signed release asset, which makes a build workflow a source of control code.                                             |
| Production      | No control package, unit or toolchain reaches production before enrollment.                                                                                                          | Files that are absent cannot poll.                                                                                                                            | Installed units guarded by a flag.                                                                                         |
| Recovery exit   | `settle_repaired` accepts every operation whose journal is readable. `enroll --replace` handles the rest.                                                                            | No state can hold the fence without a command that ends it.                                                                                                   | A generic clear.                                                                                                           |
| Bundle source   | Read Sigstore bundles from GHCR first. The release workflow already pushes them there.                                                                                               | It saves up to 17 GitHub REST requests of the 40 allowed each hour.                                                                                           | The GitHub attestation API first, as the observer does.                                                                    |
| Laptop deploy   | `deploy.sh` keeps its command line. Before enrollment it works as today; after enrollment it submits a request to the host program. Delete the old coordinator after the first pull. | The laptop path stays usable and there is never a second writer of installed state.                                                                           | Keeping both coordinators, which makes the enrolled snapshot wrong after every laptop deployment.                          |

## Program layout

The root module gains `deploy/vn/pull/`. Non-test files stay within 700 lines,
and commands only parse and wire.

| Path under `deploy/vn/pull/` | Holds                                                                                            | Release        |
| ---------------------------- | ------------------------------------------------------------------------------------------------ | -------------- |
| `control/`                   | Embedded `control-version`, `policy.json` and `allowed_signers`                                  | Durable state  |
| `internal/protocol/`         | Closed types, strict decoding, canonical bytes, hashes, tags, times                              | Durable state  |
| `internal/delivery/`         | Pure transitions over `DeliveryState` and `Journal`; no files, clock or processes                | Durable state  |
| `internal/state/`            | File access behind one small interface, locks, fence and journal writes, configuration baselines | Durable state  |
| `internal/host/`             | Step runner, systemd and Podman facts, installed snapshot, managed files, start permits          | Execution      |
| `internal/run/`              | Coordinator, cleanup, reconciliation, recovery                                                   | Execution      |
| `internal/attend/`           | Sessions, challenges, receipts, and the laptop's proof client                                    | Execution      |
| `internal/converge/`         | Checkout, `ansible-pull` arguments, unchanged-convergence proof                                  | Pinned Ansible |
| `internal/evidence/`         | Git, CI, publication, registry, image and compatibility checks; request budget                   | Host verifier  |
| `internal/approval/`         | Approval rules, first-observation record, freshness                                              | Host verifier  |
| `internal/discover/`         | One polling pass                                                                                 | Polling        |
| `cmd/aboutme-deploy/`        | Host program                                                                                     | Durable state  |
| `cmd/aboutme-deploy-check/`  | Laptop checker                                                                                   | Execution      |
| `units/`                     | Unit templates that name the versioned program path                                              | Execution      |
| `install-control.sh`         | Host installer for the control package                                                           | Execution      |

Go permits an import of an `internal` package only below that directory's
parent, so `deploy/vn/pull` cannot import `deploy/observer/internal/verify`. Add
`deploy/observer/evidence/`, a small public wrapper. It returns the certificate
tag, commit and run for provenance and SBOM alike, reads GHCR first, and also
accepts the observer image repository.

### Commands

`aboutme-deploy` requires root and prints one canonical JSON line.

| Command                          | Use                                                                               | Release        |
| -------------------------------- | --------------------------------------------------------------------------------- | -------------- |
| `version`                        | Print control version and policy hash                                             | Durable state  |
| `enroll [--replace <epoch>]`     | Measure an idle host and write a paused enrollment                                | Durable state  |
| `unenroll <epoch>`               | Remove an idle, paused enrollment and return to today's laptop path               | Durable state  |
| `admin --auth-info <path>`       | Read one `AdminCommand` from stdin: status, pause, resume and configuration verbs | Durable state  |
| `admin --auth-info <path>`       | Attendance, submit, proof and recovery verbs                                      | Execution      |
| `run`, `cleanup`, `reconcile`    | `ExecStart=`, `ExecStopPost=` and the reconciliation unit; no arguments           | Execution      |
| `permit <release-number> <unit>` | Startup guard called by `fence.sh check`; exit 0 permits                          | Execution      |
| `converge`                       | Run the admitted `ansible-pull`; no arguments                                     | Pinned Ansible |
| `discover`                       | One polling pass; no arguments                                                    | Polling        |

`enroll`, `unenroll` and `permit` are local root commands, never SSH verbs.
Until the host verifier exists, admission is wired to an evidence source that
refuses every request.

`aboutme-deploy-check` never changes the host except through an `AdminCommand`:

| Command                                            | Use                                                                     | Release       |
| -------------------------------------------------- | ----------------------------------------------------------------------- | ------------- |
| `attend --request <file> --egress <ipv4>`          | Create the session, answer challenges, show each check                  | Execution     |
| `admin <verb> [args]`                              | Send one administrative command                                         | Execution     |
| `submit --mode <mode> --tag <tag>`                 | Build an SSH request from verified evidence, submit it, then attend     | Host verifier |
| `inspect --tag <tag> --run <run-id> --attempt 1`   | [Independent inspection](README.md#approval-and-independent-inspection) | Host verifier |
| `request --mode <mode> --tag <tag> --run <run-id>` | Build canonical bytes in `Prepare request`; the host trusts none of it  | Polling       |

### Step interface

Go runs a step with an argument array, no shell, an empty environment except
`PATH` and `LANG`, closed stdin, and at most 64 KiB of stdout. Exit 0 means the
command returned, not that the effect is proved: Go measures the result before
it writes the next phase. It keeps the last 16 KiB of stderr in a root-only file
beside the journal and logs only step name and outcome.

| Pending step   | `deploy-host.sh` step                       | Proof before the next phase                                                     |
| -------------- | ------------------------------------------- | ------------------------------------------------------------------------------- |
| `prepare`      | `pull`, `secrets-check`                     | Exact image digests present; managed files and configuration baseline unchanged |
| `backup`       | `backup`, new `backup-label`                | New completed label annotated with the target tag                               |
| `quiesce`      | `timers-stop`, `maintenance-up`, `app-down` | New `quiescence` facts: maintenance active; edge, Go, web and jobs stopped      |
| `host_apply`   | none; starts `aboutme-converge.service`     | [Unchanged convergence](#ansible)                                               |
| `render`       | `render`                                    | Rendered digests and `release.json` equal the request                           |
| `migrate`      | `migration-state`, `migrate`                | Unit result success, no migrator session, expected final migration              |
| `start`        | `app-up`                                    | Running digests and local readiness                                             |
| `switch_edge`  | `maintenance-down`                          | Maintenance container absent                                                    |
| `start_timers` | `timers-start`                              | Expected timers active                                                          |
| `ban_add`      | `ban-test add`                              | External 403 receipt                                                            |
| `ban_remove`   | `ban-test del`                              | External 200 receipt                                                            |

Shared shell changes, all in the execution release:

- `app-down` also stops web, which the accepted
  [transition](execution.md#discovery-admission-and-execution) requires.
  `app-up` already restarts it, so the laptop path is unaffected.
- `quiescence` prints unit states, container names and the count of
  `aboutme_migrator` sessions as closed JSON. It only reads.
- The release check inside `checkpoint` names the unit `deploy-host-step`
  instead of `aboutme-server`. No unit starts there, and the guard would refuse
  the old digest before rendering.
- `fence.sh` changes are listed under
  [host operations](implementation-state.md#host-operations-beside-a-deployment).

## Control package

The package is one immutable directory, `/opt/aboutme/deploy/<version>/`, root
0755, holding `aboutme-deploy`, `ansible.cfg`, `policy.json`, `allowed_signers`
and `SHA256SUMS`. [Protocol](protocol.md#closed-schemas) defines the policy,
bundle and toolchain hashes.

**First install.** The operator checks `main` with
`git -c gpg.ssh.allowedSignersFile=<own file> verify-commit HEAD`. That file
lives outside the checkout and was typed in once. Then
`deploy/vn/scripts/control.sh install`:

1. requires a clean, current `main` through `release-eligibility.sh`;
2. builds with the pinned Go, `CGO_ENABLED=0`, `-trimpath` and
   `-buildvcs=false`, and downloads the hashed Ansible wheels;
3. sends one archive over pinned SSH and prints its hashes; and
4. runs `install-control.sh`, which checks `SHA256SUMS`, writes a new version
   directory, builds the toolchain, syncs both, and only then renders the unit
   files that name the new path.

The host trusts these bytes because the operator's SSH key already has root. The
program cannot verify itself; its later checks protect against GitHub, the
network and approval mistakes, not against that key.

**Updates** use the same command. `install-control.sh` refuses:

- a version directory that exists with different bytes, so changed source needs
  a new `control-version`;
- an enrolled host that is not paused; and
- a running deploy, converge or pull unit.

It does not refuse a retained owner. A broken program must be replaceable while
it owns the fence, or its operation could never end. A new version reads every
unfinished journal of schema 1. Old versions stay until no journal is open.
Polling resumes only when the enrolled policy hash equals the installed one, so
an SSH deployment of the installed tag must settle a new policy first.

**Checker.** `control.sh checker` builds `aboutme-deploy-check` from the same
verified checkout into `~/.local/bin`. It downloads no built program, and
nothing from a workflow run, release asset or preparation job is executed.

## Ansible

**Owns in the first version:** five static files from `deploy/vn/host/etc/`: the
sysctl, tmpfiles, journald, zram and unattended-upgrades settings. The installer
still writes them, so convergence must change nothing. Ansible does not own
units, scripts, packages, PostgreSQL, CrowdSec, Quadlet files, secrets, flags,
controls or service state, and the playbook has no handler. A later release
moves one responsibility and gives it a handler if it needs one.

**Managed files.** `deploy/vn/ansible/managed.json` lists every file that
`install.sh` copies unchanged: source, path, owner, group, mode, and whether
Ansible converges it. Go compares all of them with the verified commit during
`prepare`. The execution release adds the list; the Ansible release reads it.

**Toolchain.** `deploy/vn/ansible/requirements.lock` pins `ansible-core` and all
dependencies by version and hash. Start with 2.21.7: Ansible 2.22 needs Python
3.13, and Ubuntu 24.04 ships 3.12. Ansible 2.21 is supported until
November 2027. The laptop downloads the wheels; the host installs them without
network through `pip install --no-index --require-hashes --only-binary :all:`
into `/opt/aboutme/ansible/<lock-hash>/` and writes `.complete` last. A
directory without it is rebuilt. `install.sh` adds the Ubuntu packages `git` and
`python3-venv`. `requirements-lint.lock` pins `ansible-lint` for CI only.

**Exact commit, no network.** Discovery or submission fetches into the bare
`source.git` with system and global Git configuration off, hooks and credential
helpers empty, only `https` allowed, and no submodules. Go verifies the
signature against the enrolled signers and refuses a commit with `.gitmodules`.
`converge` then removes the old checkout and runs exactly:

```text
ansible-pull --full -U file:///var/lib/aboutme-deploy/source.git -C <sha>
  -d /var/lib/aboutme-deploy/checkout -i localhost, deploy/vn/ansible/site.yml
```

- `PrivateNetwork=yes` leaves only loopback; `converge` refuses if it sees
  another interface. File-system Unix sockets still work.
- `--full` is needed because the Git module cannot make a shallow clone of a
  bare commit ID. `ansible-pull` already sets the local connection.
- `ansible-pull -f` means `--force`, not forks. `ansible.cfg` sets `forks = 1`,
  turns off fact gathering, diffs, logs and extra callbacks, and points
  collections at an empty path. It comes from the control package because
  `ansible-pull` starts before the checkout exists.
- Only `<sha>` varies, and it must match 40 lowercase hex digits, because
  `ansible-pull` builds one command string.

**No-change proof.** Go requires exit 0, exactly one recap line for `localhost`
with `changed=0`, `unreachable=0` and `failed=0`, the checkout at the requested
commit with the requested bundle hash, and identical content, owner, mode, inode
and modification time for each converged file before and after. The systemd
invocation IDs of PostgreSQL, CrowdSec, journald and maintenance must also be
the same. Any difference fails the operation.

**Memory.** Convergence runs after Go (512 MiB), web (256 MiB) and serving Caddy
(128 MiB) stop, and its unit is capped at 256 MiB. Measure the peak in a 2 vCPU,
4 GiB guest with release images before enrollment. Whether 256 MiB is enough is
not yet verified.

## GitHub request budget

Arithmetic, not a measurement. Git and registry traffic does not use the REST
limit. Anonymous `304` responses count.

| Requests                                                                              |     REST |
| ------------------------------------------------------------------------------------- | -------: |
| Idle polling, one run list each pass, per hour                                        |       12 |
| Post-wait pass: run, approvals, jobs, release, two CI lists, publication run and jobs |        8 |
| Final round: run, approvals, jobs, two CI lists                                       |        5 |
| One admission in a busy hour, including idle polling                                  |       25 |
| The same with attestations from the GitHub API instead of GHCR                        | up to 42 |

The last row exceeds the poller cap of 40.

## Tests

| Release        | Plain Go tests, any platform                                                                                                                                                                                                                                            | Hosted Linux as root                                                                                                                               | Disposable Ubuntu 24.04 guest                                                                                   |
| -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| Durable state  | Decoder refusals and RFC 8785 vectors. For every transition, fail and also cut power at each write, sync, rename and directory sync, reload, and assert one legal state. Enumerate all intent, cleanup, completion and barrier combinations and assert an accepted exit | `fence.sh` and Go writing one file under one lock; symlink, owner and mode refusal                                                                 | None                                                                                                            |
| Execution      | Coordinator, cleanup and recovery against a fake host that can fail or hang at each step; permits; challenge timing with a fake clock                                                                                                                                   | Real systemd with stub steps: success keeps serving, kill and timeout reach cleanup, admission refuses during cleanup, `permit` in `ExecStartPre=` | Power cut and reboot at each phase; serving stays down after quiesce, returns before it; reconciliation at boot |
| Pinned Ansible | Arguments, recap parsing, checkout and bundle refusal                                                                                                                                                                                                                   | Lint, syntax, offline toolchain install; two unchanged runs; one altered file must fail                                                            | Peak memory and no restarts with release images                                                                 |
| Host verifier  | Recorded and altered GitHub and registry responses for each refusal in [evidence](evidence.md); recorded Sigstore bundles; a signed fixture repository with wrong, missing and unenrolled signatures                                                                    | Git with hostile configuration and hooks                                                                                                           | None                                                                                                            |
| Polling        | Whole cycle against a local HTTPS server: cache wait, lost observation, second page, second review, rerun, exhausted budget                                                                                                                                             | Workflow contract tests; timer starts one pass                                                                                                     | Full cycle from fixture approval to committed deployment, with real budget count                                |

The simulated file system keeps unsynced writes and renames separate, so a power
cut can drop them. The hosted runner is itself a fresh Ubuntu machine with
systemd, but it cannot reboot, and GitHub does not support nested
virtualization. Run the guest with KVM on the owner's Ubuntu host, once for each
release that names it and again before enrollment.

The existing suites keep covering the shared steps: `deploy-safety-test.sh`,
`deploy-failure-test.sh`, `host-deploy-regression-test.sh`,
`workload-lock-test.sh`, `cutover-fence-test.sh`, `provenance-test.sh`,
`secrets-regression-test.sh`, `install-admission-test.sh` and the
`host-operations-*` tests. Each shell change adds its cases there, including
that nothing changes while `delivery` is absent.

## Disabled state

| After release  | New on the production host                                          | Why it is inert                                    |
| -------------- | ------------------------------------------------------------------- | -------------------------------------------------- |
| Durable state  | `fence.sh` refusals                                                 | They need `delivery`, which only enrollment writes |
| Execution      | Guard call, installer and secret barriers, three read or stop hunks | Same                                               |
| Pinned Ansible | Packages `git` and `python3-venv`                                   | No program, playbook run or unit uses them         |
| Host verifier  | Nothing                                                             |                                                    |
| Polling        | Nothing; GitHub gains the approval workflow                         | A run publishes a request that no host reads       |

A reviewer checks four facts: `/opt/aboutme` does not exist;
`systemctl list-unit-files 'aboutme-pull*' 'aboutme-deploy*' 'aboutme-converge*'`
lists no deploy, pull or converge unit except the existing
`aboutme-deployment-document` pair; `fence.sh read` has no `delivery`; and
`policy.json` on `main` has a null floor.

Configure and protect the `production` environment before the approval workflow
reaches `main`. GitHub creates a missing environment without protection rules
when a workflow first names it.

**The switch** is `admin resume_polling`. It enables the timer, then clears
`paused` in one fence write. It refuses unless all of these hold:

- the host is enrolled, idle, healthy and reconciled, with equal configuration
  revisions and no configuration change;
- the installed policy names the floor `F`, the environment, workflow and
  maintainer IDs, and equals the enrolled policy hash; and
- the installed release is at or above `F`.

The runbook adds what a program cannot check: the full-cycle and refusal
evidence, console access, `sshd -T` showing `exposeauthinfo yes`, and one
successful SSH-submitted deployment through the host program. `pause` turns
polling off again; `unenroll` also returns the laptop to today's path.

`ExposeAuthInfo` is a new `sshd` drop-in that `install-control.sh` writes. It
lets the host bind a session to the authenticated key: the laptop passes
`$SSH_USER_AUTH`, and Go reads that file, which must belong to the calling
administrator. This separates two operators' sessions. It does not stop a
hostile administrator, who already has root.

## Open owner decisions

Only the two already recorded in the
[overview](README.md#release-order-and-owner-decisions) remain: the VPN ingress
rules and the actual release `F`. Neither blocks the disabled releases.

Unverified until the named release proves it: Ansible peak memory, the full
request count, the drop-in on the production `sshd`, and all behavior in the
guest tests.

## Sources

- Go: [`encoding/json/v2` in Go 1.27](https://go.dev/doc/go1.27),
  [canonicalization](https://pkg.go.dev/encoding/json/jsontext#Value.Canonicalize),
  [internal packages](https://pkg.go.dev/cmd/go#hdr-Internal_Directories)
- Ansible:
  [`ansible-pull`](https://docs.ansible.com/projects/ansible/latest/cli/ansible-pull.html),
  [its 2.21 source](https://github.com/ansible/ansible/blob/stable-2.21/lib/ansible/cli/pull.py),
  [Git module source](https://github.com/ansible/ansible/blob/stable-2.21/lib/ansible/modules/git.py),
  [support matrix](https://docs.ansible.com/projects/ansible/latest/reference_appendices/release_and_maintenance.html),
  [pip hash checking](https://pip.pypa.io/en/stable/topics/secure-installs/)
- systemd 255:
  [service](https://github.com/systemd/systemd/blob/v255/man/systemd.service.xml),
  [exec](https://github.com/systemd/systemd/blob/v255/man/systemd.exec.xml),
  [unit](https://github.com/systemd/systemd/blob/v255/man/systemd.unit.xml),
  [stop-post timeout](https://github.com/systemd/systemd/blob/v255/src/core/service.c)
- GitHub:
  [anonymous limit](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api),
  [conditional requests](https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api),
  [environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments),
  [nested virtualization](https://docs.github.com/en/actions/concepts/runners/github-hosted-runners)
- [Git SSH signers](https://git-scm.com/docs/git-config#Documentation/git-config.txt-gpgsshallowedSignersFile),
  [`ExposeAuthInfo`](https://man.openbsd.org/sshd_config#ExposeAuthInfo)
