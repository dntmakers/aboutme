# Production pull deployment implementation

Status: Decided (2026-12-25) under the accepted [design](README.md). The durable
state release is built under `deploy/vn/pull/`: types, transitions, store,
admission, and the commands marked with that release below. Every admission
refuses until a later release supplies the host, the verifier and attendance.
The [Ansible](#ansible) files and `internal/converge` also exist, with no
command that runs them yet. Nothing is installed on production. This page says
how the host side is built; the other pages own the contract.
[Host state](implementation-state.md) holds files, locks, units, crash results
and recovery exits. [Host interfaces](implementation-interfaces.md) holds the
shared JSON shapes and shell steps, and [Go interfaces](implementation-go.md)
the signatures. Release names below are those of the
[release order](README.md#release-order-and-owner-decisions).

## Decisions

| Topic           | Decision                                                                                                                         | Reason                                                                                                                                                        | Rejected                                                                                                                   |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| Language        | One Go program, `aboutme-deploy`, decides and records. Existing Bash steps keep the host effects.                                | A test can fail every write. The existing verifier is Go. Reviews of the Bash and jq state machine kept finding wrong save orders and shell scoping mistakes. | All Bash, for that history. All Go, because it would fork the tested render, migrate and start steps from the laptop path. |
| Shared steps    | Both paths call `deploy-host.sh <operation> <tag> <step> [args]`.                                                                | It is already the laptop's interface, with a closed argument list.                                                                                            | A second implementation in Ansible or Go.                                                                                  |
| JSON            | `encoding/json/v2` and `jsontext` from Go 1.27. Decode, check ranges, encode again, canonicalize, and require the same bytes.    | One comparison refuses missing, extra, duplicate, reordered and noncanonical fields.                                                                          | A schema library plus a separate canonicalizer.                                                                            |
| Ownership       | One fence field names the owner of a host operation or a deployment. A deployment stores a value derived from its binding there. | Every existing lock check refuses a deployment without a change, and two owners cannot exist.                                                                 | A second lock file, which adds an order between two locks to every crash case.                                             |
| Floors          | Every raise goes through `fence.sh raise`.                                                                                       | [Release floors](../release-floors.md) keep one path that never passes the tracked floor.                                                                     | A second writer of the floor in Go.                                                                                        |
| Start guard     | Go decides only for application units while a deployment owns the fence. Shell accepts maintenance and CrowdSec units itself.    | A broken program must not take down the maintenance page.                                                                                                     | The whole rule in Go.                                                                                                      |
| Enrollment      | The laptop builds a candidate; the host checks each field it can measure; the operator confirms the hash.                        | The host's records lack commits and release IDs.                                                                                                              | Fetching the missing facts from GitHub as root during enrollment.                                                          |
| Host files      | The first version deploys images only. Installed scripts and units must already equal the requested commit.                      | It is the check `deploy.sh` makes today, applied to more files.                                                                                               | Ansible installing scripts from the first release.                                                                         |
| Program install | The laptop builds the control package from signed `main` and installs it over SSH.                                               | It is the trust path of `install.sh` today.                                                                                                                   | A signed release asset, which makes a build workflow a source of control code.                                             |
| Production      | No control package, unit or toolchain reaches production before enrollment.                                                      | Files that are absent cannot poll.                                                                                                                            | Installed units guarded by a flag.                                                                                         |
| Recovery exit   | `settle_repaired` accepts every operation whose journal is readable. `enroll --replace` handles the rest.                        | No state can hold the fence without a command that ends it.                                                                                                   | A generic clear.                                                                                                           |
| Bundle source   | Read Sigstore bundles from GHCR first, in the host program and in the observer. The release workflow already pushes them there.  | It saves up to 17 GitHub REST requests of the 40 allowed each hour, and the observer shares the same anonymous limit.                                         | The GitHub attestation API first, as the observer does today.                                                              |
| Laptop deploy   | `deploy.sh` keeps its command line and its old flow. On an enrolled host it submits a request to the host program instead.       | A host without `delivery`, such as a rebuilt one, still needs a deployment path.                                                                              | Deleting the old flow after the first pull. Using both on one host, which makes the enrolled snapshot wrong.               |
| SSH sessions    | A session is bound to its random ID.                                                                                             | Root can forge any stronger binding.                                                                                                                          | `ExposeAuthInfo`, which adds an `sshd` change and proves nothing against root.                                             |

## Program layout

The root module gains `deploy/vn/pull/`. Non-test files stay within 700 lines,
and commands only parse and wire.

| Path under `deploy/vn/pull/` | Holds                                                                                            | Release        |
| ---------------------------- | ------------------------------------------------------------------------------------------------ | -------------- |
| `control/`                   | Embedded `policy.json`, `allowed_signers` and `versions.json`                                    | Durable state  |
| `internal/protocol/`         | Closed types, strict decoding, canonical bytes, hashes, tags, times                              | Durable state  |
| `internal/delivery/`         | Pure transitions over `DeliveryState` and `Journal`; no files, clock or processes                | Durable state  |
| `internal/state/`            | File access behind one small interface, locks, fence and journal writes, configuration baselines | Durable state  |
| `internal/host/`             | Step runner, systemd and Podman facts, installed snapshot, managed files, start permits          | Execution      |
| `internal/admission/`        | Admission, enrollment, configuration and polling commands, and the interfaces they need          | Durable state  |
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
accepts the observer image repository. The
[evidence interface](implementation-go.md) hides it from the coordinator.

### Commands

`aboutme-deploy` requires root and prints one canonical JSON line.

| Command                                       | Use                                                                                                           | Release        |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------- | -------------- |
| `version`                                     | Print control version and policy hash                                                                         | Durable state  |
| `enroll --confirm <hash> [--replace <epoch>]` | Check a [candidate](implementation-interfaces.md#enrollment) from stdin and write a paused enrollment         | Durable state  |
| `unenroll <epoch>`                            | Remove an idle, paused enrollment and return to the old laptop flow                                           | Durable state  |
| `hold`                                        | Set `paused` if enrolled; used by the control installer                                                       | Durable state  |
| `refresh-status`                              | Rewrite public status; `fence.sh raise` calls it                                                              | Durable state  |
| `admin`                                       | Read one `AdminCommand` from stdin: status, pause, resume and configuration verbs                             | Durable state  |
| `admin`                                       | Attendance, submit, proof and recovery verbs                                                                  | Execution      |
| `run`, `cleanup`, `reconcile`                 | `ExecStart=`, `ExecStopPost=` and the reconciliation unit; no arguments                                       | Execution      |
| `permit <release-number> <unit>`              | [Startup guard](implementation-state.md#startup-guard) called by `fence.sh check`; exit 0 permits             | Execution      |
| `converge`                                    | Run the admitted `ansible-pull`; no arguments. It adds `--check` unless the journal has the host-write intent | Pinned Ansible |
| `discover`                                    | One polling pass; no arguments                                                                                | Polling        |

`enroll`, `unenroll`, `hold`, `refresh-status` and `permit` are separate root
commands, never `AdminCommand` verbs.
[Commands and locks](implementation-state.md#commands-and-locks) lists their
preconditions.
[Administrative replies](implementation-interfaces.md#administrative-replies)
defines output and exit codes. Until the host verifier exists, admission is
wired to an evidence source that refuses every request. The durable state
release tests enrollment and configuration verbs against a simulated host;
measuring the real one arrives with the execution release.

`aboutme-deploy-check` never changes the host except through an `AdminCommand`:

| Command                                            | Use                                                                                                    | Release       |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------------ | ------------- |
| `attend --request <file> --egress <ipv4>`          | Hold an HTTPS connection for the address probe, create the session, answer challenges, show each check | Execution     |
| `admin <verb> [args]`                              | Send one administrative command                                                                        | Execution     |
| `submit --mode <mode> --tag <tag>`                 | Build an SSH request from verified evidence, submit it, then attend                                    | Host verifier |
| `candidate`                                        | Build and print an enrollment candidate and its hash                                                   | Host verifier |
| `inspect --tag <tag> --run <run-id> --attempt 1`   | [Independent inspection](README.md#approval-and-independent-inspection)                                | Host verifier |
| `request --mode <mode> --tag <tag> --run <run-id>` | Build canonical bytes in `Prepare request`; the host trusts none of it                                 | Polling       |

The [shell contract](implementation-interfaces.md#shell-contract) lists the
`deploy-host.sh` steps. Before the execution release, `main` must have:
`flags_preflight`, called by `secrets-check` before downtime; a
`restore-previous` that skips flag checks for settings newer than the restored
release; and the host key rotation operations with `fence.sh rebind-for`.

## Control package

The package is one immutable directory, `/opt/aboutme/deploy/<version>/`, root
0755, holding `aboutme-deploy`, `ansible.cfg`, `policy.json`, `allowed_signers`
and `SHA256SUMS`. [Protocol](protocol.md#closed-schemas) defines the policy,
bundle and toolchain hashes.

**Source check.** The runbook owns the signer file on the laptop: its path
outside every checkout, and how the owner creates it from the signing key by
hand. `ABOUTME_SIGNERS_FILE` names it. The operator first verifies the fetched
commit with `git verify-commit origin/main` against that file, and only then
fast-forwards the checkout, because a script inside a checkout cannot vouch for
itself.

**First install.** `deploy/vn/scripts/control.sh install` then:

1. runs `git -c gpg.ssh.allowedSignersFile=<file> verify-commit HEAD`, and
   refuses if the variable is unset, the file is inside the checkout, or the
   embedded `control/allowed_signers` differs from it by one byte;
2. requires a clean, current `main` through `release-eligibility.sh`;
3. builds with the pinned Go, `CGO_ENABLED=0`, `GOWORK=off`, `GOAMD64=v1`,
   `-mod=readonly`, `-trimpath` and `-buildvcs=false`, without build tags or
   other linker flags, so that the bytes come only from what the source hash
   covers, and downloads the hashed Ansible wheels;
4. sends one archive over pinned SSH and prints its hashes; and
5. runs `install-control.sh`. It checks `SHA256SUMS`, writes the version
   directory under a temporary sibling name, syncs it and renames it, so a
   version directory is always complete. It builds the toolchain in place,
   because a virtual environment holds absolute paths, and marks it `.complete`
   last. Then it renders the unit files that name the new path, and last
   replaces the link `/opt/aboutme/deploy/current`.

The host trusts these bytes because the operator's SSH key already has root. The
program cannot verify itself; its later checks protect against GitHub, the
network and approval mistakes, not against that key.

**Updates** use the same command. `install-control.sh` never depends on the
program it replaces. It takes the bundle lock, disables `aboutme-pull.timer`
itself, waits for a running pull pass to end, and refuses while a deploy or
converge unit runs. Then it accepts an enrolled host in any state, paused or
not, with or without a retained owner. After the link changes it runs the new
program's `hold`. If that fails, the timer stays disabled, so nothing polls.

It also refuses a version directory that exists with different bytes. Changed
source therefore needs a new version, and CI enforces it:
`control/versions.json` lists `{version, source_hash}` entries. The hash covers
only what the two commands are built from, so unrelated dependency or observer
changes do not force a new installation:

- from `go list -deps -json` for both commands with `GOOS=linux`, `GOARCH=amd64`
  and `CGO_ENABLED=0`: path and SHA-256 of each Go, assembly and embedded file
  of this module, and path, version and `Sum` of each other module that provides
  a package; and
- path and SHA-256 of `ansible.cfg`, `install-control.sh` and `units/`.
  `install-control.sh` stays at `deploy/vn/pull/` and sources no other file,
  because the hash would not cover it.

A command or shipped file that does not exist yet is left out, so adding it
changes the hash. The list may stay empty until `install-control.sh` exists;
from then on the first entry is required, because the installer is the first
reader of a version.

The hash also covers the module's `go` line, each command's default debug
settings and its `default.pgo`. A patch bump of the `go` line therefore needs a
new control version, because that line changes the built program's defaults.
`versions.json` itself and the toolchain that runs the build are left out, so a
rebuild with another toolchain has different bytes and the installer's refusal
asks for a new version then. A Go test requires the last entry to match.

`scripts/check-control-version.sh` compares the list with a base commit in a
full clone. The list must extend the one in the newest release tag that holds
it, then every list on the base's first-parent history since that tag that
extends the one before it. An entry is never changed or removed, released or
not: a wrong entry is repaired by appending. Only the newest entry is compared
with the source. The contract job uses the pull request base or the merge base,
and on a push also compares with the history before the pushed head. Landing
passes `--landing`, which refuses a head whose first-parent history lacks
`origin/main`.

A new version reads every unfinished journal of schema 1. Old versions stay
until no journal is open. A new policy settles when `resume_polling` writes its
hash and increments the state revision, as the
[evidence contract](evidence.md#trust-release-modes-and-historical-evidence)
requires. It needs no deployment.

**Checker.** `control.sh checker` makes the same source checks and builds
`aboutme-deploy-check` into `~/.local/bin`. It downloads no built program, and
nothing from a workflow run, release asset or preparation job is executed.

## Ansible

**Owns in the first version:** five static files from `deploy/vn/host/etc/`: the
sysctl, tmpfiles, journald, zram and unattended-upgrades settings. The installer
still writes them, so convergence must change nothing. Ansible does not own
units, scripts, packages, PostgreSQL, CrowdSec, Quadlet files, secrets, flags,
controls or service state, and the playbook has no handler. A later release
moves one responsibility and gives it a handler if it needs one.

**Managed files.**
[`managed.json`](implementation-interfaces.md#measured-hashes) lists every file
that `install.sh` copies unchanged and marks the five that Ansible converges.
`managed-manifest-test.sh` compares it with what `install.sh` copies. The
execution release adds the line that installs the list itself.

**Toolchain.** `deploy/vn/ansible/requirements.lock` pins `ansible-core` and all
dependencies by version and hash. Start with 2.21.7: Ansible 2.22 needs Python
3.13, and Ubuntu 24.04 ships 3.12. Ansible 2.21 is supported until
November 2027. The laptop downloads the wheels; the host installs them without
network through `pip install --no-index --require-hashes --only-binary :all:`
into `/opt/aboutme/ansible/<lock-hash>/` and writes `.complete` last. A
directory without it is rebuilt. `<lock-hash>` is the 64 hex digits without the
`sha256:` prefix, because a colon would split `PATH`. `install.sh` adds the
Ubuntu packages `git` and `python3-venv`. `requirements-lint.lock` pins
`ansible-lint` for CI only.

**Exact commit, no network.** Discovery or submission fetches into the bare
`source.git` with system and global Git configuration off, hooks and credential
helpers empty, only `https` allowed, and no submodules. Go verifies the
signature against the enrolled signers and refuses a commit with `.gitmodules`.
`converge` then removes the old checkout and runs exactly this, with `--check`
added in check mode:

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
- `ansible-pull` builds one command string and puts the commit, host name and
  fully qualified name in it. `converge` therefore requires the commit to be 40
  lowercase hex digits, and both names to contain only letters, digits, dots and
  hyphens, starting with a letter or digit.

**Check, then apply.** The first run uses check mode, so it cannot write. Zero
predicted changes completes the step, and no host-write intent is set. A
predicted change is drift in the first version and fails the operation, which
`restore_previous` can still end. A later version that owns a file sets the
intent and runs again without `--check`. `--check` applies to the playbook only;
the checkout still happens.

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
| Poller in an hour with one admission                                                  |       25 |
| Observer, hard limit per hour                                                         |       12 |
| Both, of the 60 anonymous requests                                                    |       37 |
| Poller with attestations from the GitHub API instead of GHCR                          | up to 42 |

The last row exceeds the poller cap of 40. Decided for the host verifier
release: the observer reads GHCR first, asks the API only when both registry
namespaces answer without a bundle, and stops at 12 API requests in a rolling
hour. It waits ten minutes before it retries a digest that stayed unchecked;
today it retries every 60 seconds. Its counter is in memory, so a restart starts
a new hour and the worst case is 24. That release also updates the
[observer's verification page](../deployment-transparency/verification.md).

## Tests

| Release        | Plain Go tests, any platform                                                                                                                                                                                                                                                  | Hosted Linux as root                                                                                                                                                                                                                                                                               | Disposable Ubuntu 24.04 guest                                                                                   |
| -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| Durable state  | Decoder refusals and the vectors below. For every transition, fail and also cut power at each write, sync, rename and directory sync, reload, and assert one legal state. Enumerate all intent, cleanup, completion and barrier combinations and assert an accepted exit      | `fence.sh` and Go writing one file under one lock; `raise` updating both copies of the floor; notice runs, `cutover` and a host operation with `delivery` present; symlink, owner and mode refusal                                                                                                 | None                                                                                                            |
| Execution      | Coordinator, cleanup and recovery against a fake host that can fail or hang at each step; permits; address probe; challenge timing with a fake clock                                                                                                                          | Real systemd with stub steps: success keeps serving, kill and timeout reach cleanup, admission refuses during cleanup. With the program missing and an owner set, retention, CrowdSec and maintenance still start and application units refuse. The installer replaces a program that always fails | Power cut and reboot at each phase; serving stays down after quiesce, returns before it; reconciliation at boot |
| Pinned Ansible | Arguments, host name refusal, recap parsing, checkout and bundle refusal                                                                                                                                                                                                      | Lint, syntax, offline toolchain install; two unchanged checks; one altered file must fail and stay altered                                                                                                                                                                                         | Peak memory and no restarts with release images                                                                 |
| Host verifier  | Recorded and altered GitHub and registry responses for each refusal in [evidence](evidence.md), including a missing, future and old `Date`; recorded Sigstore bundles; a signed fixture repository with wrong, missing and unenrolled signatures; the observer's hourly limit | Git with hostile configuration and hooks                                                                                                                                                                                                                                                           | None                                                                                                            |
| Polling        | Whole cycle against a local HTTPS server: cache wait, lost observation, second page, second review, rerun, exhausted budget                                                                                                                                                   | Workflow contract tests; timer starts one pass                                                                                                                                                                                                                                                     | Full cycle from fixture approval to committed deployment, with real budget count                                |

Decoder vectors, each refused in a request: `1e3`, `1.0`, `-0`,
`9007199254740992`, `9007199254740993`, a lone surrogate such as `"\ud800"`, a
duplicate name, a missing and an extra field, and reordered members. Byte
equality alone accepts `9007199254740992`, and canonicalization turns the next
integer into it, so each integer type checks its own range. Fence vectors add
the same `delivery` value as jq formats it, which must decode.

The simulated file system keeps unsynced writes and renames separate, so a power
cut can drop them. The hosted runner is itself a fresh Ubuntu machine with
systemd, but it cannot reboot, and GitHub does not support nested
virtualization. Run the guest with KVM on the owner's Ubuntu host, once for each
release that names it and again before enrollment.

The existing suites keep covering the shared steps: `deploy-safety-test.sh`,
`deploy-failure-test.sh`, `host-deploy-regression-test.sh`,
`workload-lock-test.sh`, `cutover-fence-test.sh`, `provenance-test.sh`,
`secrets-regression-test.sh`, `install-admission-test.sh` and the
`host-operations-*` tests. Each shell change adds its cases there. Without
`delivery`, the only differences are those
[listed](implementation-state.md#shell-differences-without-enrollment).

## Disabled state

| After release  | New on the production host                                                      | Why it is inert                                                                                                                    |
| -------------- | ------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| Durable state  | `fence.sh` refusals and `raise` fields; `fence.sh floor`; the kind `notice_run` | The first two need `delivery`, which only enrollment writes; the others change no deployment                                       |
| Execution      | Guard call, writer barriers, `managed.json`, and the shared step changes        | The first two need `delivery`; the rest are the listed [differences](implementation-state.md#shell-differences-without-enrollment) |
| Pinned Ansible | Packages `git` and `python3-venv`                                               | No program, playbook run or unit uses them                                                                                         |
| Host verifier  | The observer reads GHCR first; the `deploy.sh` handover                         | The observer has no deployment authority; the handover needs `delivery`                                                            |
| Polling        | Nothing; GitHub gains the approval workflow                                     | A run publishes a request that no host reads                                                                                       |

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
- the installed policy names the floor `F` and the environment, workflow and
  maintainer IDs; and
- the installed release is at or above `F`.

The runbook adds what a program cannot check: the full-cycle and refusal
evidence, console access, and one successful SSH-submitted deployment through
the host program. `pause` turns polling off again; `unenroll` also returns the
laptop to the old flow.

## Open owner decisions

Only the two already recorded in the
[overview](README.md#release-order-and-owner-decisions) remain: the VPN ingress
rules and the actual release `F`. Neither blocks the disabled releases.

Unverified until the named release proves it: Ansible peak memory, the full
request count, how often GitHub refreshes `Date` on every endpoint used, and all
behavior in the guest tests.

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
  [`NeedDaemonReload` and timestamps](https://github.com/systemd/systemd/blob/v255/man/org.freedesktop.systemd1.xml),
  [its comparison](https://github.com/systemd/systemd/blob/v255/src/core/unit.c),
  [stop-post timeout](https://github.com/systemd/systemd/blob/v255/src/core/service.c)
- GitHub:
  [anonymous limit](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api),
  [conditional requests](https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api),
  [environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments),
  [nested virtualization](https://docs.github.com/en/actions/concepts/runners/github-hosted-runners)
- [Git SSH signers](https://git-scm.com/docs/git-config#Documentation/git-config.txt-gpgsshallowedSignersFile),
  [HTTP age calculation](https://www.rfc-editor.org/rfc/rfc9111#section-4.2.3),
  [Podman inspection source](https://github.com/containers/podman/blob/v4.9.3/libpod/container_inspect.go),
  [Quadlet `SourcePath`](https://github.com/containers/podman/blob/v4.9.3/pkg/systemd/quadlet/quadlet.go),
  [goose transactions](https://github.com/pressly/goose/blob/v3.30.2/provider_run.go),
  [`cscli decisions list`](https://docs.crowdsec.net/docs/cscli/cscli_decisions_list),
  [`cscli decisions delete`](https://docs.crowdsec.net/docs/cscli/cscli_decisions_delete)
