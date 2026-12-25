import 'dart:convert';

import '../document/document_view.dart';
import '../document/json.dart';
import '../document/resume.dart';
import '../document/revision.dart';
import 'commands.dart';
import 'intents.dart';
import 'reducer.dart';
import 'runtime.dart';

enum MutationOperation {
  updateResumeMetadata,
  updateResumePersonalDetails,
  upsertResumeEntry,
  deleteResumeEntry,
  updateResumeSection,
  updateResumeStructure,
  updateResumePhotoCrop,
  linkResumeProject,
  refreshResumeProjectEntry,
}

class FrozenAttempt {
  const FrozenAttempt({
    required this.operation,
    required this.resumeId,
    required this.ifMatch,
    required this.idempotencyKey,
    required this.firstDispatchAt,
    this.sectionKey,
    this.entryId,
    this.body,
    this.automaticReplays = 0,
    this.staleRebases = 0,
  });

  factory FrozenAttempt.freeze(
    EditCommand command,
    AcceptedResume accepted,
    EditorRuntime runtime, {
    int staleRebases = 0,
  }) {
    final wire = _wireFor(command, accepted);
    return FrozenAttempt(
      operation: wire.operation,
      resumeId: command.resumeId,
      sectionKey: wire.sectionKey,
      entryId: wire.entryId,
      ifMatch: revisionTag(accepted.revision),
      idempotencyKey: runtime.uuid(),
      body: wire.body == null ? null : jsonEncode(wire.body),
      firstDispatchAt: runtime.now(),
      staleRebases: staleRebases,
    );
  }

  factory FrozenAttempt.fromJson(Json value) => FrozenAttempt(
    operation: MutationOperation.values.byName(readString(value, 'operation')),
    resumeId: readString(value, 'resumeId'),
    sectionKey: readOptionalString(value, 'sectionKey'),
    entryId: readOptionalString(value, 'entryId'),
    ifMatch: readString(value, 'ifMatch'),
    idempotencyKey: readString(value, 'idempotencyKey'),
    body: readOptionalString(value, 'body'),
    firstDispatchAt: readTime(value, 'firstDispatchAt'),
    automaticReplays: readInt(value, 'automaticReplays'),
    staleRebases: readInt(value, 'staleRebases'),
  );

  final MutationOperation operation;
  final String resumeId;
  final String? sectionKey;
  final String? entryId;
  final String ifMatch;
  final String idempotencyKey;
  final String? body;
  final DateTime firstDispatchAt;
  final int automaticReplays;
  final int staleRebases;

  DateTime get retryCutoff => firstDispatchAt.add(retryWindow);

  FrozenAttempt replayed() => _with(automaticReplays: 1);

  FrozenAttempt withRebases(int count) => _with(staleRebases: count);

  FrozenAttempt _with({int? automaticReplays, int? staleRebases}) =>
      FrozenAttempt(
        operation: operation,
        resumeId: resumeId,
        sectionKey: sectionKey,
        entryId: entryId,
        ifMatch: ifMatch,
        idempotencyKey: idempotencyKey,
        body: body,
        firstDispatchAt: firstDispatchAt,
        automaticReplays: automaticReplays ?? this.automaticReplays,
        staleRebases: staleRebases ?? this.staleRebases,
      );

  Json toJson() => {
    'operation': operation.name,
    'resumeId': resumeId,
    'sectionKey': sectionKey,
    'entryId': entryId,
    'ifMatch': ifMatch,
    'idempotencyKey': idempotencyKey,
    'body': body,
    'firstDispatchAt': firstDispatchAt.toIso8601String(),
    'automaticReplays': automaticReplays,
    'staleRebases': staleRebases,
  };
}

typedef _Wire = ({
  MutationOperation operation,
  String? sectionKey,
  String? entryId,
  Json? body,
});

_Wire _wire(
  MutationOperation operation, {
  String? sectionKey,
  String? entryId,
  Json? body,
}) => (
  operation: operation,
  sectionKey: sectionKey,
  entryId: entryId,
  body: body,
);

_Wire _wireFor(EditCommand command, AcceptedResume accepted) {
  final updated = applyIntent(accepted, command.intent).document;
  switch (command.intent) {
    case MetadataField(:final field, :final value):
      return _wire(
        MutationOperation.updateResumeMetadata,
        body: {field: value},
      );
    case PersonalField():
      return _wire(
        MutationOperation.updateResumePersonalDetails,
        body: withoutKey(personalOf(updated), 'photo'),
      );
    case EntryFieldEdit(:final sectionKey, :final entryId):
    case EntryUpsert(:final sectionKey, :final entryId):
      final entry = entryIn(updated, sectionKey, entryId);
      if (entry == null) throw StateError('entry missing after edit');
      return _wire(
        MutationOperation.upsertResumeEntry,
        sectionKey: sectionKey,
        body: {'entry': entry},
      );
    case EntryDelete(:final sectionKey, :final entryId):
      return _wire(
        MutationOperation.deleteResumeEntry,
        sectionKey: sectionKey,
        entryId: entryId,
      );
    case EntryReorder(:final sectionKey, :final entryIds):
      return _wire(
        MutationOperation.updateResumeSection,
        sectionKey: sectionKey,
        body: {'entryOrder': entryIds},
      );
    case SectionMetadata(:final sectionKey, :final field, :final value):
      return _wire(
        MutationOperation.updateResumeSection,
        sectionKey: sectionKey,
        body: {field: value},
      );
    case StructureIntent(:final commands):
      return _wire(
        MutationOperation.updateResumeStructure,
        body: {
          'commands': [for (final edit in commands) edit.toJson()],
        },
      );
    case PhotoCropIntent(:final crop):
      return _wire(
        MutationOperation.updateResumePhotoCrop,
        body: {'crop': crop},
      );
    case ProjectLink(:final projectId):
      return _wire(
        MutationOperation.linkResumeProject,
        body: {'projectId': projectId},
      );
    case ProjectLinkEntry(:final entryId, :final projectId):
      return _wire(
        MutationOperation.linkResumeProject,
        body: {'projectId': projectId, 'entryId': entryId},
      );
    case ProjectRefresh(:final entryId):
      return _wire(
        MutationOperation.refreshResumeProjectEntry,
        entryId: entryId,
      );
  }
}
