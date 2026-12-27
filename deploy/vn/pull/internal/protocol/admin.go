package protocol

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
)

type AdminCommand struct {
	Verb            Verb
	Epoch           UUID
	Revision        uint64
	Generation      ID
	RequestHash     Hash
	EgressIPv4      IPv4
	Request         *Request
	SessionID       UUID
	Receipt         *Receipt
	ChangeID        UUID
	RecoveryBinding *Binding
	BundleCommit    *SHA
	Binding         *Binding
	Recovery        *Recovery
	Record          *RecoveryRecord
}

func (c AdminCommand) byteLimit() int { return commandLimit }

func (c *AdminCommand) members() []member {
	members := []member{{"verb", &c.Verb}}
	switch c.Verb {
	case VerbPause, VerbResumePolling:
		return append(members, member{"epoch", &c.Epoch}, member{"revision", &c.Revision})
	case VerbAttend:
		return append(members, member{"epoch", &c.Epoch}, member{"generation", &c.Generation},
			member{"request_hash", &c.RequestHash}, member{"egress_ipv4", &c.EgressIPv4})
	case VerbSubmit:
		return append(members, member{"request", &c.Request})
	case VerbChallenge:
		return append(members, member{"session_id", &c.SessionID})
	case VerbProof:
		return append(members, member{"receipt", &c.Receipt})
	case VerbConfigBegin:
		return append(members, member{"epoch", &c.Epoch}, member{"revision", &c.Revision},
			member{"recovery_binding", &c.RecoveryBinding})
	case VerbConfigFinish:
		return append(members, member{"epoch", &c.Epoch}, member{"revision", &c.Revision},
			member{"change_id", &c.ChangeID}, member{"recovery_binding", &c.RecoveryBinding},
			member{"bundle_commit", &c.BundleCommit})
	case VerbRecover:
		return append(members, member{"binding", &c.Binding}, member{"revision", &c.Revision},
			member{"recovery", &c.Recovery}, member{"record", &c.Record})
	default:
		return members
	}
}

func (c AdminCommand) MarshalJSONTo(enc *jsontext.Encoder) error {
	return marshalMembers(enc, c.members())
}

func (c *AdminCommand) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	raw, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var probe struct {
		Verb Verb `json:"verb"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return err
	}
	*c = AdminCommand{Verb: probe.Verb}
	return unmarshalMembers(raw, c.members())
}

func (c AdminCommand) Validate() error {
	return cmp.Or(c.Verb.Validate(), c.validateUnused(), c.validateMembers())
}

func (c AdminCommand) validateUnused() error {
	clearMembers(c.members())
	return require(c == AdminCommand{}, "unused command field")
}

func (c AdminCommand) validateMembers() error {
	switch c.Verb {
	case VerbPause, VerbResumePolling:
		return cmp.Or(c.Epoch.Validate(), integers(c.Revision))
	case VerbAttend:
		return cmp.Or(c.Epoch.Validate(), c.Generation.Validate(), c.RequestHash.Validate(), c.EgressIPv4.Validate())
	case VerbSubmit:
		return required(c.Request)
	case VerbChallenge:
		return c.SessionID.Validate()
	case VerbProof:
		return required(c.Receipt)
	case VerbConfigBegin:
		return cmp.Or(c.Epoch.Validate(), integers(c.Revision), optional(c.RecoveryBinding))
	case VerbConfigFinish:
		return cmp.Or(c.Epoch.Validate(), integers(c.Revision), c.ChangeID.Validate(),
			optional(c.RecoveryBinding), optional(c.BundleCommit))
	case VerbRecover:
		return cmp.Or(required(c.Binding), integers(c.Revision), required(c.Recovery),
			required(c.Record), c.validateRecord())
	default:
		return nil
	}
}

func (c AdminCommand) validateRecord() error {
	if c.Binding == nil || c.Recovery == nil || c.Record == nil {
		return invalid("null")
	}
	hash, err := HashOf(*c.Record)
	if err != nil {
		return err
	}
	agrees := c.Record.Binding == *c.Binding &&
		c.Record.RecoveryAction == c.Recovery.Action &&
		c.Record.Migrate == c.Recovery.Migrate &&
		equalInstalled(c.Record.ProposedInstalled, c.Recovery.ProposedInstalled)
	return cmp.Or(require(hash == c.Recovery.EvidenceHash, "evidence hash"), require(agrees, "recovery record"))
}

func equalInstalled(a, b *Installed) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.equal(*b)
}

type Reply struct {
	Schema uint64         `json:"schema"`
	OK     bool           `json:"ok"`
	Result jsontext.Value `json:"result,omitzero"`
	Error  ErrorCode      `json:"error,omitzero"`
}

func (r Reply) byteLimit() int { return commandLimit }

func (r Reply) Validate() error {
	if r.OK {
		return cmp.Or(schemaOne(r.Schema), require(r.Result.Kind() == '{' && r.Error == "", "result"))
	}
	return cmp.Or(schemaOne(r.Schema), r.Error.Validate(), require(r.Result == nil, "result"))
}

func NewResult(result any) (Reply, error) {
	raw, err := Encode(result)
	if err != nil {
		return Reply{}, err
	}
	return Reply{Schema: SchemaVersion, OK: true, Result: raw}, nil
}

func NewRefusal(code ErrorCode) Reply { return Reply{Schema: SchemaVersion, Error: code} }

type ConfigResult struct {
	Expectation  Expectation   `json:"expectation"`
	ConfigChange *ConfigChange `json:"config_change"`
}

func (r ConfigResult) Validate() error {
	return cmp.Or(r.Expectation.Validate(), optional(r.ConfigChange))
}

type ProofResult struct {
	Accepted bool `json:"accepted"`
}

func (r ProofResult) Validate() error { return nil }

type EnrollmentResult struct {
	Enrolled bool `json:"enrolled"`
}

func (r EnrollmentResult) Validate() error { return nil }

type VersionResult struct {
	ControlVersion uint64 `json:"control_version"`
	PolicyHash     Hash   `json:"policy_hash"`
}

func (r VersionResult) Validate() error {
	return cmp.Or(integers(r.ControlVersion), r.PolicyHash.Validate())
}
