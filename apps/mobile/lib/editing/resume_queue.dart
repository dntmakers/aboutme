import 'dart:async';

import '../document/resume.dart';
import '../document/revision.dart';
import 'attempt.dart';
import 'commands.dart';
import 'gateway.dart';
import 'intents.dart';
import 'journal.dart';
import 'project_commands.dart';
import 'reconcile.dart';
import 'record.dart';
import 'reducer.dart';
import 'runtime.dart';

part 'resume_queue_journal.dart';
part 'resume_queue_retry.dart';
part 'resume_queue_settle.dart';

enum SaveState {
  saved,
  recording,
  unsaved,
  saving,
  retrying,
  error,
  conflict,
  storageFailed,
  sessionLost,
}

enum EditOutcome { queued, unchanged, journalFull, stopped }

class QueueBusyException implements Exception {
  const QueueBusyException();
}

class ResumeQueue {
  ResumeQueue({
    required AcceptedResume accepted,
    required String accountId,
    required ResumeGateway gateway,
    required JournalStore journal,
    EditorRuntime runtime = const SystemRuntime(),
  }) : this._(
         ResumeRecord(accepted),
         accountId,
         gateway,
         journal,
         runtime,
         onDisk: false,
       );

  ResumeQueue.restored(
    StoredJournal stored, {
    required ResumeGateway gateway,
    required JournalStore journal,
    EditorRuntime runtime = const SystemRuntime(),
  }) : this._(
         stored.record,
         stored.accountId,
         gateway,
         journal,
         runtime,
         onDisk: true,
       );

  ResumeQueue._(
    this._record,
    this.accountId,
    this._gateway,
    JournalStore journal,
    this._runtime, {
    required bool onDisk,
  }) {
    _journal = _JournalWriter(
      store: journal,
      record: _record,
      accountId: accountId,
      onDisk: onDisk,
      onChange: _notify,
    );
  }

  final ResumeRecord _record;
  final String accountId;
  final ResumeGateway _gateway;
  final EditorRuntime _runtime;
  late final _JournalWriter _journal;
  final List<void Function()> _listeners = [];

  Cancel? _timer;
  Future<void>? _drain;
  _WriteRetry? _retry;
  int _readFailures = 0;
  DateTime? _readNotBefore;
  bool _stopped = false;
  bool _exclusive = false;
  bool _gone = false;
  bool _unsupported = false;
  ProjectNotice? _notice;

  String get resumeId => _record.accepted.metadata.id;

  AcceptedResume get accepted => _record.accepted;

  ResumeSnapshot get current => _record.current;

  List<EditConflict> get conflicts => _record.conflicts;

  Map<String, List<FieldIssue>> get issues => _record.issues;

  List<EditCommand> get unsent => [
    ?_record.attempt?.command,
    ..._record.pending,
  ];

  bool get hasWork => _record.hasWork;

  bool get isSettled =>
      !_record.hasWork && !_record.readRequired && !_journal.isBehind;

  bool get isGone => _gone;

  bool get isUnsupported => _unsupported;

  bool get isStopped => _stopped;

  bool get heldTooLong => _record.attempt?.alert ?? false;

  bool get rebasedTooOften => _record.attempt?.failure == staleLimitFailure;

  String? get failure => _record.attempt?.failure;

  ProjectNotice? takeNotice() {
    final notice = _notice;
    _notice = null;
    return notice;
  }

  SaveState get saveState {
    if (_record.sessionLost) return SaveState.sessionLost;
    if (_journal.failed) return SaveState.storageFailed;
    if (_record.conflicts.isNotEmpty) return SaveState.conflict;
    final attempt = _record.attempt;
    switch (attempt?.phase) {
      case AttemptPhase.unknown:
        return SaveState.retrying;
      case AttemptPhase.failed:
      case AttemptPhase.deferred:
        return SaveState.error;
      case AttemptPhase.dispatching:
        return SaveState.saving;
      case null:
        break;
    }
    if (_record.issues.isNotEmpty) return SaveState.error;
    if (_journal.isBehind) return SaveState.recording;
    if (_record.pending.isNotEmpty || _record.readRequired) {
      return SaveState.unsaved;
    }
    return SaveState.saved;
  }

  void addListener(void Function() listener) => _listeners.add(listener);

  void removeListener(void Function() listener) => _listeners.remove(listener);

  EditOutcome edit(EditIntent intent) {
    if (_stopped || _gone || _unsupported) return EditOutcome.stopped;
    final command = EditCommand.capture(
      _record.current,
      accountId: accountId,
      sequence: _record.nextSequence,
      intent: intent,
      runtime: _runtime,
    );
    if (command.intended == command.base) return EditOutcome.unchanged;
    final before = _record.pending;
    _record.pending = coalescePending(before, command);
    if (!fitsJournal(StoredJournal.encode(accountId, _record))) {
      _record.pending = before;
      return EditOutcome.journalFull;
    }
    _record.replay();
    _persist();
    _schedule(intent.isDeliberate ? Duration.zero : debounceDelay);
    return EditOutcome.queued;
  }

  Future<void> flush() => _drain ??= _run().whenComplete(() => _drain = null);

  Future<bool> settle() async {
    _timer?.call();
    _timer = null;
    await flush();
    return isSettled;
  }

  void start() => _schedule(Duration.zero);

  Future<void> retry() {
    final held = _record.attempt;
    if (held != null && held.phase != AttemptPhase.dispatching) {
      final retry = _retryFor(held.id)
        ..requested = true
        ..at = null;
      retry.wait = Duration.zero;
      if (held.failure == staleLimitFailure) {
        _record.attempt = held.withAttempt(held.attempt.withRebases(0));
      }
    }
    _readNotBefore = null;
    return flush();
  }

  Future<ReadResult> refresh({bool unconditional = false}) async {
    final result = await _gateway.read(
      resumeId,
      knownRevision: unconditional || _record.readRequired
          ? null
          : _record.accepted.revision,
    );
    if (_stopped) return result;
    _applyRead(result);
    if (result is ReadComplete && _record.hasWork) _schedule(Duration.zero);
    return result;
  }

  void adopt(AcceptedResume accepted) {
    if (_stopped || accepted.metadata.id != resumeId) return;
    if (_adoptComplete(accepted)) _reconcileHeld();
    _persist();
  }

  Future<T> runExclusive<T>(
    Future<T> Function(AcceptedResume accepted) action,
  ) async {
    if (_exclusive || _stopped || !await settle()) {
      throw const QueueBusyException();
    }
    if (_exclusive) throw const QueueBusyException();
    _exclusive = true;
    try {
      return await action(_record.accepted);
    } finally {
      _exclusive = false;
      if (_record.hasWork) _schedule(debounceDelay);
    }
  }

  Future<void> acceptLatest(String conflictId) {
    if (_stopped) return Future.value();
    _record
      ..drop(conflictId)
      ..resolveConflict(conflictId)
      ..readRequired = true;
    _persist();
    return flush();
  }

  Future<bool> applyMine(
    String conflictId,
    ConflictConfirmation confirmation,
  ) async {
    final conflict = _conflict(conflictId);
    if (conflict == null) return false;
    final result = await _gateway.read(resumeId);
    if (_stopped || !identical(_conflict(conflictId), conflict)) return false;
    _applyRead(result, reconcile: false);
    if (result is! ReadComplete) return false;
    final latest = _record.accepted;
    final replacement = createReplacement(conflict, latest, confirmation);
    if (replacement == null) return false;
    _record
      ..drop(conflictId)
      ..resolveConflict(conflictId)
      ..pending = [replacement, ..._record.pending]
      ..replay();
    _persist();
    _schedule(debounceDelay);
    return true;
  }

  Future<void> discard() {
    if (_stopped) return Future.value();
    final sent = _record.attempt != null;
    _clearRetry();
    _timer?.call();
    _timer = null;
    _record.clear();
    _record.readRequired = _record.readRequired || sent;
    _persist();
    if (_record.readRequired) _schedule(Duration.zero);
    return _journal.settled();
  }

  void loseSession() {
    if (_record.sessionLost) return;
    _timer?.call();
    _timer = null;
    _record.sessionLost = true;
    _notify();
  }

  Future<void> resumeSession() {
    if (_stopped || _gateway.accountId != accountId) return Future.value();
    _record
      ..sessionLost = false
      ..readRequired = true;
    _notify();
    return retry();
  }

  Future<void> stop() {
    _stopped = true;
    _timer?.call();
    _timer = null;
    _clearRetry();
    return _journal.close();
  }

  EditConflict? _conflict(String id) {
    for (final conflict in _record.conflicts) {
      if (conflict.id == id) return conflict;
    }
    return null;
  }

  void _notify() {
    for (final listener in [..._listeners]) {
      listener();
    }
  }

  void _persist() {
    _journal.request();
    _notify();
  }

  void _schedule(Duration wait) {
    if (_stopped || _record.sessionLost) return;
    _timer?.call();
    _timer = _runtime.after(wait, () {
      _timer = null;
      unawaited(flush());
    });
  }

  Future<void> _run() async {
    while (!_stopped && !_exclusive && !_gone && !_unsupported) {
      if (_record.sessionLost || _gateway.accountId != accountId) return;
      if (!await _journal.settled()) return;
      if (_stopped) return;
      final held = _record.attempt;
      if (held != null && _conflict(held.id) != null) {
        _clearRetry();
        return;
      }
      if (held != null && _waitsForPerson(held)) return;
      if (_record.readRequired && !(held != null && _rebases(held))) {
        if (!await _readBarrier()) return;
        _reconcileHeld();
        _persist();
        continue;
      }
      if (held == null) {
        _clearRetry();
        if (_record.pending.isEmpty || !await _sendHead()) return;
        continue;
      }
      if (!_runtime.now().isBefore(held.attempt.retryCutoff)) {
        _returnToQueue(held);
        continue;
      }
      final wait = _takeWait(held);
      if (wait > Duration.zero) {
        await delay(_runtime, wait);
        continue;
      }
      final due = _dueIn(held);
      if (due > Duration.zero) {
        _schedule(due);
        return;
      }
      _startResend(held);
      await _send(held);
    }
  }

  Future<bool> _sendHead() async {
    final head = _record.pending.first;
    switch (reconcileCommand(head, _record.accepted)) {
      case Satisfied():
        _record
          ..resolveConflict(head.id)
          ..drop(head.id);
        _persist();
        return true;
      case Conflicted(:final conflict):
        if (_dropConflictingProject(head)) return true;
        _record.markConflict(conflict);
        _persist();
        return false;
      case SafeBase():
        break;
    }
    final attempt = FrozenAttempt.freeze(head, _record.accepted, _runtime);
    final held = HeldAttempt.dispatching(head, attempt);
    _record
      ..resolveConflict(head.id)
      ..pending = _record.pending.sublist(1)
      ..attempt = held;
    _persist();
    if (!await _journal.settled()) {
      if (_owns(attempt)) {
        _record
          ..attempt = null
          ..pending = [head, ..._record.pending];
        _notify();
      }
      return false;
    }
    if (_owns(attempt)) await _send(held);
    return true;
  }

  Future<void> _send(HeldAttempt held) async {
    final result = await _gateway.dispatch(held.attempt);
    if (_owns(held.attempt)) await _settle(held, result);
  }

  bool _owns(FrozenAttempt attempt) =>
      !_stopped &&
      _record.attempt?.attempt.idempotencyKey == attempt.idempotencyKey;

  void _returnToQueue(HeldAttempt held) {
    _clearRetry();
    _record
      ..attempt = null
      ..pending = [held.command, ..._record.pending]
      ..readRequired = true;
    _persist();
  }
}
