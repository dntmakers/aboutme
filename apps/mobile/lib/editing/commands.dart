import '../document/json.dart';
import '../document/resume.dart';
import 'intents.dart';
import 'projections.dart';
import 'reducer.dart';
import 'runtime.dart';

class EditCommand {
  const EditCommand({
    required this.id,
    required this.resumeId,
    required this.accountId,
    required this.sequence,
    required this.intent,
    required this.base,
    required this.intended,
    required this.madeAt,
  });

  factory EditCommand.capture(
    ResumeSnapshot snapshot, {
    required String accountId,
    required int sequence,
    required EditIntent intent,
    required EditorRuntime runtime,
  }) {
    final base = projectIntent(snapshot, intent);
    return EditCommand(
      id: runtime.uuid(),
      resumeId: snapshot.metadata.id,
      accountId: accountId,
      sequence: sequence,
      intent: intent,
      base: base,
      intended: intendedProjection(snapshot, intent, base),
      madeAt: runtime.now(),
    );
  }

  factory EditCommand.fromJson(Json value) {
    final intended = value['intended'];
    return EditCommand(
      id: readString(value, 'id'),
      resumeId: readString(value, 'resumeId'),
      accountId: readString(value, 'accountId'),
      sequence: readInt(value, 'sequence'),
      intent: EditIntent.fromJson(asJson(value['intent'])),
      base: Projection.fromJson(asJson(value['base'])),
      intended: intended == null ? null : Projection.fromJson(asJson(intended)),
      madeAt: readTime(value, 'madeAt'),
    );
  }

  final String id;
  final String resumeId;
  final String accountId;
  final int sequence;
  final EditIntent intent;
  final Projection base;
  final Projection? intended;
  final DateTime madeAt;

  String get targetKey => intent.targetKey(sequence);

  EditCommand replacedBy(
    EditIntent next, {
    required Projection base,
    required Projection? intended,
  }) => EditCommand(
    id: id,
    resumeId: resumeId,
    accountId: accountId,
    sequence: sequence,
    intent: next,
    base: base,
    intended: intended,
    madeAt: madeAt,
  );

  Json toJson() => {
    'id': id,
    'resumeId': resumeId,
    'accountId': accountId,
    'sequence': sequence,
    'intent': intent.toJson(),
    'base': base.toJson(),
    'intended': intended?.toJson(),
    'madeAt': madeAt.toIso8601String(),
  };
}

Projection? intendedProjection(
  ResumeSnapshot snapshot,
  EditIntent intent,
  Projection base,
) => switch (intent) {
  ProjectRefresh() => null,
  ProjectLink() => Projection(
    target: const Presence.of(true),
    context: base.context,
  ),
  _ => projectIntent(applyIntent(snapshot, intent), intent),
};

List<EditCommand> coalescePending(List<EditCommand> pending, EditCommand next) {
  final previous = pending.isEmpty ? null : pending.last;
  if (previous == null ||
      !next.intent.coalesces ||
      previous.intent.kind != next.intent.kind ||
      previous.targetKey != next.targetKey) {
    return [...pending, next];
  }
  return [
    ...pending.take(pending.length - 1),
    previous.replacedBy(
      next.intent,
      base: previous.base,
      intended: next.intended,
    ),
  ];
}
