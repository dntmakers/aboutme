package protocol

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
)

type Attendance struct {
	SessionID     UUID `json:"session_id"`
	Epoch         UUID `json:"epoch"`
	Generation    ID   `json:"generation"`
	RequestHash   Hash `json:"request_hash"`
	EgressIPv4    IPv4 `json:"egress_ipv4"`
	EgressChecked bool `json:"egress_checked"`
	CreatedAt     Time `json:"created_at"`
	AdmitUntil    Time `json:"admit_until"`
}

func (a Attendance) Validate() error {
	return cmp.Or(
		a.SessionID.Validate(), a.Epoch.Validate(), a.Generation.Validate(), a.RequestHash.Validate(),
		a.EgressIPv4.Validate(), a.CreatedAt.Validate(), a.AdmitUntil.Validate(),
	)
}

type Challenge struct {
	Schema    uint64  `json:"schema"`
	Binding   Binding `json:"binding"`
	SessionID UUID    `json:"session_id"`
	Check     Check   `json:"check"`
	Nonce     Hash    `json:"nonce"`
	IssuedAt  Time    `json:"issued_at"`
	ExpiresAt Time    `json:"expires_at"`
}

func (c Challenge) Validate() error {
	return cmp.Or(
		schemaOne(c.Schema), c.Binding.Validate(), c.SessionID.Validate(), c.Check.Validate(),
		c.Nonce.Validate(), c.IssuedAt.Validate(), c.ExpiresAt.Validate(),
	)
}

type ChallengeReply struct {
	Schema    uint64
	State     ChallengeState
	SessionID UUID
	Binding   *Binding
	Challenge *Challenge
}

func (r ChallengeReply) byteLimit() int { return receiptLimit }

func (r *ChallengeReply) members() []member {
	members := []member{{"schema", &r.Schema}, {"state", &r.State}}
	if r.State == ChallengeUnavailable {
		return members
	}
	return append(members, member{"session_id", &r.SessionID}, member{"binding", &r.Binding}, member{"challenge", &r.Challenge})
}

func (r ChallengeReply) MarshalJSONTo(enc *jsontext.Encoder) error {
	return marshalMembers(enc, r.members())
}

func (r *ChallengeReply) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	raw, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var probe struct {
		State ChallengeState `json:"state"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return err
	}
	*r = ChallengeReply{State: probe.State}
	return unmarshalMembers(raw, r.members())
}

func (r ChallengeReply) Validate() error {
	if err := cmp.Or(schemaOne(r.Schema), r.State.Validate()); err != nil {
		return err
	}
	switch r.State {
	case ChallengeUnavailable:
		return require(r == ChallengeReply{Schema: r.Schema, State: r.State}, "unavailable challenge")
	case ChallengePending:
		return cmp.Or(r.SessionID.Validate(), optional(r.Binding), require(r.Challenge == nil, "pending challenge"))
	default:
		return cmp.Or(r.SessionID.Validate(), required(r.Binding), required(r.Challenge), r.validateReady())
	}
}

func (r ChallengeReply) validateReady() error {
	if r.Binding == nil || r.Challenge == nil {
		return invalid("null")
	}
	return require(r.Challenge.SessionID == r.SessionID && r.Challenge.Binding == *r.Binding, "ready challenge")
}

type Receipt struct {
	Schema            uint64    `json:"schema"`
	Challenge         Challenge `json:"challenge"`
	ObservedAt        Time      `json:"observed_at"`
	HTTPStatus        uint64    `json:"http_status"`
	TLSValid          bool      `json:"tls_valid"`
	MaintenanceMarker *bool     `json:"maintenance_marker"`
	HSTS              *bool     `json:"hsts"`
	NoSniff           *bool     `json:"nosniff"`
}

func (r Receipt) byteLimit() int { return receiptLimit }

func (r Receipt) Validate() error {
	marker := r.Challenge.Check == CheckMaintenance
	headers := r.Challenge.Check == CheckHeaders
	return cmp.Or(
		schemaOne(r.Schema), r.Challenge.Validate(), r.ObservedAt.Validate(), integers(r.HTTPStatus),
		require((r.MaintenanceMarker != nil) == marker, "maintenance marker"),
		require((r.HSTS != nil) == headers && (r.NoSniff != nil) == headers, "header results"),
	)
}
