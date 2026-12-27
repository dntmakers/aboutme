part of 'resume_queue.dart';

extension on ResumeQueue {
  bool _adoptComplete(AcceptedResume accepted, {bool read = true}) {
    final order = compareRevision(accepted.revision, _record.accepted.revision);
    if (order < 0 || (order == 0 && !read)) return false;
    _record
      ..accepted = accepted
      ..readRequired = false
      ..replay();
    _readFailures = 0;
    _readNotBefore = null;
    return true;
  }

  void _applyRead(ReadResult result, {bool reconcile = true}) {
    switch (result) {
      case ReadComplete(:final accepted):
        if (_adoptComplete(accepted) && reconcile) _reconcileHeld();
        _persist();
      case ReadSessionLost():
        loseSession();
      case ReadGone():
        _gone = true;
        _notify();
      case ReadUnsupported():
        _unsupported = true;
        _notify();
      case ReadUnchanged():
      case ReadFailed():
        break;
    }
  }

  void _reconcileHeld() {
    final held = _record.attempt;
    if (held == null || held.phase == AttemptPhase.dispatching) return;
    switch (reconcileCommand(held.command, _record.accepted)) {
      case Satisfied():
        _finish(held.id);
      case Conflicted(:final conflict):
        if (!_dropConflictingProject(held.command)) {
          _record.markConflict(conflict);
        }
      case SafeBase():
        break;
    }
  }

  void _finish(String id) {
    if (_retry?.id == id) _clearRetry();
    _record
      ..resolveConflict(id)
      ..drop(id);
  }

  void _dropProject(EditCommand command, ProjectNotice? notice) {
    _finish(command.id);
    _record.readRequired = true;
    _notice = notice;
    _persist();
  }

  bool _dropConflictingProject(EditCommand command) {
    if (command.intent is ProjectLinkEntry) {
      _dropProject(command, null);
      return true;
    }
    if (command.intent is! ProjectRefresh) return false;
    _dropProject(command, refreshNotice(command, _record.accepted));
    return true;
  }

  void _hold(HeldAttempt next) {
    final known = _record.attempt;
    final alert =
        known != null &&
        known.alert &&
        known.id == next.id &&
        next.phase == AttemptPhase.unknown;
    _record
      ..attempt = alert ? next.withAlert() : next
      ..replay();
    _persist();
  }

  Future<void> _settle(HeldAttempt held, WriteResult result) async {
    final command = held.command;
    final attempt = held.attempt;
    switch (result) {
      case WriteComplete(:final accepted):
        _settleComplete(command, accepted);
      case WriteChildAcknowledged(:final revision):
        _settleChild(command, revision);
      case WriteStale():
        await _settleStale(held, result);
      case WriteSessionLost():
        _hold(HeldAttempt.unknown(command, attempt, UnknownReason.server));
        loseSession();
      case WriteInvalid(:final issues):
        if (isProjectCommand(command)) {
          _dropProject(command, refusedNotice(command));
          return;
        }
        _record.issues = {..._record.issues, command.id: issues};
        _hold(HeldAttempt.failed(command, attempt, 'request_invalid'));
      case WriteDeferred(:final retryAfter):
        if (attempt.automaticReplays > 0) {
          _hold(HeldAttempt.unknown(command, attempt, UnknownReason.server));
          _backOff(command.id, retryAfter);
        } else {
          _hold(HeldAttempt.deferred(command, attempt));
          _waitForServer(command.id, retryAfter);
        }
      case WriteKeyReused():
        _hold(HeldAttempt.failed(command, attempt, keyReusedFailure));
        final result = await _gateway.read(resumeId);
        if (_owns(attempt)) _applyRead(result);
      case WriteRejected(:final code):
        if (code == 'resume_not_found' || code == 'not_found') {
          _hold(HeldAttempt.failed(command, attempt, code));
          _gone = true;
          _notify();
          return;
        }
        if (code == 'unsupported_schema_version') {
          _hold(HeldAttempt.failed(command, attempt, code));
          _unsupported = true;
          _notify();
          return;
        }
        if (isProjectCommand(command) && projectRefusals.contains(code)) {
          _dropProject(command, refusedNotice(command));
          return;
        }
        _hold(HeldAttempt.failed(command, attempt, code));
      case WriteUnknown(:final transport):
        final reason = transport
            ? UnknownReason.transport
            : UnknownReason.server;
        final replay = attempt.automaticReplays == 0;
        _hold(
          HeldAttempt.unknown(
            command,
            replay ? attempt.replayed() : attempt,
            reason,
          ),
        );
        _startAlert(command.id);
        if (replay) {
          _waitBriefly(command.id, unknownReplayDelay);
        } else {
          _backOff(command.id);
        }
    }
  }

  void _settleComplete(EditCommand command, AcceptedResume accepted) {
    if (!_adoptComplete(accepted, read: false) &&
        compareRevision(accepted.revision, _record.accepted.revision) != 0) {
      final decision = reconcileCommand(command, _record.accepted);
      _finish(command.id);
      if (decision is! Satisfied) {
        _record.markConflict(supersededConflict(command, _record.accepted));
      }
      _persist();
      return;
    }
    _finish(command.id);
    _persist();
  }

  void _settleChild(EditCommand command, String revision) {
    if (compareRevision(revision, _record.accepted.revision) > 0) {
      final reduced = applyIntent(_record.accepted, command.intent);
      _record
        ..accepted = AcceptedResume(
          document: reduced.document,
          metadata: _record.accepted.metadata,
          revision: revision,
        )
        ..readRequired = true;
    }
    _finish(command.id);
    _persist();
  }

  Future<void> _settleStale(HeldAttempt held, WriteStale stale) async {
    final command = held.command;
    final attempt = held.attempt;
    if (command.intent is MetadataField) {
      final result = await _gateway.read(resumeId);
      if (!_owns(attempt)) return;
      _applyRead(result, reconcile: false);
      if (result is! ReadComplete) {
        _hold(HeldAttempt.unknown(command, attempt, UnknownReason.server));
        _backOff(
          command.id,
          result is ReadFailed ? result.retryAfter : Duration.zero,
        );
        return;
      }
    } else if (compareRevision(stale.revision, _record.accepted.revision) > 0) {
      _record
        ..accepted = AcceptedResume(
          document: stale.document,
          metadata: _record.accepted.metadata,
          revision: stale.revision,
        )
        ..readRequired = true
        ..replay();
    }
    switch (reconcileCommand(command, _record.accepted)) {
      case Satisfied():
        if (command.intent is ProjectLink) {
          _dropProject(command, null);
          return;
        }
        _finish(command.id);
        _persist();
        return;
      case Conflicted(:final conflict):
        if (_dropConflictingProject(command)) return;
        _record.markConflict(conflict);
        _hold(HeldAttempt.unknown(command, attempt, UnknownReason.server));
        return;
      case SafeBase():
        break;
    }
    if (attempt.staleRebases >= staleRebaseLimit) {
      _hold(
        HeldAttempt.failed(
          command,
          FrozenAttempt.freeze(
            command,
            _record.accepted,
            _runtime,
            staleRebases: attempt.staleRebases,
          ),
          staleLimitFailure,
        ),
      );
      return;
    }
    _hold(
      HeldAttempt.unknown(
        command,
        FrozenAttempt.freeze(
          command,
          _record.accepted,
          _runtime,
          staleRebases: attempt.staleRebases + 1,
        ),
        UnknownReason.server,
      ),
    );
    _waitBriefly(command.id, retryDelay(attempt.staleRebases), rebase: true);
  }
}
