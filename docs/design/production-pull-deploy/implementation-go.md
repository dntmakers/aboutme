# Production pull deployment Go interfaces

Part of the [implementation](implementation.md). Workers build against these
signatures in parallel. [Host interfaces](implementation-interfaces.md) and the
[protocol](protocol.md) own the JSON shapes, and `protocol` has one Go type for
each, with a `Validate() error` method that `Decode` and `Encode` call.

## Durable state release

All packages are below `deploy/vn/pull/internal/`.

```go
package protocol

func Decode[T any](raw []byte) (T, error)
func DecodeEmbedded[T any](raw []byte) (T, error)
func Encode(v any) ([]byte, error)
func HashOf(v any) (Hash, error)
func Token(b Binding) (string, error)
func (t Tag) Compare(other Tag) int
```

```go
package delivery

type Refusal struct{ Code protocol.ErrorCode }
type Evidence struct {
  Release           protocol.Release
  Images            protocol.Images
  Observer          protocol.Observer
  BundleCommit      protocol.SHA
  BundleHash        protocol.Hash
  SchemaFloor       *protocol.Tag
  MigrationManifest protocol.Hash
  Known             protocol.Versions
  Publication       *protocol.Publication
  RollbackEvidence  *protocol.Hash
  OldestRead        time.Time
}
type Offer struct {
  Policy   protocol.Policy
  Evidence *Evidence
  Tracked  protocol.Tag
  Now      time.Time
  Database Database
}
type Database struct {
  Release     protocol.Release
  Known, Live protocol.Versions
}
type FinishedConfig struct {
  ChangeID     protocol.UUID
  Recovery     *protocol.Binding
  BundleCommit *protocol.SHA
  BundleHash        protocol.Hash
  Applied      bool
}

func Enroll(c protocol.Candidate, epoch protocol.UUID, applied bool) protocol.DeliveryState
func Admit(s protocol.DeliveryState, r protocol.Request, b protocol.Binding) (protocol.DeliveryState, error)
func Pause(s protocol.DeliveryState, epoch protocol.UUID, revision uint64) (protocol.DeliveryState, error)
func Hold(s protocol.DeliveryState) protocol.DeliveryState
func Resume(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, policy protocol.Hash) (protocol.DeliveryState, error)
func BeginConfig(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, c protocol.ConfigChange, j *protocol.Journal) (protocol.DeliveryState, error)
func FinishConfig(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, f FinishedConfig, j *protocol.Journal) (protocol.DeliveryState, error)
func Commit(s protocol.DeliveryState, j protocol.Journal, c protocol.Completion) (protocol.DeliveryState, error)
func Release(s protocol.DeliveryState, b protocol.Binding) (protocol.DeliveryState, error)
func NewJournal(r protocol.Request, b protocol.Binding, previous, target protocol.Installed, now protocol.Time) protocol.Journal
func Claim(j protocol.Journal, e protocol.Executor) (protocol.Journal, error)
func Begin(s protocol.DeliveryState, j protocol.Journal, step protocol.Step, run *protocol.MigrationRun, db Database) (protocol.Journal, error)
func Finish(j protocol.Journal, phase protocol.Phase, proof *protocol.Hash) (protocol.Journal, error)
func Cleanup(j protocol.Journal, next protocol.Cleanup, completion *protocol.Completion, maintenanceFailed bool) (protocol.Journal, error)
func StoppedWithoutMaintenance(j protocol.Journal) (protocol.Journal, error)
func Recover(s protocol.DeliveryState, j protocol.Journal, revision uint64, r protocol.Recovery, o Offer) (protocol.Journal, error)
func Settle(j protocol.Journal, outcome protocol.Outcome) (protocol.Journal, error)
func Accept(mode protocol.Mode, enrolled, target protocol.Installed, migrates bool, o Offer) error
func Permitted(p protocol.Policy, mode protocol.Mode, enrolled, target protocol.Installed, e *Evidence) error
func Claims(r protocol.Request) Evidence
func (e Evidence) Installs(p protocol.Policy, mode protocol.Mode, enrolled protocol.Installed) protocol.Installed
func (e Evidence) Fresh(now time.Time) error
func Modern(p protocol.Policy, tag protocol.Tag) bool
func EvidenceMode(enrolled protocol.Installed, tag protocol.Tag) protocol.Mode
func WantedRelease(j protocol.Journal) protocol.Release
func NeedsDatabase(step protocol.Step) bool
func Covers(known, live protocol.Versions, migrates bool) bool
func Contradictory(s protocol.DeliveryState) bool
func Coherent(s protocol.DeliveryState, j *protocol.Journal) bool
func AllowedActions(s protocol.DeliveryState, j protocol.Journal) []protocol.RecoveryAction
func View(s protocol.DeliveryState, j *protocol.Journal, now protocol.Time) (protocol.Status, error)
```

```go
package state

type Files interface {
  Read(path string, limit int64) ([]byte, error)
  Create(path string, mode fs.FileMode) (File, error)
  Rename(from, to string) error
  Remove(path string) error
  Mkdir(path string, mode fs.FileMode) error
  List(dir string) ([]string, error)
  SyncDir(dir string) error
  Mounted(path string) (bool, error)
  SameDirectory(a, b string) (bool, error)
  Lock(ctx context.Context, path string, wait time.Duration) (io.Closer, error)
}
type File interface{ io.WriteCloser; Sync() error }

type Fence struct {
  MinimumTag  protocol.Tag
  Operation   *Operation
  Delivery    *protocol.DeliveryState
  DeliveryErr error
}
type Operation struct{ ID, Kind, Tag, StartedAt, CheckedAt string }
type Paths struct{ Fence, Data, Status string }

var ErrUnsafe, ErrStatus error

func OS() Files
func Damaged(err error) bool
func DefaultPaths() Paths
func Open(f Files, paths Paths, now func() time.Time) *Store
func (s *Store) Fence(context.Context) (Fence, error)
func (s *Store) UpdateFence(context.Context, func(*Fence) error) error
func (s *Store) WithBundle(context.Context, func(context.Context) error) error
func (s *Store) WithDelivery(context.Context, func(context.Context) error) error
func (s *Store) Journal(context.Context, protocol.UUID) (protocol.Journal, error)
func (s *Store) PutJournal(context.Context, protocol.Journal) error
func (s *Store) Journals(context.Context) ([]protocol.UUID, error)
func (s *Store) RemoveJournal(context.Context, protocol.UUID) error
func (s *Store) PutPrivate(ctx context.Context, id protocol.UUID, name string, data []byte) error
func (s *Store) Baseline(ctx context.Context, epoch protocol.UUID, n uint64) (protocol.Baseline, error)
func (s *Store) PutBaseline(ctx context.Context, epoch protocol.UUID, n uint64, b protocol.Baseline) error
func (s *Store) WriteStatus(context.Context) error
```

```go
package admission

type EvidenceSource interface {
  ForRequest(context.Context, protocol.Request) (delivery.Evidence, error)
  ForRelease(ctx context.Context, tag protocol.Tag, mode protocol.Mode) (delivery.Evidence, error)
  Known(ctx context.Context, source protocol.SHA) (protocol.Versions, error)
}
type SessionSource interface {
  ForRequest(ctx context.Context, request protocol.Hash) (protocol.Attendance, error)
}
type Measured struct {
  Candidate     protocol.Candidate
  Applied       bool
  ReleaseJSON   []byte
  TrackedFloor  protocol.Tag
  ClockSynced   bool
  Quiet         bool
  Consistent    bool
}
type Host interface {
  Measure(context.Context) (Measured, error)
  Inputs(context.Context) (protocol.Baseline, error)
  Marker(context.Context) (bool, error)
  SetEnabled(ctx context.Context, unit string, enabled bool) error
  Unit(ctx context.Context, name string) (protocol.QuiescenceUnit, error)
  Versions(context.Context) (protocol.Versions, error)
}
type Deps struct {
  Store    *state.Store
  Evidence EvidenceSource
  Sessions SessionSource
  Host     Host
  Policy   protocol.Policy
  Now      func() time.Time
  Random   io.Reader
}

func Admit(context.Context, Deps, protocol.Request) (protocol.Binding, error)
func Enroll(ctx context.Context, d Deps, c protocol.Candidate, confirm protocol.Hash, replace string) (protocol.Expectation, error)
func Unenroll(context.Context, Deps, protocol.UUID) error
func Hold(context.Context, Deps) (bool, error)
func RefreshStatus(context.Context, Deps) (bool, error)
func Code(err error) protocol.ErrorCode
func Stopped(u protocol.QuiescenceUnit) bool
func CheckOwner(f state.Fence, j protocol.Journal) error
func ReleaseOwner(f *state.Fence, j protocol.Journal) error
func (d Deps) Recover(ctx context.Context, s protocol.DeliveryState, j protocol.Journal, revision uint64, r protocol.Recovery, tracked protocol.Tag, e *delivery.Evidence) (protocol.Journal, error)
func (d Deps) Begin(ctx context.Context, j protocol.Journal, step protocol.Step, run *protocol.MigrationRun) (protocol.Journal, error)
func Handle(context.Context, Deps, []byte) (reply []byte, exit int)
```

- `Refusal` implements `error`. Functions in `delivery` return the new value and
  never change their input. `Begin` sets the intent that belongs to the step.
- `Files.Read` follows no link and refuses a wrong owner, mode or link count.
  `Create` makes a new file only. `Lock` is exclusive; `WithBundle` waits 30
  seconds and then returns the refusal `busy`.
- `UpdateFence` takes `fence.lock`, reads, calls the function, writes, and then
  writes public status before it unlocks. `PutJournal` requires the delivery
  lock and then takes `fence.lock` only to write status.
- `state` keeps unknown fence fields as raw values and refuses to write when the
  function changed `MinimumTag`.
- `DecodeEmbedded` canonicalizes first; only the fence's `delivery` value uses
  it. Every other caller uses `Decode`.
- `Measured.Candidate` holds the host-measured fields; the bound ones are empty.
  `Quiet` means no deploy, converge or migrator activity. `Consistent` means
  serving matches `release.json` or is stopped. Enrollment refuses unless both
  are true.
- `Evidence.BundleCommit` is the commit whose managed files `BundleHash` hashes:
  the coordinator's, never the release's.
- `ErrUnavailable` from an evidence source maps to `evidence_unavailable`, and
  `ErrRefused` to `evidence_refused`. Any other error is `internal`.
  `RefusingSource` implements the interface until the host verifier exists.
- `Known` reads what a release knows from `source.git` at its commit, and uses
  no network, so `previous` needs none. `Evidence.Known` holds the same for a
  request; its migrations come from the entries that `MigrationManifest` hashes.
  `Host.Versions` runs `database-versions`. `ForRelease` serves recovery
  proposals other than `previous`.
- `Handle` answers verbs of a later release with `invalid_request`.
- A null `Host` refuses with `precondition` every command that needs one: all
  except `hold`, `refresh-status` and `status`.

### Transition rules

- `Accept` is the [acceptance check](recovery.md#acceptance-check). Admission
  and `Recover` call it and nothing else judges a release. `Permitted` is its
  part that needs no network: admission runs it first on what the request
  claims, and the whole check again on the evidence.
- `Recover` also checks the owner, coherence, revision, pause, allowed actions,
  current floor, and that the proposal names the enrolled configuration revision
  or the next one. With an open change it must be the next one.
- `Begin` checks the owner and coherence, refuses every step except `quiesce`
  while a change is open, and applies the
  [database check](recovery.md#database-check) from host files to start.
- In a repair, `Begin` accepts only the
  [order of a repair](recovery.md#activation-rollback-and-recovery) within one
  attempt. The journal's `finished_steps` proves the order.
- `StoppedWithoutMaintenance` ends a `quiesce` that stopped the consumers but
  brought no maintenance page up. Only another `quiesce` clears that again.
- `BeginConfig` and `FinishConfig` of a repair need the owner's journal in the
  state that recovery describes.
- `Commit` needs a ready journal with a live executor and refuses with `drift`
  unless the measured snapshot is the journal's `target` or the proposal.
- `Cleanup` takes the fence's completion. With the owner's completion it never
  marks the journal failed, so a cut between the two commit writes stays a
  success. A journal and a completion that contradict each other refuse.
- `Contradictory` looks at `delivery` alone and `Coherent` also at the owner's
  journal. [Contradictory states](implementation-state.md#contradictory-states)
  lists them. Every transition except `Pause` and `Hold` refuses the first kind
  with `unsafe_state`, and `AllowedActions` is empty for both. The coordinator,
  reconciliation and `recover` check `Coherent` before they act.
- `Hold` does not change the revision. Setting `paused` already changes
  `expected_state`, and holding a paused host changes nothing.
- Admission keeps room for 2^20 more revisions, and `BeginConfig` for three, so
  an operation that was admitted can always finish.

### Store rules

- A directory without group and other permissions holds only files of mode 0600
  or 0400; any other directory only files of mode 0644. A lock file may also
  have mode 0600 in a public directory.
- `Fence`, both `With` functions and every write refuse with `ErrUnsafe`, which
  maps to `unsafe_state`, unless `/srv/data` and the fence's directory are mount
  points. A mount at or below `deployments` or `deployment-config` is refused.
- A journal or baseline counts as missing only when `Damaged` says so: it does
  not exist, is unsafe or does not decode. Any other read error is returned, and
  public status then stays old.
- `ErrStatus` means that the fence or journal write is durable and only public
  status is old. `Admit` then succeeds, because the host is owned. Other
  commands answer `internal`, and `pause` and `unenroll` still change their
  units.
- An `UpdateFence` that changes nothing writes only status. Without a readable
  enrollment the store removes the status file.
- `PutBaseline` replaces an unselected baseline and refuses to change the
  enrolled one.
- `RemoveJournal` refuses the owner's journal with `owned`, and every journal
  with `unsafe_state` while `delivery` does not decode. It removes
  `journal.json` first, so a cut leaves a directory without authority, which the
  next admission removes. That includes the step logs of an operation whose lost
  journal was settled by `enroll --replace`.

### Rules for callers

These rules bind the execution release and the host scripts. The right column
names the function that enforces a rule; where it is empty, only review and the
tests of the later release do.

| Rule                                                                                                                                                                                                                                                          | Enforced by                 |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------- |
| A unit is stopped only when it is `inactive` or `failed` with no queued job. Oneshot units are `activating` while they run                                                                                                                                    | `Host.Unit` type, `Stopped` |
| Reconciliation settles the journal from the completion before it releases, and before cleanup where it can                                                                                                                                                    | `Cleanup`, `ReleaseOwner`   |
| `recover` calls `Deps.Recover`, and `run` begins every step with `Deps.Begin`, which also reads the fence and calls `CheckOwner`; neither calls `delivery` directly. All run under the delivery lock, and their result is stored before anything else happens | The call is the rule        |
| The mode for `ForRelease` comes from `EvidenceMode`                                                                                                                                                                                                           | `Accept`                    |
| `ForRequest` verifies the publication with its `digests_asset_hash` and the record behind `rollback_evidence_hash`, and returns both; admission compares them with the request                                                                                | `Evidence` fields           |
| `OldestRead` keeps Go's monotonic clock reading, so a clock that steps back cannot make evidence look fresh. Never pass it through `Round`, `UTC` parsing or JSON                                                                                             | Freshness check             |
| `run` calls `CheckOwner` on a fresh fence read before it records a proof or a finished step. It compares owner, token, kind, `operation_tag` and coherence                                                                                                    | The call is the rule        |
| Release clears `delivery.owner` and the five operation fields in one `UpdateFence`                                                                                                                                                                            | `ReleaseOwner`              |
| When a recovery finds the host-write intent already set, `converge` applies directly, because `Begin` accepts `host_apply` only once then                                                                                                                     | `Begin`                     |
| A read of the fence or a journal syncs its directory before it returns, so no command reports or acts on a rename that a power cut can still drop                                                                                                             | `Store`                     |
| After a store error other than `ErrStatus`, the file may be old or new: read again                                                                                                                                                                            |                             |
| Nothing slow runs inside an `UpdateFence` function: `crowdsec-db.sh` and `watch.sh` give up on `fence.lock` after two seconds                                                                                                                                 |                             |
| Never call `fence.sh lock` inside `WithBundle`; it waits for the same lock                                                                                                                                                                                    |                             |
| `PutPrivate` overwrites. A reader of a recovery record compares its hash with `evidence_hash`                                                                                                                                                                 |                             |

`enroll` and `resume_polling` change a unit before their own fence write. Each
of those changes is also safe with the older fence: a reconciliation unit
without an enrollment does nothing, and neither does a timer while paused.

### What the model assumes

The transition model explores every state that these functions can reach, with
crashes and two administrative commands at once. Its database keeps the
migrations and documents of earlier operations, and each release knows its own
versions. It takes these facts from the caller:

| Fact that the model takes as true                                                                                                        | Where the caller establishes it                                              |
| ---------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| A step is finished only after its effect was measured                                                                                    | `run`, per the [shell contract](implementation-interfaces.md#shell-contract) |
| A `quiesce` ended by `StoppedWithoutMaintenance` still stopped every consumer                                                            | `run`, from `quiescence`                                                     |
| Cleanup `done` after a quiesce intent means that nothing serves                                                                          | `cleanup`, from `quiescence`                                                 |
| The live versions are what the database holds, and a release knows what its commit says                                                  | `Host.Versions` and `EvidenceSource.Known`                                   |
| A migration number and a document version keep their meaning in every release                                                            | [Database check](recovery.md#database-check)                                 |
| Only a started server writes documents, and only versions that its release knows                                                         | The application                                                              |
| The prior executor is gone before `Recover`, `Claim` and release, and the deploy unit is active while a repair change begins or finishes | `Host.Unit` and `Quiescence`                                                 |
| The raised floor is copied into `delivery` in the same rename                                                                            | `fence.sh raise`                                                             |
| The measured snapshot describes the host                                                                                                 | `run`, from `Host.Measure`                                                   |
| `Settle` with a terminal outcome follows the completion                                                                                  | `run` and `reconcile`                                                        |
| Every command reads and writes under its locks, and repeats its checks in the write                                                      | `internal/admission` and `internal/run`                                      |

### Attendance session

`Admit` calls `Sessions.ForRequest` under the delivery lock, which protects
sessions. The session must name the epoch, generation and request hash, must
have been created at most ten minutes before `admit_until`, and must be open
then and again inside the fence write. Otherwise admission refuses with
`precondition` and writes nothing at the first check. Admission does not change
the session: it names the request hash, and so does the owner's binding.
`NoSessions` refuses every request until the execution release reads
`/run/aboutme-deploy/`.

## Pinned Ansible release

```go
package converge

type Request struct {
  Commit                    protocol.SHA
  BundleHash, ToolchainHash protocol.Hash
  Apply                     bool
}
type Report struct{ Changed int }

func OnHost(controlDir string) Converger
func (c Converger) Run(context.Context, Request) (Report, error)
```

`Run` reads the converged files from the commit's `managed.json` in
`source.git`. In check mode a predicted change returns `ErrDrift` with the
count. The `converge` command, its reply, and how the count reaches
`Host.Converge` are not yet defined.

## Execution release

The execution release adds `internal/run`, which wraps `admission.Host`:

```go
type Host interface {
  admission.Host
  Step(ctx context.Context, token string, tag protocol.Tag, step string, args ...string) ([]byte, error)
  Quiescence(context.Context) (Quiescence, error)
  Raise(ctx context.Context, token string, tag protocol.Tag) error
  Permit(context.Context, *protocol.Permit) error
  Converge(ctx context.Context, apply bool) (changed int, err error)
  SeesClient(context.Context, netip.Addr) (bool, error)
}
type Prover interface {
  Prove(context.Context, protocol.Binding, protocol.Check, time.Time) (protocol.Hash, error)
}
```
