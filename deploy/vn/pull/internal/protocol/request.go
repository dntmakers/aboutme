package protocol

import (
	"cmp"
	"regexp"
	"time"
)

const (
	Repository = "dntmakers/aboutme"
	Target     = "production"

	requestLifetime = 24 * time.Hour
)

var imagePattern = regexp.MustCompile(`\Aghcr\.io/(dannyota|dntmakers)/aboutme-(server|web|caddy)\z`)

type Release struct {
	Tag          Tag `json:"tag"`
	TagObject    SHA `json:"tag_object"`
	SourceCommit SHA `json:"source_commit"`
	ReleaseID    ID  `json:"release_id"`
}

func (r Release) Validate() error {
	return cmp.Or(r.Tag.Validate(), r.TagObject.Validate(), r.SourceCommit.Validate(), r.ReleaseID.Validate())
}

type Image struct {
	Repository  string `json:"repository"`
	IndexDigest Hash   `json:"index_digest"`
	AMD64Digest Hash   `json:"amd64_digest"`
	ARM64Digest Hash   `json:"arm64_digest"`
}

func (i Image) Validate() error {
	return cmp.Or(
		require(imagePattern.MatchString(i.Repository), "image repository"),
		i.IndexDigest.Validate(), i.AMD64Digest.Validate(), i.ARM64Digest.Validate(),
	)
}

func (i Image) source() (owner, component string) {
	match := imagePattern.FindStringSubmatch(i.Repository)
	if match == nil {
		return "", ""
	}
	return match[1], match[2]
}

type Images struct {
	Server Image `json:"server"`
	Web    Image `json:"web"`
	Caddy  Image `json:"caddy"`
}

func (i Images) Validate() error {
	serverOwner, server := i.Server.source()
	webOwner, web := i.Web.source()
	caddyOwner, caddy := i.Caddy.source()
	return cmp.Or(
		i.Server.Validate(), i.Web.Validate(), i.Caddy.Validate(),
		require(server == "server" && web == "web" && caddy == "caddy", "image component"),
		require(serverOwner == webOwner && webOwner == caddyOwner, "image owner"),
	)
}

type ObserverState struct {
	Tag          Tag  `json:"tag"`
	SourceCommit SHA  `json:"source_commit"`
	Digest       Hash `json:"digest"`
}

func (o ObserverState) Validate() error {
	return cmp.Or(o.Tag.Validate(), o.SourceCommit.Validate(), o.Digest.Validate())
}

type Observer struct {
	Action ObserverAction `json:"action"`
	Image  *ObserverState `json:"image"`
}

func (o Observer) Validate() error {
	return cmp.Or(
		o.Action.Validate(), optional(o.Image),
		require(o.Action != ObserverReplace || o.Image != nil, "observer image"),
	)
}

type Coordinator struct {
	Commit         SHA    `json:"commit"`
	BundleHash     Hash   `json:"bundle_hash"`
	ControlVersion uint64 `json:"control_version"`
	PolicyHash     Hash   `json:"policy_hash"`
	ToolchainHash  Hash   `json:"toolchain_hash"`
}

func (c Coordinator) Validate() error {
	return cmp.Or(
		c.Commit.Validate(), c.BundleHash.Validate(), integers(c.ControlVersion),
		c.PolicyHash.Validate(), c.ToolchainHash.Validate(),
	)
}

type Compatibility struct {
	MigrationManifest         Hash     `json:"migration_manifest"`
	SupportedDocumentVersions []uint64 `json:"supported_document_versions"`
	RollbackEvidenceHash      *Hash    `json:"rollback_evidence_hash"`
}

func (c Compatibility) Validate() error {
	return cmp.Or(
		c.MigrationManifest.Validate(), integers(c.SupportedDocumentVersions...),
		unique(c.SupportedDocumentVersions, same), optional(c.RollbackEvidenceHash),
	)
}

type Publication struct {
	WorkflowID       ID     `json:"workflow_id"`
	RunID            ID     `json:"run_id"`
	Attempt          uint64 `json:"attempt"`
	DigestsAssetHash Hash   `json:"digests_asset_hash"`
}

func (p Publication) Validate() error {
	return cmp.Or(p.WorkflowID.Validate(), p.RunID.Validate(), attemptOne(p.Attempt), p.DigestsAssetHash.Validate())
}

type Authorization struct {
	Kind          AuthorizationKind `json:"kind"`
	WorkflowID    ID                `json:"workflow_id,omitzero"`
	RunID         ID                `json:"run_id,omitzero"`
	Attempt       uint64            `json:"attempt,omitzero"`
	EnvironmentID ID                `json:"environment_id,omitzero"`
}

func (a Authorization) Validate() error {
	if a.Kind == AuthorizationSSH {
		return require(a == Authorization{Kind: AuthorizationSSH}, "ssh authorization")
	}
	return cmp.Or(
		a.Kind.Validate(), a.WorkflowID.Validate(), a.RunID.Validate(),
		attemptOne(a.Attempt), a.EnvironmentID.Validate(),
	)
}

type Request struct {
	Schema        uint64        `json:"schema"`
	RepositoryID  ID            `json:"repository_id"`
	Repository    string        `json:"repository"`
	Target        string        `json:"target"`
	Epoch         UUID          `json:"epoch"`
	Generation    ID            `json:"generation"`
	ExpectedState Hash          `json:"expected_state"`
	Mode          Mode          `json:"mode"`
	Release       Release       `json:"release"`
	Images        Images        `json:"images"`
	Observer      Observer      `json:"observer"`
	Coordinator   Coordinator   `json:"coordinator"`
	Compatibility Compatibility `json:"compatibility"`
	Publication   *Publication  `json:"publication"`
	Authorization Authorization `json:"authorization"`
	CreatedAt     Time          `json:"created_at"`
	ExpiresAt     Time          `json:"expires_at"`
	Nonce         Hash          `json:"nonce"`
}

func (r Request) byteLimit() int { return commandLimit }

func (r Request) Validate() error {
	return cmp.Or(
		schemaOne(r.Schema), r.RepositoryID.Validate(),
		require(r.Repository == Repository, "repository"), require(r.Target == Target, "target"),
		r.Epoch.Validate(), r.Generation.Validate(), r.ExpectedState.Validate(), r.Mode.Validate(),
		r.Release.Validate(), r.Images.Validate(), r.Observer.Validate(), r.Coordinator.Validate(),
		r.Compatibility.Validate(), optional(r.Publication), r.Authorization.Validate(),
		r.validateLifetime(), r.Nonce.Validate(),
		require((r.Mode == ModeRollback) == (r.Compatibility.RollbackEvidenceHash != nil), "rollback evidence"),
	)
}

func (r Request) validateLifetime() error {
	created, createdErr := r.CreatedAt.Instant()
	expires, expiresErr := r.ExpiresAt.Instant()
	return cmp.Or(createdErr, expiresErr, require(expires.Sub(created) == requestLifetime, "expiry"))
}
