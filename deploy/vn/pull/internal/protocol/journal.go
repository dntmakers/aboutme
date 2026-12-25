package protocol

import "cmp"

const maxProofs = 6

type Executor struct {
	BootID          UUID   `json:"boot_id"`
	InvocationID    string `json:"invocation_id"`
	RecoveryAttempt uint64 `json:"recovery_attempt"`
}

func (e Executor) Validate() error {
	return cmp.Or(e.BootID.Validate(), texts(e.InvocationID), integers(e.RecoveryAttempt))
}

type Recovery struct {
	Action            RecoveryAction `json:"action"`
	EvidenceHash      Hash           `json:"evidence_hash"`
	ProposedInstalled *Installed     `json:"proposed_installed"`
	Migrate           bool           `json:"migrate"`
}

func (r Recovery) Validate() error {
	return cmp.Or(
		r.Action.Validate(), r.EvidenceHash.Validate(), optional(r.ProposedInstalled),
		validateProposal(r.Action, r.ProposedInstalled),
	)
}

func validateProposal(action RecoveryAction, proposed *Installed) error {
	return require((action == ActionSettleRepaired) == (proposed != nil), "proposed snapshot")
}

type RecoveryRecord struct {
	Schema            uint64         `json:"schema"`
	Binding           Binding        `json:"binding"`
	RecoveryAttempt   ID             `json:"recovery_attempt"`
	RecoveryAction    RecoveryAction `json:"recovery_action"`
	ProposedInstalled *Installed     `json:"proposed_installed"`
	Migrate           bool           `json:"migrate"`
	MigrationState    string         `json:"migration_state"`
	Reason            string         `json:"reason"`
	WrittenAt         Time           `json:"written_at"`
}

func (r RecoveryRecord) Validate() error {
	return cmp.Or(
		schemaOne(r.Schema), r.Binding.Validate(), r.RecoveryAttempt.Validate(),
		r.RecoveryAction.Validate(), optional(r.ProposedInstalled),
		validateProposal(r.RecoveryAction, r.ProposedInstalled),
		texts(r.MigrationState, r.Reason), r.WrittenAt.Validate(),
	)
}

type MigrationRun struct {
	RecoveryAttempt uint64 `json:"recovery_attempt"`
	SourceCommit    SHA    `json:"source_commit"`
	DispatchedAt    Time   `json:"dispatched_at"`
}

func (m MigrationRun) Validate() error {
	return cmp.Or(integers(m.RecoveryAttempt), m.SourceCommit.Validate(), m.DispatchedAt.Validate())
}

type Journal struct {
	Schema            uint64        `json:"schema"`
	Binding           Binding       `json:"binding"`
	Request           Request       `json:"request"`
	Previous          Installed     `json:"previous"`
	Phase             Phase         `json:"phase"`
	PendingStep       *Step         `json:"pending_step"`
	Outcome           Outcome       `json:"outcome"`
	Executor          *Executor     `json:"executor"`
	QuiesceIntent     bool          `json:"quiesce_intent"`
	HostWriteIntent   bool          `json:"host_write_intent"`
	RenderIntent      bool          `json:"render_intent"`
	MigrationIntent   bool          `json:"migration_intent"`
	StartupIntent     bool          `json:"startup_intent"`
	ActivationIntent  bool          `json:"activation_intent"`
	SchemaBefore      *string       `json:"schema_before"`
	Migration         *MigrationRun `json:"migration"`
	BackupLabel       *string       `json:"backup_label"`
	Proofs            []Hash        `json:"proofs"`
	Recovery          *Recovery     `json:"recovery"`
	ProposedInstalled *Installed    `json:"proposed_installed"`
	HighWater         *Release      `json:"high_water"`
	FinishedSteps     []Step        `json:"finished_steps"`
	Cleanup           Cleanup       `json:"cleanup"`
	MaintenanceFailed bool          `json:"maintenance_failed"`
	CreatedAt         Time          `json:"created_at"`
	UpdatedAt         Time          `json:"updated_at"`
}

func (j Journal) Validate() error {
	return cmp.Or(
		schemaOne(j.Schema), j.Binding.Validate(), j.Request.Validate(), j.validateBinding(),
		j.Previous.Validate(), j.Phase.Validate(), optional(j.PendingStep), j.Outcome.Validate(),
		optional(j.Executor), optionalText(j.SchemaBefore), optional(j.Migration),
		optionalText(j.BackupLabel), require(len(j.Proofs) <= maxProofs, "proof count"),
		each(j.Proofs), unique(j.Proofs, same), optional(j.Recovery), optional(j.ProposedInstalled),
		optional(j.HighWater), each(j.FinishedSteps), unique(j.FinishedSteps, same),
		j.Cleanup.Validate(), j.CreatedAt.Validate(), j.UpdatedAt.Validate(),
	)
}

func (j Journal) validateBinding() error {
	hash, err := HashOf(j.Request)
	if err != nil {
		return err
	}
	return require(j.Binding.RequestHash == hash && j.Binding.Generation == j.Request.Generation, "journal binding")
}
