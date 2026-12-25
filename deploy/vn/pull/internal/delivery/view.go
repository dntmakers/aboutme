package delivery

import "danny.vn/aboutme/deploy/vn/pull/internal/protocol"

func AllowedActions(s protocol.DeliveryState, j protocol.Journal) []protocol.RecoveryAction {
	if s.Owner == nil || !Coherent(s, &j) || completed(s, j.Binding) || !s.Expectation.Paused {
		return nil
	}
	installed := s.Expectation.Installed
	repairOnly := s.ConfigChange != nil || installed.ConfigRevision != j.Previous.ConfigRevision ||
		j.Previous.Release.Tag.Compare(installed.MinimumTag) < 0
	var out []protocol.RecoveryAction
	for _, action := range protocol.RecoveryActions() {
		if repairOnly && action != protocol.ActionSettleRepaired {
			continue
		}
		if recoverable(j, action) {
			out = append(out, action)
		}
	}
	return out
}

func View(s protocol.DeliveryState, j *protocol.Journal, now protocol.Time) (protocol.Status, error) {
	expected, err := protocol.HashOf(s.Expectation)
	if err != nil {
		return protocol.Status{}, Refusal{Code: protocol.CodeUnsafeState}
	}
	out := protocol.Status{
		Schema: protocol.SchemaVersion, ObservedAt: now, ExpectedState: expected,
		Expectation: s.Expectation, Operation: copied(s.Owner),
	}
	if s.ConfigChange != nil {
		out.ConfigChange = copied(&s.ConfigChange.ChangeID)
	}
	if s.Owner == nil || j == nil || j.Binding != *s.Owner {
		return out, nil
	}
	tag := OperationTag(*j)
	out.DesiredTag = &tag
	out.Phase, out.Outcome, out.Cleanup = copied(&j.Phase), copied(&j.Outcome), copied(&j.Cleanup)
	out.MaintenanceFailed = j.MaintenanceFailed
	if j.Request.Authorization.Kind == protocol.AuthorizationGitHub {
		out.WorkflowRunID = copied(&j.Request.Authorization.RunID)
	}
	return out, nil
}

func OperationTag(j protocol.Journal) protocol.Tag { return wanted(j).Tag }
