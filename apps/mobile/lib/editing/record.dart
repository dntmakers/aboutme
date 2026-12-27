import '../document/resume.dart';
import 'attempt.dart';
import 'commands.dart';
import 'gateway.dart';
import 'reconcile.dart';
import 'reducer.dart';

enum AttemptPhase { dispatching, unknown, deferred, failed }

enum UnknownReason { transport, server, cutoff }

class HeldAttempt {
  const HeldAttempt({
    required this.command,
    required this.attempt,
    required this.phase,
    this.reason,
    this.failure,
    this.alert = false,
  });

  const HeldAttempt.dispatching(this.command, this.attempt)
    : phase = AttemptPhase.dispatching,
      reason = null,
      failure = null,
      alert = false;

  const HeldAttempt.unknown(
    this.command,
    this.attempt,
    UnknownReason this.reason,
  ) : phase = AttemptPhase.unknown,
      failure = null,
      alert = false;

  const HeldAttempt.deferred(this.command, this.attempt)
    : phase = AttemptPhase.deferred,
      reason = null,
      failure = null,
      alert = false;

  const HeldAttempt.failed(this.command, this.attempt, String this.failure)
    : phase = AttemptPhase.failed,
      reason = null,
      alert = false;

  final EditCommand command;
  final FrozenAttempt attempt;
  final AttemptPhase phase;
  final UnknownReason? reason;
  final String? failure;
  final bool alert;

  String get id => command.id;

  bool get isCutoff => reason == UnknownReason.cutoff;

  HeldAttempt withAlert() => HeldAttempt(
    command: command,
    attempt: attempt,
    phase: phase,
    reason: reason,
    failure: failure,
    alert: true,
  );

  HeldAttempt withAttempt(FrozenAttempt next) => HeldAttempt(
    command: command,
    attempt: next,
    phase: phase,
    reason: reason,
    failure: failure,
    alert: alert,
  );
}

class ResumeRecord {
  ResumeRecord(this.accepted) : current = accepted;

  AcceptedResume accepted;
  ResumeSnapshot current;
  List<EditCommand> pending = const [];
  HeldAttempt? attempt;
  List<EditConflict> conflicts = const [];
  Map<String, List<FieldIssue>> issues = const {};
  bool readRequired = false;
  bool sessionLost = false;

  bool get hasWork =>
      pending.isNotEmpty || attempt != null || conflicts.isNotEmpty;

  int get nextSequence {
    var highest = attempt?.command.sequence ?? 0;
    for (final command in pending) {
      if (command.sequence > highest) highest = command.sequence;
    }
    return highest + 1;
  }

  void replay() {
    ResumeSnapshot snapshot = ResumeSnapshot(
      document: accepted.document,
      metadata: accepted.metadata,
    );
    final active = attempt;
    if (active != null) {
      snapshot = applyIntent(snapshot, active.command.intent);
    }
    for (final command in pending) {
      snapshot = applyIntent(snapshot, command.intent);
    }
    current = snapshot;
  }

  void drop(String id) {
    if (attempt?.id == id) {
      attempt = null;
    } else {
      pending = [
        for (final command in pending)
          if (command.id != id) command,
      ];
    }
    issues = {
      for (final entry in issues.entries)
        if (entry.key != id) entry.key: entry.value,
    };
    replay();
  }

  void resolveConflict(String id) {
    conflicts = [
      for (final conflict in conflicts)
        if (conflict.id != id) conflict,
    ];
  }

  void markConflict(EditConflict conflict) {
    resolveConflict(conflict.id);
    conflicts = [...conflicts, conflict];
  }

  void clear() {
    pending = const [];
    attempt = null;
    conflicts = const [];
    issues = const {};
    replay();
  }
}
