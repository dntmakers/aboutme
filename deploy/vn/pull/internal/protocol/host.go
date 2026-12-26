package protocol

import "cmp"

type Candidate struct {
	Schema        uint64         `json:"schema"`
	Release       Release        `json:"release"`
	Server        Hash           `json:"server"`
	Web           Hash           `json:"web"`
	Caddy         Hash           `json:"caddy"`
	Observer      *ObserverState `json:"observer"`
	Maintenance   ObserverState  `json:"maintenance"`
	BundleCommit  SHA            `json:"bundle_commit"`
	BundleHash    Hash           `json:"bundle_hash"`
	PolicyHash    Hash           `json:"policy_hash"`
	ToolchainHash Hash           `json:"toolchain_hash"`
	MinimumTag    Tag            `json:"minimum_tag"`
}

func (c Candidate) Validate() error {
	return cmp.Or(
		schemaOne(c.Schema), c.Release.Validate(), c.Server.Validate(), c.Web.Validate(),
		c.Caddy.Validate(), optional(c.Observer), c.Maintenance.Validate(), c.BundleCommit.Validate(),
		c.BundleHash.Validate(), c.PolicyHash.Validate(), c.ToolchainHash.Validate(), c.MinimumTag.Validate(),
	)
}

type Managed struct {
	Schema uint64        `json:"schema"`
	Files  []ManagedFile `json:"files"`
}

func (m Managed) Validate() error {
	return cmp.Or(
		schemaOne(m.Schema), each(m.Files),
		ascending(m.Files, func(f ManagedFile) string { return f.Path }),
	)
}

type ManagedFile struct {
	Source   string   `json:"source"`
	Path     string   `json:"path"`
	Owner    string   `json:"owner"`
	Group    string   `json:"group"`
	Mode     FileMode `json:"mode"`
	Converge bool     `json:"converge"`
}

func (f ManagedFile) Validate() error {
	return cmp.Or(relativePath(f.Source), absolutePath(f.Path), texts(f.Owner, f.Group), f.Mode.Validate())
}

type Bundle []BundleEntry

func (b Bundle) Validate() error {
	return cmp.Or(each(b), ascending(b, func(e BundleEntry) string { return e.Path }))
}

type BundleEntry struct {
	Group  string   `json:"group"`
	Mode   FileMode `json:"mode"`
	Owner  string   `json:"owner"`
	Path   string   `json:"path"`
	SHA256 Hash     `json:"sha256"`
}

func (e BundleEntry) Validate() error {
	return cmp.Or(texts(e.Group, e.Owner), e.Mode.Validate(), absolutePath(e.Path), e.SHA256.Validate())
}

type MigrationManifest []MigrationEntry

func (m MigrationManifest) Validate() error {
	return cmp.Or(each(m), ascending(m, func(e MigrationEntry) string { return e.Path }))
}

type MigrationEntry struct {
	Path   string `json:"path"`
	SHA256 Hash   `json:"sha256"`
}

func (e MigrationEntry) Validate() error { return cmp.Or(relativePath(e.Path), e.SHA256.Validate()) }

type PolicyFiles struct {
	AllowedSigners Hash `json:"allowed_signers"`
	Policy         Hash `json:"policy"`
}

func (p PolicyFiles) Validate() error {
	return cmp.Or(p.AllowedSigners.Validate(), p.Policy.Validate())
}

type Policy struct {
	Schema             uint64 `json:"schema"`
	RepositoryID       ID     `json:"repository_id"`
	CIWorkflowID       *ID    `json:"ci_workflow_id"`
	ReleaseWorkflowID  *ID    `json:"release_workflow_id"`
	ApprovalWorkflowID *ID    `json:"approval_workflow_id"`
	EnvironmentID      *ID    `json:"environment_id"`
	MaintainerIDs      []ID   `json:"maintainer_ids"`
	Floor              *Floor `json:"floor"`
	DeniedCommits      []SHA  `json:"denied_commits"`
	DeniedRuns         []ID   `json:"denied_runs"`
	DeniedDigests      []Hash `json:"denied_digests"`
}

func (p Policy) Validate() error {
	return cmp.Or(
		schemaOne(p.Schema), p.RepositoryID.Validate(), optional(p.CIWorkflowID),
		optional(p.ReleaseWorkflowID), optional(p.ApprovalWorkflowID), optional(p.EnvironmentID),
		each(p.MaintainerIDs), ascending(p.MaintainerIDs, same), optional(p.Floor),
		each(p.DeniedCommits), ascending(p.DeniedCommits, same),
		each(p.DeniedRuns), ascending(p.DeniedRuns, same),
		each(p.DeniedDigests), ascending(p.DeniedDigests, same),
	)
}

type Floor struct {
	Tag          Tag  `json:"tag"`
	SourceCommit SHA  `json:"source_commit"`
	Server       Hash `json:"server"`
	Web          Hash `json:"web"`
	Caddy        Hash `json:"caddy"`
}

func (f Floor) Validate() error {
	return cmp.Or(f.Tag.Validate(), f.SourceCommit.Validate(), f.Server.Validate(), f.Web.Validate(), f.Caddy.Validate())
}

type ControlVersions []ControlVersion

func (v ControlVersions) Validate() error {
	return cmp.Or(each(v), ascending(v, func(e ControlVersion) ID { return e.Version }))
}

type ControlVersion struct {
	Version    ID   `json:"version"`
	SourceHash Hash `json:"source_hash"`
}

func (v ControlVersion) Validate() error {
	return cmp.Or(v.Version.Validate(), v.SourceHash.Validate())
}

type Baseline struct {
	Schema  uint64           `json:"schema"`
	Files   []BaselineFile   `json:"files"`
	Secrets []BaselineSecret `json:"secrets"`
}

func (b Baseline) Validate() error {
	return cmp.Or(
		schemaOne(b.Schema), each(b.Files), each(b.Secrets),
		ascending(b.Files, func(f BaselineFile) string { return f.Path }),
		ascending(b.Secrets, func(s BaselineSecret) string { return s.Name }),
	)
}

type BaselineFile struct {
	Path        string   `json:"path"`
	UID         uint64   `json:"uid"`
	GID         uint64   `json:"gid"`
	Mode        FileMode `json:"mode"`
	Fingerprint Hash     `json:"fingerprint"`
}

func (f BaselineFile) Validate() error {
	return cmp.Or(absolutePath(f.Path), integers(f.UID, f.GID), f.Mode.Validate(), f.Fingerprint.Validate())
}

type BaselineSecret struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

func (s BaselineSecret) Validate() error { return texts(s.Name, s.ID) }

type Permit struct {
	Schema       uint64       `json:"schema"`
	Binding      Binding      `json:"binding"`
	BootID       UUID         `json:"boot_id"`
	InvocationID string       `json:"invocation_id"`
	Units        []PermitUnit `json:"units"`
}

func (p Permit) Validate() error {
	return cmp.Or(
		schemaOne(p.Schema), p.Binding.Validate(), p.BootID.Validate(), texts(p.InvocationID),
		each(p.Units), unique(p.Units, func(u PermitUnit) string { return u.Unit }),
	)
}

type PermitUnit struct {
	Unit   string `json:"unit"`
	Digest Hash   `json:"digest"`
}

func (u PermitUnit) Validate() error { return cmp.Or(texts(u.Unit), u.Digest.Validate()) }

type Quiescence struct {
	Schema           uint64           `json:"schema"`
	Units            []QuiescenceUnit `json:"units"`
	Containers       []string         `json:"containers"`
	MigratorSessions uint64           `json:"migrator_sessions"`
}

func (q Quiescence) Validate() error {
	return cmp.Or(
		schemaOne(q.Schema), each(q.Units), unique(q.Units, func(u QuiescenceUnit) string { return u.Unit }),
		texts(q.Containers...), unique(q.Containers, same), integers(q.MigratorSessions),
	)
}

type QuiescenceUnit struct {
	Unit        string `json:"unit"`
	ActiveState string `json:"active_state"`
	Job         string `json:"job"`
}

func (u QuiescenceUnit) Validate() error { return texts(u.Unit, u.ActiveState, u.Job) }

type Versions struct {
	Migrations []ID `json:"migrations"`
	Documents  []ID `json:"documents"`
}

func (v Versions) Validate() error {
	return cmp.Or(
		require(len(v.Migrations) > 0, "migrations"), each(v.Migrations), ascending(v.Migrations, same),
		each(v.Documents), ascending(v.Documents, same),
	)
}
