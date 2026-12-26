package approval

import (
	"cmp"
	"slices"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const cacheWait = 60 * time.Second

type Observation struct {
	Schema     uint64        `json:"schema"`
	RunID      protocol.ID   `json:"run_id"`
	Attempt    protocol.ID   `json:"attempt"`
	HeadSHA    protocol.SHA  `json:"head_sha"`
	Conclusion string        `json:"conclusion"`
	ObservedAt protocol.Time `json:"observed_at"`
}

func (o Observation) Validate() error {
	conclusions := []string{"success", "failure", "neutral", "cancelled", "skipped", "timed_out", "action_required", "stale", "startup_failure"} //nolint:misspell // GitHub spells it this way
	if o.Schema != protocol.SchemaVersion || !slices.Contains(conclusions, o.Conclusion) {
		return protocol.ErrInvalid
	}
	return cmp.Or(o.RunID.Validate(), o.Attempt.Validate(), o.HeadSHA.Validate(), o.ObservedAt.Validate())
}

func (w Want) Observe(r Response, now time.Time) (Observation, error) {
	run, err := DecodeRun(r)
	if err != nil {
		return Observation{}, err
	}
	if run.ID != w.Run || run.WorkflowID != w.Workflow || !run.From(w.Repository) {
		return Observation{}, refused("another run, workflow or repository")
	}
	if !run.Completed() {
		return Observation{}, unavailable("the run has not finished")
	}
	at := now.Truncate(time.Second)
	if at.Before(now) {
		at = at.Add(time.Second)
	}
	o := Observation{
		Schema: protocol.SchemaVersion, RunID: run.ID, Attempt: protocol.ID(run.Attempt), HeadSHA: run.HeadSHA,
		Conclusion: run.Conclusion, ObservedAt: protocol.NewTime(at),
	}
	if o.Validate() != nil {
		return Observation{}, unavailable("unknown response shape")
	}
	return o, nil
}

func (o Observation) Usable(run protocol.ID, now time.Time) bool {
	at, err := o.ObservedAt.Instant()
	return err == nil && o.RunID == run && at.Sub(now) <= time.Second
}

func (o Observation) Ready(now time.Time) error {
	if o.Conclusion != "success" || o.Attempt != 1 {
		return refused("the run did not succeed on its first attempt")
	}
	at, err := o.ObservedAt.Instant()
	if err != nil || now.Sub(at) < cacheWait {
		return unavailable("the first observation is less than a minute old")
	}
	return nil
}

func (o Observation) matches(r Run) bool {
	return o.RunID == r.ID && uint64(o.Attempt) == r.Attempt && o.HeadSHA == r.HeadSHA && o.Conclusion == r.Conclusion
}
