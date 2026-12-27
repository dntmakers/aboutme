import '../document/document_view.dart';
import '../document/json.dart';
import '../document/resume.dart';
import 'commands.dart';
import 'intents.dart';
import 'projections.dart';

enum ConflictKind {
  targetChanged,
  identityMissing,
  identityRetyped,
  membershipChanged,
  photoChanged,
  superseded,
}

class EditConflict {
  const EditConflict({
    required this.command,
    required this.kind,
    required this.latest,
  });

  factory EditConflict.fromJson(Json value) => EditConflict(
    command: EditCommand.fromJson(asJson(value['command'])),
    kind: ConflictKind.values.byName(readString(value, 'kind')),
    latest: Projection.fromJson(asJson(value['latest'])),
  );

  final EditCommand command;
  final ConflictKind kind;
  final Projection latest;

  String get id => command.id;

  Json toJson() => {
    'command': command.toJson(),
    'kind': kind.name,
    'latest': latest.toJson(),
  };
}

sealed class ReconcileDecision {
  const ReconcileDecision();
}

class Satisfied extends ReconcileDecision {
  const Satisfied();
}

class SafeBase extends ReconcileDecision {
  const SafeBase();
}

class Conflicted extends ReconcileDecision {
  const Conflicted(this.conflict);

  final EditConflict conflict;
}

ReconcileDecision reconcileCommand(EditCommand command, ResumeSnapshot winner) {
  final latest = projectIntent(winner, command.intent);
  if (command.intended != null && latest == command.intended) {
    return const Satisfied();
  }
  if (latest == command.base) return const SafeBase();
  return Conflicted(
    EditConflict(
      command: command,
      kind: _conflictKind(command, latest),
      latest: latest,
    ),
  );
}

EditConflict supersededConflict(EditCommand command, ResumeSnapshot winner) =>
    EditConflict(
      command: command,
      kind: ConflictKind.superseded,
      latest: projectIntent(winner, command.intent),
    );

ConflictKind _conflictKind(EditCommand command, Projection latest) {
  switch (command.intent) {
    case PhotoCropIntent():
      return ConflictKind.photoChanged;
    case EntryReorder():
      return ConflictKind.membershipChanged;
    case EntryFieldEdit(:final sectionKey):
    case EntryDelete(:final sectionKey):
      final type = latest.contextValue('sectionType');
      if (type == null) return ConflictKind.identityMissing;
      if (type != command.base.contextValue('sectionType')) {
        return ConflictKind.identityRetyped;
      }
      if (latest.contextValue('membership') != sectionKey) {
        return ConflictKind.membershipChanged;
      }
      return ConflictKind.targetChanged;
    default:
      return ConflictKind.targetChanged;
  }
}

sealed class ConflictConfirmation {
  const ConflictConfirmation();
}

class ApplyValue extends ConflictConfirmation {
  const ApplyValue();
}

class RecreateEntry extends ConflictConfirmation {
  const RecreateEntry(this.newId);

  final String newId;
}

class ReorderMembers extends ConflictConfirmation {
  const ReorderMembers(this.members);

  final List<String> members;
}

class KeepCrop extends ConflictConfirmation {
  const KeepCrop(this.photoKey);

  final String photoKey;
}

class ConfirmDelete extends ConflictConfirmation {
  const ConfirmDelete();
}

EditCommand? createReplacement(
  EditConflict conflict,
  ResumeSnapshot latest,
  ConflictConfirmation confirmation,
) {
  final command = conflict.command;
  final intent = _replacementIntent(command, latest, confirmation);
  if (intent == null) return null;
  final base = projectIntent(latest, intent);
  return command.replacedBy(
    intent,
    base: base,
    intended: intendedProjection(latest, intent, base),
  );
}

EditIntent? _replacementIntent(
  EditCommand command,
  ResumeSnapshot latest,
  ConflictConfirmation confirmation,
) {
  final intent = command.intent;
  switch (intent) {
    case MetadataField():
    case PersonalField():
    case SectionMetadata():
      return confirmation is ApplyValue ? intent : null;
    case EntryFieldEdit(:final sectionKey, :final entryId):
      return confirmation is ApplyValue &&
              _entryStands(command, latest, sectionKey, entryId)
          ? intent
          : null;
    case EntryDelete(:final sectionKey, :final entryId):
      return confirmation is ConfirmDelete &&
              _entryStands(command, latest, sectionKey, entryId)
          ? intent
          : null;
    case EntryUpsert(:final sectionKey, :final entry):
      if (confirmation is! RecreateEntry) return null;
      final section = _standingSection(command, latest, sectionKey);
      if (section == null) return null;
      final taken = entriesOf(section)
          .any((candidate) => candidate['id'] == confirmation.newId);
      return taken
          ? null
          : EntryUpsert(sectionKey, {...entry, 'id': confirmation.newId});
    case EntryReorder(:final sectionKey):
      if (confirmation is! ReorderMembers) return null;
      final section = _standingSection(command, latest, sectionKey);
      if (section == null) return null;
      final members = {for (final entry in entriesOf(section)) entry['id']};
      final wanted = confirmation.members.toSet();
      if (wanted.length != confirmation.members.length ||
          wanted.length != members.length ||
          !members.containsAll(wanted)) {
        return null;
      }
      return EntryReorder(sectionKey, confirmation.members);
    case PhotoCropIntent():
      return confirmation is KeepCrop &&
              photoOf(latest.document)?['key'] == confirmation.photoKey
          ? intent
          : null;
    case StructureIntent():
    case ProjectLink():
    case ProjectLinkEntry():
    case ProjectRefresh():
      return null;
  }
}

Json? _standingSection(
  EditCommand command,
  ResumeSnapshot latest,
  String sectionKey,
) {
  final section = sectionOf(latest.document, sectionKey);
  return section != null &&
          section['sectionType'] == command.base.contextValue('sectionType')
      ? section
      : null;
}

bool _entryStands(
  EditCommand command,
  ResumeSnapshot latest,
  String sectionKey,
  String entryId,
) {
  final section = _standingSection(command, latest, sectionKey);
  return section != null &&
      entriesOf(section).any((entry) => entry['id'] == entryId);
}
