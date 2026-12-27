package admission

import (
	"context"
	"fmt"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func Handle(ctx context.Context, d Deps, raw []byte) (reply []byte, exit int) {
	c, err := protocol.Decode[protocol.AdminCommand](raw)
	if err != nil {
		return answer(nil, refuse(protocol.CodeInvalidRequest))
	}
	if c.Verb == protocol.VerbStatus {
		return answer(d.status(ctx))
	}
	return answer(d.command(ctx, c))
}

func answer(result any, err error) (reply []byte, exit int) {
	code := protocol.CodeInternal
	if err != nil {
		code = Code(err)
	} else if ok, resultErr := protocol.NewResult(result); resultErr == nil {
		if line, encodeErr := protocol.Encode(ok); encodeErr == nil {
			return line, 0
		}
	}
	line, encodeErr := protocol.Encode(protocol.NewRefusal(code))
	if encodeErr != nil {
		return nil, protocol.CodeInternal.Exit()
	}
	return line, code.Exit()
}

func (d Deps) command(ctx context.Context, c protocol.AdminCommand) (any, error) {
	var s protocol.DeliveryState
	var err error
	switch c.Verb {
	case protocol.VerbPause:
		s, err = d.pause(ctx, c.Epoch, c.Revision)
	case protocol.VerbResumePolling:
		s, err = d.resume(ctx, c.Epoch, c.Revision)
	case protocol.VerbConfigBegin:
		s, err = d.beginConfig(ctx, c)
	case protocol.VerbConfigFinish:
		s, err = d.finishConfig(ctx, c)
	default:
		err = refuse(protocol.CodeInvalidRequest)
	}
	if err != nil {
		return nil, err
	}
	return protocol.ConfigResult{Expectation: s.Expectation, ConfigChange: s.ConfigChange}, nil
}

func (d Deps) status(ctx context.Context) (any, error) {
	f, err := d.Store.Fence(ctx)
	if err != nil {
		return nil, fmt.Errorf("admission: read fence: %w", err)
	}
	s, err := enrolled(f)
	if err != nil {
		return nil, err
	}
	j, err := d.ownedJournal(ctx, s)
	if err != nil {
		return nil, err
	}
	view, err := delivery.View(s, j, d.today())
	if err != nil {
		return nil, fmt.Errorf("admission: status: %w", err)
	}
	out := protocol.AdminStatus{Status: view}
	if j != nil {
		out.Operation = operationView(s, *j)
		if live, liveErr := d.live(ctx); liveErr == nil {
			out.Operation.Database = &live
		}
	}
	return out, nil
}

func operationView(s protocol.DeliveryState, j protocol.Journal) *protocol.OperationView {
	view := protocol.OperationView{
		NextRecoveryAttempt: 1, PendingStep: j.PendingStep,
		QuiesceIntent: j.QuiesceIntent, HostWriteIntent: j.HostWriteIntent, RenderIntent: j.RenderIntent,
		MigrationIntent: j.MigrationIntent, StartupIntent: j.StartupIntent, ActivationIntent: j.ActivationIntent,
		Migration: j.Migration, AllowedActions: delivery.AllowedActions(s, j),
	}
	if j.Executor != nil {
		view.NextRecoveryAttempt = protocol.ID(j.Executor.RecoveryAttempt + 1)
	}
	if j.Recovery != nil && j.Recovery.ProposedInstalled != nil {
		view.LastProposal = &j.Recovery.ProposedInstalled.Release.Tag
	}
	return &view
}
