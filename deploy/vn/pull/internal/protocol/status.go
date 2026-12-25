package protocol

import "cmp"

type Status struct {
	Schema            uint64      `json:"schema"`
	ObservedAt        Time        `json:"observed_at"`
	ExpectedState     Hash        `json:"expected_state"`
	Expectation       Expectation `json:"expectation"`
	Operation         *Binding    `json:"operation"`
	DesiredTag        *Tag        `json:"desired_tag"`
	Phase             *Phase      `json:"phase"`
	Outcome           *Outcome    `json:"outcome"`
	Cleanup           *Cleanup    `json:"cleanup"`
	MaintenanceFailed bool        `json:"maintenance_failed"`
	WorkflowRunID     *ID         `json:"workflow_run_id"`
	ConfigChange      *UUID       `json:"config_change"`
}

func (s Status) byteLimit() int { return statusLimit }

func (s Status) Validate() error {
	return cmp.Or(
		schemaOne(s.Schema), s.ObservedAt.Validate(), s.ExpectedState.Validate(), s.validateExpectedState(),
		optional(s.Operation), optional(s.DesiredTag), optional(s.Phase), optional(s.Outcome),
		optional(s.Cleanup), optional(s.WorkflowRunID), optional(s.ConfigChange),
	)
}

func (s Status) validateExpectedState() error {
	hash, err := HashOf(s.Expectation)
	if err != nil {
		return err
	}
	return require(hash == s.ExpectedState, "expected state")
}

type OperationView struct {
	NextRecoveryAttempt ID               `json:"next_recovery_attempt"`
	PendingStep         *Step            `json:"pending_step"`
	QuiesceIntent       bool             `json:"quiesce_intent"`
	HostWriteIntent     bool             `json:"host_write_intent"`
	RenderIntent        bool             `json:"render_intent"`
	MigrationIntent     bool             `json:"migration_intent"`
	StartupIntent       bool             `json:"startup_intent"`
	ActivationIntent    bool             `json:"activation_intent"`
	SchemaBefore        *string          `json:"schema_before"`
	MigrationState      *string          `json:"migration_state"`
	Migration           *MigrationRun    `json:"migration"`
	LastProposal        *Tag             `json:"last_proposal"`
	AllowedActions      []RecoveryAction `json:"allowed_actions"`
}

func (o OperationView) Validate() error {
	return cmp.Or(
		o.NextRecoveryAttempt.Validate(), optional(o.PendingStep), optionalText(o.SchemaBefore),
		optionalText(o.MigrationState), optional(o.Migration), optional(o.LastProposal),
		each(o.AllowedActions), unique(o.AllowedActions, same),
	)
}

type AdminStatus struct {
	Status    Status         `json:"status"`
	Operation *OperationView `json:"operation"`
}

func (a AdminStatus) Validate() error { return cmp.Or(a.Status.Validate(), optional(a.Operation)) }
