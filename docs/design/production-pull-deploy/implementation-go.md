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
func BeginConfig(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, c protocol.ConfigChange) (protocol.DeliveryState, error)
func FinishConfig(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, f FinishedConfig) (protocol.DeliveryState, error)
func Commit(s protocol.DeliveryState, c protocol.Completion) (protocol.DeliveryState, error)
func Release(s protocol.DeliveryState, b protocol.Binding) (protocol.DeliveryState, error)
func NewJournal(r protocol.Request, b protocol.Binding, previous protocol.Installed, now protocol.Time) protocol.Journal
func Claim(j protocol.Journal, e protocol.Executor) (protocol.Journal, error)
func Begin(j protocol.Journal, step protocol.Step, run *protocol.MigrationRun) (protocol.Journal, error)
func Finish(j protocol.Journal, phase protocol.Phase, proof *protocol.Hash) (protocol.Journal, error)
func Cleanup(j protocol.Journal, next protocol.Cleanup, maintenanceFailed bool) (protocol.Journal, error)
func Recover(j protocol.Journal, r protocol.Recovery) (protocol.Journal, error)
func Settle(j protocol.Journal, outcome protocol.Outcome) (protocol.Journal, error)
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
type Paths struct{ Fence, Data, Run, Status string }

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
type EvidenceSource interface {
  ForRequest(context.Context, protocol.Request) (Evidence, error)
  ForRelease(context.Context, protocol.Tag, protocol.Mode) (Evidence, error)
  SameDocumentVersions(ctx context.Context, a, b protocol.SHA) (bool, error)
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
  Active(ctx context.Context, unit string) (bool, error)
}
type Deps struct {
  Store    *state.Store
  Evidence EvidenceSource
  Host     Host
  Policy   protocol.Policy
  Now      func() time.Time
  Random   io.Reader
}

func Admit(context.Context, Deps, protocol.Request) (protocol.Binding, error)
func Enroll(ctx context.Context, d Deps, c protocol.Candidate, confirm protocol.Hash, replace string) (protocol.Expectation, error)
func Unenroll(context.Context, Deps, protocol.UUID) error
func Hold(context.Context, Deps) (bool, error)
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
- `ErrUnavailable` from an evidence source maps to `evidence_unavailable`, and
  `ErrRefused` to `evidence_refused`. Any other error is `internal`.
  `RefusingSource` implements the interface until the host verifier exists.
- `SameDocumentVersions` compares one blob in `source.git` and uses no network.
  `ForRelease` serves recovery proposals other than `previous`.
- `Handle` answers verbs of a later release with `invalid_request`.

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
