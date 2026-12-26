package protocol

import "cmp"

type Installed struct {
	Release               Release        `json:"release"`
	Server                Hash           `json:"server"`
	Web                   Hash           `json:"web"`
	Caddy                 Hash           `json:"caddy"`
	Observer              *ObserverState `json:"observer"`
	Maintenance           ObserverState  `json:"maintenance"`
	BundleCommit          SHA            `json:"bundle_commit"`
	BundleHash            Hash           `json:"bundle_hash"`
	PolicyHash            Hash           `json:"policy_hash"`
	ToolchainHash         Hash           `json:"toolchain_hash"`
	MinimumTag            Tag            `json:"minimum_tag"`
	ConfigRevision        uint64         `json:"config_revision"`
	AppliedConfigRevision uint64         `json:"applied_config_revision"`
}

func (i Installed) Validate() error {
	return cmp.Or(
		i.Release.Validate(), i.Server.Validate(), i.Web.Validate(), i.Caddy.Validate(),
		optional(i.Observer), i.Maintenance.Validate(), i.BundleCommit.Validate(),
		i.BundleHash.Validate(), i.PolicyHash.Validate(), i.ToolchainHash.Validate(),
		i.MinimumTag.Validate(), integers(i.ConfigRevision, i.AppliedConfigRevision),
	)
}

func (i Installed) equal(other Installed) bool {
	observers := equal(i.Observer, other.Observer)
	i.Observer, other.Observer = nil, nil
	return observers && i == other
}

type Expectation struct {
	Epoch      UUID      `json:"epoch"`
	Generation uint64    `json:"generation"`
	Revision   uint64    `json:"revision"`
	Paused     bool      `json:"paused"`
	Installed  Installed `json:"installed"`
}

func (e Expectation) Validate() error {
	return cmp.Or(e.Epoch.Validate(), integers(e.Generation, e.Revision), e.Installed.Validate())
}

type Binding struct {
	DeploymentID UUID `json:"deployment_id"`
	RequestHash  Hash `json:"request_hash"`
	Generation   ID   `json:"generation"`
}

func (b Binding) Validate() error {
	return cmp.Or(b.DeploymentID.Validate(), b.RequestHash.Validate(), b.Generation.Validate())
}

type Completion struct {
	Binding     Binding         `json:"binding"`
	Installed   Installed       `json:"installed"`
	Outcome     TerminalOutcome `json:"outcome"`
	CommittedAt Time            `json:"committed_at"`
}

func (c Completion) Validate() error {
	return cmp.Or(c.Binding.Validate(), c.Installed.Validate(), c.Outcome.Validate(), c.CommittedAt.Validate())
}

type ConfigChange struct {
	ChangeID         UUID     `json:"change_id"`
	PreviousRevision uint64   `json:"previous_revision"`
	NextRevision     uint64   `json:"next_revision"`
	StartedAt        Time     `json:"started_at"`
	RecoveryBinding  *Binding `json:"recovery_binding"`
}

func (c ConfigChange) Validate() error {
	return cmp.Or(
		c.ChangeID.Validate(), integers(c.PreviousRevision, c.NextRevision),
		require(c.NextRevision == c.PreviousRevision+1, "next revision"),
		c.StartedAt.Validate(), optional(c.RecoveryBinding),
	)
}

type DeliveryState struct {
	Schema       uint64        `json:"schema"`
	Expectation  Expectation   `json:"expectation"`
	Owner        *Binding      `json:"owner"`
	Completion   *Completion   `json:"completion"`
	ConfigChange *ConfigChange `json:"config_change"`
}

func (d DeliveryState) Validate() error {
	return cmp.Or(
		schemaOne(d.Schema), d.Expectation.Validate(), optional(d.Owner),
		optional(d.Completion), optional(d.ConfigChange),
	)
}
