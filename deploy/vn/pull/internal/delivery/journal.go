package delivery

import "danny.vn/aboutme/deploy/vn/pull/internal/protocol"

func NewJournal(r protocol.Request, b protocol.Binding, previous protocol.Installed, now protocol.Time) protocol.Journal {
	return protocol.Journal{}
}

func Claim(j protocol.Journal, e protocol.Executor) (protocol.Journal, error) {
	return protocol.Journal{}, errNotImplemented
}

func Begin(j protocol.Journal, step protocol.Step, run *protocol.MigrationRun) (protocol.Journal, error) {
	return protocol.Journal{}, errNotImplemented
}

func Finish(j protocol.Journal, phase protocol.Phase, proof *protocol.Hash) (protocol.Journal, error) {
	return protocol.Journal{}, errNotImplemented
}

func Cleanup(j protocol.Journal, next protocol.Cleanup, maintenanceFailed bool) (protocol.Journal, error) {
	return protocol.Journal{}, errNotImplemented
}

func Recover(j protocol.Journal, r protocol.Recovery) (protocol.Journal, error) {
	return protocol.Journal{}, errNotImplemented
}

func Settle(j protocol.Journal, outcome protocol.Outcome) (protocol.Journal, error) {
	return protocol.Journal{}, errNotImplemented
}
